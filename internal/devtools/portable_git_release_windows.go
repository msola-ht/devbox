package devtools

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"debug/pe"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unsafe"

	"devbox/internal/localcmd"
	"devbox/internal/projectdir"

	"golang.org/x/net/html"
	"golang.org/x/sys/windows"
)

const portableGitReleases = "https://github.com/git-for-windows/git/releases/"
const portableGitMountTable = `etc\mtab`

func portableGitReleaseSupported(hostPlatform) bool { return portableGitArch() != "" }

func (portableGitEngine) run(ctx context.Context, ic installContext) (ToolInstallStatus, string) {
	i := &ic.service.installation
	var client *http.Client
	defer func() {
		if client != nil {
			client.CloseIdleConnections()
		}
	}()
	return scopedPortableGit.run(ctx, ic, inspectPortableGitState, func(ctx context.Context, installedVersion string) (scopedBundleRelease, error) {
		i.updateMessage(ic.job, "正在查询 PortableGit 最新版本…")
		raw, err := i.proxy.DownloadClient(ctx)
		if err != nil {
			return scopedBundleRelease{}, fmt.Errorf("无法准备 PortableGit 下载：%w", err)
		}
		client = portableGitHTTPClient(raw)
		release, err := resolvePortableGit(ctx, client, portableGitArch())
		if err != nil {
			return scopedBundleRelease{}, err
		}
		if installed, ok := parsePortableGitVersion(installedVersion); ok && slices.Compare(release.parts[:], installed[:]) < 0 {
			return scopedBundleRelease{}, errors.New("最新发行版本低于已安装版本，已保留当前 PortableGit。")
		}
		return scopedBundleRelease{version: release.version, prepare: func(staging, bundle *os.Root) (scopedBundlePublication, error) {
			record, err := i.preparePortableGit(ctx, ic.job, staging, bundle, release)
			return scopedBundlePublication{record: record, verify: record.verifyPublished}, err
		}}, nil
	})
}

var portableGitArch = sync.OnceValue(func() string {
	version := windows.RtlGetVersion()
	if version.MajorVersion < 10 {
		return ""
	}
	arch := runtime.GOARCH
	var process, native uint16
	if windows.IsWow64Process2(windows.CurrentProcess(), &process, &native) == nil {
		switch native {
		case pe.IMAGE_FILE_MACHINE_AMD64:
			arch = "amd64"
		case pe.IMAGE_FILE_MACHINE_ARM64:
			arch = "arm64"
		default:
			return ""
		}
	}
	if arch == "amd64" || (arch == "arm64" && version.BuildNumber >= 22000) {
		return arch
	}
	return ""
})

func portableGitRuntime(arch string) string {
	if arch == "arm64" {
		return "clangarm64"
	}
	return "ucrt64"
}

var portableGitVersionPattern = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.windows\.([1-9][0-9]*)$`)

func parsePortableGitVersion(version string) ([4]uint64, bool) {
	var parts [4]uint64
	match := portableGitVersionPattern.FindStringSubmatch(version)
	if match == nil {
		return parts, false
	}
	for index, value := range match[1:] {
		part, err := strconv.ParseUint(value, 10, 64)
		if err != nil {
			return parts, false
		}
		parts[index] = part
	}
	return parts, true
}

type portableGitRelease struct {
	client                    *http.Client
	tag, version, asset, arch string
	parts                     [4]uint64
}

func portableGitHTTPClient(client *http.Client) *http.Client {
	copy := releaseHTTPClient(client)
	checkHTTPS := copy.CheckRedirect
	copy.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if req.URL.User != nil || (req.URL.Host != "github.com" && req.URL.Host != "release-assets.githubusercontent.com") {
			return errors.New("PortableGit 发行服务跳转到了非官方地址")
		}
		return checkHTTPS(req, via)
	}
	return copy
}

func resolvePortableGit(ctx context.Context, client *http.Client, arch string) (portableGitRelease, error) {
	tag, err := resolveGitHubLatestTag(ctx, client, portableGitReleases+"latest", 15*time.Second)
	if err != nil {
		return portableGitRelease{}, fmt.Errorf("无法查询 PortableGit 最新版本：%w", err)
	}
	version, prefixed := strings.CutPrefix(tag, "v")
	parts, valid := parsePortableGitVersion(version)
	if !prefixed || !valid {
		return portableGitRelease{}, errors.New("PortableGit 发行标签无效")
	}
	assetVersion, _, _ := strings.Cut(version, ".windows.")
	if parts[3] != 1 {
		assetVersion += "." + strconv.FormatUint(parts[3], 10)
	}
	suffix := "64-bit"
	if arch == "arm64" {
		suffix = "arm64"
	}
	asset := "PortableGit-" + assetVersion + "-" + suffix + ".7z.exe"
	return portableGitRelease{client: client, tag: tag, version: version, asset: asset, arch: arch, parts: parts}, nil
}

func portableGitChecksum(page, asset string) ([]byte, error) {
	doc, err := html.Parse(strings.NewReader(page))
	if err != nil {
		return nil, err
	}
	var sum []byte
	for node := range doc.Descendants() {
		if node.Type != html.ElementNode || node.Data != "tr" {
			continue
		}
		var cells []string
		for cell := range node.ChildNodes() {
			if cell.Type != html.ElementNode || cell.Data != "td" {
				continue
			}
			var value strings.Builder
			for text := range cell.Descendants() {
				if text.Type == html.TextNode {
					value.WriteString(text.Data)
				}
			}
			cells = append(cells, strings.TrimSpace(value.String()))
		}
		if len(cells) == 0 || cells[0] != asset {
			continue
		}
		if len(cells) != 2 || sum != nil {
			return nil, fmt.Errorf("PortableGit 发行说明中的 %s 校验条目有歧义", asset)
		}
		sum, err = decodeReleaseSHA256(cells[1])
		if err != nil {
			return nil, err
		}
	}
	if sum == nil {
		return nil, fmt.Errorf("PortableGit 发行说明缺少 %s 的 SHA-256", asset)
	}
	return sum, nil
}

func (i *toolInstallation) preparePortableGit(ctx context.Context, job *toolInstallJob, staging, bundle *os.Root, release portableGitRelease) (portableGitRecord, error) {
	const maxReleasePage = 2 << 20
	page, err := fetchReleaseText(ctx, release.client, portableGitReleases+"tag/"+release.tag, maxReleasePage)
	if err != nil {
		return portableGitRecord{}, fmt.Errorf("无法获取 PortableGit 发行说明：%w", err)
	}
	sum, err := portableGitChecksum(page, release.asset)
	if err != nil {
		return portableGitRecord{}, err
	}
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		return portableGitRecord{}, err
	}
	cacheDir = filepath.Join(cacheDir, "devbox")
	if err := os.MkdirAll(cacheDir, 0700); err != nil {
		return portableGitRecord{}, err
	}
	cacheDir, err = filepath.EvalSymlinks(cacheDir)
	if err != nil {
		return portableGitRecord{}, err
	}
	cache, err := os.OpenRoot(cacheDir)
	if err != nil {
		return portableGitRecord{}, err
	}
	defer cache.Close()
	scratchName := "portable-git-" + rand.Text()
	scratch, err := projectdir.CreatePrivateDirectory(cache, scratchName)
	if err != nil {
		return portableGitRecord{}, fmt.Errorf("无法准备 PortableGit 私有目录：%w", err)
	}
	info, err := scratch.Stat(".")
	if err != nil {
		_ = scratch.Close()
		return portableGitRecord{}, err
	}
	defer func() {
		_ = scratch.Close()
		if err := projectdir.RemoveVerifiedTree(cache, scratchName, info); err != nil {
			fmt.Fprintf(&job.output, "PortableGit 暂存目录 %s 未清理：%v\n", scratch.Name(), err)
		}
	}()
	if err := i.unpackPortableGit(ctx, job, scratch, release, sum); err != nil {
		return portableGitRecord{}, err
	}
	source, _, err := openVerifiedChild(scratch, "PortableGit")
	if err != nil {
		return portableGitRecord{}, fmt.Errorf("自解压包未生成 PortableGit 目录：%w", err)
	}
	defer source.Close()
	if err := probePreparedPortableGit(ctx, job, scratch, source, release); err != nil {
		return portableGitRecord{}, err
	}

	i.updateMessage(job, "正在复制并校验 PortableGit 目录…")
	if err := copyPreparedPortableGit(ctx, source, bundle); err != nil {
		return portableGitRecord{}, err
	}
	record := portableGitRecord{Version: release.version, Arch: release.arch}
	bundleInfo, err := bundle.Stat(".")
	if err != nil {
		return portableGitRecord{}, err
	}
	record.Identity, err = projectdir.DirectoryIdentity(staging, filepath.Base(bundle.Name()), bundleInfo)
	if err != nil {
		return portableGitRecord{}, err
	}
	checkCtx, stop := context.WithTimeout(ctx, bundleTreeCheckTimeout)
	defer stop()
	record.Entries, err = portableGitEntryDigest(checkCtx, bundle, release.arch)
	if err != nil {
		return portableGitRecord{}, err
	}
	record.Tree, err = bundleTreeDigest(checkCtx, bundle, nil)
	return record, err
}

func (i *toolInstallation) unpackPortableGit(ctx context.Context, job *toolInstallJob, scratch *os.Root, release portableGitRelease, sum []byte) error {
	archive, err := scratch.OpenFile(release.asset, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	const message = "正在下载 PortableGit…"
	i.updateMessage(job, message)
	fmt.Fprintf(&job.output, "官方发行包：%s\n", release.asset)
	err = downloadVerifiedArchive(ctx, release.client, archive, portableGitReleases+"download/"+release.tag+"/"+release.asset,
		sha256.New(), sum, 128<<20, func(total int64) io.Writer {
			return &archiveDownloadProgress{total: total, report: func(percent int) {
				i.updateProgress(job, message, &percent)
			}}
		})
	if err != nil {
		_ = archive.Close()
		return fmt.Errorf("无法下载或校验 PortableGit 发行包：%w", err)
	}
	info, statErr := archive.Stat()
	configErr := checkPortableGitSFX(archive)
	if err := errors.Join(statErr, configErr, archive.Close()); err != nil {
		return err
	}
	name := filepath.Join(scratch.Name(), release.asset)
	if err := projectdir.CheckLocationContext(ctx, scratch); err != nil {
		return err
	}
	current, err := os.Lstat(name)
	if err != nil || !current.Mode().IsRegular() || !os.SameFile(info, current) || info.Size() != current.Size() {
		return errors.New("PortableGit 自解压程序在校验后已变化")
	}
	env, err := portableGitEnvironment(scratch.Name())
	if err != nil {
		return err
	}
	i.updateProgress(job, "正在解压并初始化 PortableGit…", nil)
	unpackCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	if err := localcmd.RunInDirectory(unpackCtx, scratch.Name(), name, []string{"-y", "-gm2"}, env, &job.output, &job.output); err != nil {
		return fmt.Errorf("PortableGit 解压或初始化失败：%w", err)
	}
	return nil
}

func checkPortableGitSFX(archive io.Reader) error {
	const maxConfigPrefix = 1 << 20
	data, err := io.ReadAll(io.LimitReader(archive, maxConfigPrefix))
	if err != nil {
		return err
	}
	_, block, start := bytes.Cut(data, []byte(";!@Install@!UTF-8!"))
	block, _, end := bytes.Cut(block, []byte(";!@InstallEnd@!"))
	if !start || !end {
		return errors.New("PortableGit 自解压配置缺失")
	}
	var targets int
	for line := range strings.SplitSeq(string(block), "\n") {
		key, value, found := strings.Cut(strings.TrimSpace(line), "=")
		if !found || !strings.EqualFold(strings.TrimSpace(key), "InstallPath") {
			continue
		}
		if strings.TrimSpace(value) != `"%%S\\PortableGit"` {
			return errors.New("PortableGit 自解压目标已变化")
		}
		targets++
	}
	if targets != 1 {
		return errors.New("PortableGit 自解压包未声明唯一的私有解压目标")
	}
	return nil
}

func portableGitEnvironment(scratch string) ([]string, error) {
	system, err := windows.GetSystemDirectory()
	if err != nil {
		return nil, err
	}
	root, err := windows.GetWindowsDirectory()
	if err != nil {
		return nil, err
	}
	return []string{
		"SystemRoot=" + root, "WINDIR=" + root, "PATH=" + system, "ComSpec=" + filepath.Join(system, "cmd.exe"),
		"PATHEXT=.COM;.EXE;.BAT;.CMD", "HOME=" + scratch, "USERPROFILE=" + scratch,
		"APPDATA=" + scratch, "LOCALAPPDATA=" + scratch, "XDG_CONFIG_HOME=" + scratch,
		"XDG_CACHE_HOME=" + scratch, "XDG_DATA_HOME=" + scratch,
		"TMP=" + scratch, "TEMP=" + scratch, "TMPDIR=" + scratch,
	}, nil
}

func probePreparedPortableGit(ctx context.Context, job *toolInstallJob, scratch, bundle *os.Root, release portableGitRelease) error {
	for _, name := range []string{"post-install.bat", `etc\post-install`} {
		if _, err := bundle.Lstat(name); !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("PortableGit 的初始化尚未清理 %s", name)
		}
	}
	if err := projectdir.CheckLocationContext(ctx, bundle); err != nil {
		return err
	}
	native, err := projectdir.OpenFileForCheck(bundle, filepath.Join(portableGitRuntime(release.arch), `bin\git.exe`))
	if err != nil {
		return err
	}
	image, err := pe.NewFile(native)
	_ = native.Close()
	if err != nil {
		return fmt.Errorf("无法读取 PortableGit 原生入口：%w", err)
	}
	defer image.Close()
	want := uint16(pe.IMAGE_FILE_MACHINE_AMD64)
	if release.arch == "arm64" {
		want = pe.IMAGE_FILE_MACHINE_ARM64
	}
	if image.Machine != want {
		return errors.New("PortableGit 原生入口与本机架构不匹配")
	}
	if err := checkPortableGitMountTable(bundle); err != nil {
		return err
	}
	env, err := portableGitEnvironment(scratch.Name())
	if err != nil {
		return err
	}
	probeCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	var output bytes.Buffer
	git := filepath.Join(bundle.Name(), portableGitEntry)
	if err := localcmd.RunInDirectory(probeCtx, scratch.Name(), git, []string{"--version"}, env, &output, &job.output); err != nil {
		return fmt.Errorf("无法运行已准备的 PortableGit：%w", err)
	}
	if strings.TrimSpace(output.String()) != "git version "+release.version {
		return errors.New("PortableGit 返回的版本与官方发行标签不一致")
	}
	output.Reset()
	bash := filepath.Join(bundle.Name(), `usr\bin\bash.exe`)
	if err := localcmd.RunInDirectory(probeCtx, scratch.Name(), bash, []string{"--noprofile", "--norc", "-c", "exec /usr/bin/readlink /etc/mtab"}, env, &output, &job.output); err != nil {
		return fmt.Errorf("无法验证 PortableGit 的 MSYS 初始化结果：%w", err)
	}
	if strings.TrimSpace(output.String()) != "/proc/mounts" {
		return errors.New("PortableGit 的 MSYS 挂载表初始化结果无效")
	}
	return nil
}

func checkPortableGitMountTable(bundle *os.Root) error {
	file, err := projectdir.OpenFileForCheck(bundle, portableGitMountTable)
	if err != nil {
		return fmt.Errorf("PortableGit 初始化缺少挂载表：%w", err)
	}
	defer file.Close()
	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(windows.Handle(file.Fd()), &info); err != nil {
		return err
	}
	if info.FileAttributes&windows.FILE_ATTRIBUTE_SYSTEM == 0 || info.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
		return errors.New("PortableGit 的 MSYS 挂载表属性无效")
	}
	return nil
}

func copyPreparedPortableGit(ctx context.Context, source, dest *os.Root) error {
	return fs.WalkDir(source.FS(), ".", func(rel string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil || rel == "." {
			return err
		}
		name := filepath.FromSlash(rel)
		if entry.IsDir() {
			return dest.Mkdir(name, 0755)
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("PortableGit 发行包含有不适用的文件类型：%s", name)
		}
		input, err := projectdir.OpenFileForCheck(source, name)
		if err != nil {
			return err
		}
		defer input.Close()
		file, err := dest.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
		if err != nil {
			return err
		}
		_, err = copyBinaryFile(ctx, file, input)
		if err == nil && name == portableGitMountTable {
			// MSYS recognizes the plain-file link by its SYSTEM attribute.
			basic := struct {
				times [4]int64
				attrs uint32
				pad   uint32
			}{attrs: windows.FILE_ATTRIBUTE_SYSTEM}
			err = windows.SetFileInformationByHandle(windows.Handle(file.Fd()), windows.FileBasicInfo,
				(*byte)(unsafe.Pointer(&basic)), uint32(unsafe.Sizeof(basic)))
		}
		return errors.Join(err, file.Close())
	})
}
