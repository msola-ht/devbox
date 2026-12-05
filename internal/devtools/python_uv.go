package devtools

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"devbox/internal/configfile"
	"devbox/internal/localcmd"
	"devbox/internal/projectdir"
)

const minWorkspacePythonUV = "0.13.12"

// Selected native, stable builds from uv 0.13.12's download-metadata.json.
//
//go:embed python_uv_builds.json
var uvPythonMetadata []byte

type uvPythonAsset struct {
	Name string `json:"name"`
	Arch struct {
		Family  string  `json:"family"`
		Variant *string `json:"variant"`
	} `json:"arch"`
	OS      string  `json:"os"`
	Libc    string  `json:"libc"`
	Major   int     `json:"major"`
	Minor   int     `json:"minor"`
	Patch   int     `json:"patch"`
	Pre     string  `json:"prerelease"`
	URL     string  `json:"url"`
	SHA256  string  `json:"sha256,omitempty"`
	Variant *string `json:"variant"`
	Build   string  `json:"build"`
}

var uvPythonAssets = sync.OnceValue(func() map[string]uvPythonAsset {
	var entries map[string]uvPythonAsset
	if err := json.Unmarshal(uvPythonMetadata, &entries); err != nil {
		panic(err) // An invalid embedded catalog is a build defect.
	}
	return entries
})

func (asset uvPythonAsset) series() string  { return fmt.Sprintf("%d.%d", asset.Major, asset.Minor) }
func (asset uvPythonAsset) version() string { return fmt.Sprintf("%s.%d", asset.series(), asset.Patch) }
func (asset uvPythonAsset) id(key string) string {
	return string(channelPythonUV) + ":" + key + "+" + asset.Build
}

func uvPythonCandidates(arch string) []WorkspacePythonCandidate {
	var candidates []WorkspacePythonCandidate
	now := time.Now()
	// End-of-life months: https://devguide.python.org/versions/#supported-versions
	for _, series := range []struct{ minor, endYear int }{{14, 2030}, {13, 2029}, {12, 2028}, {11, 2027}} {
		if !now.Before(time.Date(series.endYear, time.November, 1, 0, 0, 0, 0, time.UTC)) {
			continue
		}
		for key, asset := range uvPythonAssets() {
			if asset.OS == runtime.GOOS && asset.Arch.Family == arch && asset.Minor == series.minor {
				candidates = append(candidates, WorkspacePythonCandidate{ID: asset.id(key), Series: asset.series(), Version: asset.version()})
				break
			}
		}
	}
	return candidates
}

func uvWorkspacePythonOptions(ctx context.Context, s *Service, project string, refresh bool) ([]WorkspacePythonCandidate, string) {
	arch, supported := workspacePythonPlatform()
	if !supported {
		return nil, "当前平台没有兼容的 Python 构建。"
	}
	// Workspace uv uses the Devbox build architecture. An emulated x64 uv
	// cannot discover the native ARM64 interpreter even with an exact key.
	if arch == "aarch64" && runtime.GOARCH == "amd64" {
		return nil, "请改用 ARM64 版 Devbox，以创建或切换工作区 Python 环境。"
	}
	candidates := uvPythonCandidates(arch)
	if len(candidates) == 0 {
		return nil, "当前平台没有兼容的 Python 构建。"
	}
	uv, err := s.detectInDirectory(ctx, scopedInstallTarget(toolUV, project), refresh, scopedUV.inspect, nil)
	if err != nil || uv.result.Status != statusAvailable || !supportsPythonUV(uv.result.Version) {
		return nil, "请先在工作区 uv 卡片安装或更新到 uv " + minWorkspacePythonUV + " 或更新版本。"
	}
	return candidates, ""
}

func supportsPythonUV(version string) bool {
	parts := strings.Split(version, ".")
	if len(parts) != 3 {
		return false
	}
	var numbers [3]int
	for i, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 {
			return false
		}
		numbers[i] = n
	}
	return numbers[0] > 0 || numbers[1] > 13 || numbers[1] == 13 && numbers[2] >= 12
}

func prepareUVWorkspacePython(ctx context.Context, install *toolInstallation, job *toolInstallJob, workspace, scratch *os.Root, candidateID string) (preparedVenv, error) {
	var key string
	var asset uvPythonAsset
	for k, candidate := range uvPythonAssets() {
		if candidate.id(k) == candidateID {
			// uv renders Darwin as "macos" in its managed directory name,
			// although the source metadata calls it "darwin".
			key, asset = strings.Replace(k, "-darwin-", "-macos-", 1), candidate
			break
		}
	}
	if key == "" {
		return preparedVenv{}, errors.New("所选 Python 构建不可用")
	}
	install.updateMessage(job, "正在准备 Python "+asset.version()+"…")
	uv, err := copyWorkspaceUV(ctx, workspace, scratch)
	if err != nil {
		return preparedVenv{}, fmt.Errorf("请在工作区 uv 卡片安装或更新 uv：%w", err)
	}
	env := privatePythonEnvironment(scratch.Name())
	base, root, err := ensureUVPythonBuild(ctx, install, job, scratch, uv, env, key, asset)
	if err != nil {
		return preparedVenv{}, err
	}
	install.updateMessage(job, "正在创建新环境…")
	name := filepath.Join(scratch.Name(), workspaceVenv)
	args := []string{"venv", "--offline", "--no-config", "--no-project", "--no-python-downloads", "--managed-python", "--relocatable",
		"--python", key, name}
	env = append(env, "UV_PYTHON_INSTALL_DIR="+root)
	if err := runPrivateUV(ctx, scratch.Name(), uv, args, env, &job.output); err != nil {
		return preparedVenv{}, fmt.Errorf("无法准备空环境：%w", err)
	}
	if err := probePreparedPython(ctx, scratch.Name(), filepath.Join(name, venvEntryName()), env, asset.version(), name, uvBasePrefix(base)); err != nil {
		return preparedVenv{}, err
	}
	venv, _, err := openVerifiedChild(scratch, workspaceVenv)
	return preparedVenv{root: venv, version: asset.version(), base: base}, err
}

// Copy and verify the bytes that will run, not an earlier observation of the
// executable at a workspace path. Only the verified private copy is executed.
func copyWorkspaceUV(ctx context.Context, workspace, scratch *os.Root) (string, error) {
	data, found, err := configfile.Read(scopedUV.recordName(workspace))
	if err != nil {
		return "", err
	}
	var record scopedBinaryRecord
	if !found || json.Unmarshal(data, &record) != nil || !supportsPythonUV(record.Version) ||
		record.OS != runtime.GOOS || record.Arch != runtime.GOARCH || len(record.Digests) != len(scopedUV.names) {
		return "", fmt.Errorf("需要已核验的工作区 uv %s 或更新版本", minWorkspacePythonUV)
	}
	local, _, err := openVerifiedChild(workspace, ".local")
	if err != nil {
		return "", err
	}
	defer local.Close()
	bin, _, err := openVerifiedChild(local, "bin")
	if err != nil {
		return "", err
	}
	defer bin.Close()
	name := scopedUV.names[0]
	info, err := bin.Lstat(name)
	if err != nil || !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > maxBinarySize {
		return "", errors.New("无法读取已安装的 uv 入口")
	}
	file, err := projectdir.OpenFileForCheck(bin, name)
	if err != nil {
		return "", err
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil || !sameScopedBinaryFile(info, opened) {
		return "", errors.New("工作区 uv 入口已变化")
	}
	dest, err := scratch.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0700)
	if err != nil {
		return "", err
	}
	digest := sha256.New()
	written, err := copyBinaryFile(ctx, io.MultiWriter(dest, digest), io.LimitReader(file, info.Size()+1))
	if err := errors.Join(err, dest.Close()); err != nil {
		return "", err
	}
	if written != info.Size() || hex.EncodeToString(digest.Sum(nil)) != record.Digests[0] {
		return "", errors.New("工作区 uv 与安装记录不一致")
	}
	return filepath.Join(scratch.Name(), name), nil
}

const pythonRuntimeStore = "python-runtime"

func openPythonRuntimeStore() (*os.Root, error) {
	path, err := configfile.Path(pythonRuntimeStore)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(path, 0700); err != nil {
		return nil, err
	}
	path, err = filepath.EvalSymlinks(path)
	if err != nil {
		return nil, err
	}
	return os.OpenRoot(path)
}

func makePythonScratch() (*os.Root, func(), error) {
	store, err := openPythonRuntimeStore()
	if err != nil {
		return nil, nil, err
	}
	name := "work-" + rand.Text()
	scratch, err := projectdir.CreatePrivateDirectory(store, name)
	if err != nil {
		_ = store.Close()
		return nil, nil, err
	}
	return scratch, func() {
		_ = scratch.Close()
		_ = store.RemoveAll(name)
		_ = store.Close()
	}, nil
}

func ensureUVPythonBuild(ctx context.Context, install *toolInstallation, job *toolInstallJob, scratch *os.Root, uv string, env []string, key string, asset uvPythonAsset) (string, string, error) {
	id := key + "-" + asset.Build
	if !install.claimInstaller("python-build:" + id) {
		return "", "", errors.New("另一个工作区正在准备相同构建，请稍后重试。")
	}
	defer install.releaseInstaller("python-build:" + id)
	store, err := openPythonRuntimeStore()
	if err != nil {
		return "", "", err
	}
	defer store.Close()
	ready := filepath.Join(pythonRuntimeStore, id+".json")
	data, found, err := configfile.Read(ready)
	if err != nil {
		return "", "", err
	}
	if found {
		var name string
		if json.Unmarshal(data, &name) != nil || !strings.HasPrefix(name, "base-") || filepath.Base(name) != name {
			return "", "", errors.New("Python 基础构建记录无效")
		}
		published, _, err := openVerifiedChild(store, name)
		if err != nil {
			return "", "", fmt.Errorf("无法访问已使用的 Python 基础构建：%w", err)
		}
		defer published.Close()
		installed, _, err := openVerifiedChild(published, key)
		if err != nil {
			return "", "", fmt.Errorf("无法访问已使用的 Python 基础构建：%w", err)
		}
		defer installed.Close()
		build, err := readVenvText(installed, "BUILD")
		if err != nil || strings.TrimSpace(build) != asset.Build {
			return "", "", errors.New("已使用的 Python 基础构建与发行记录不符")
		}
		prefix := published.Name()
		return uvBuildExecutable(prefix, key, asset), prefix, nil
	}

	// Install into its final path. uv can use this location in macOS dylib
	// metadata, so moving a ready interpreter afterwards would break users.
	name := "base-" + rand.Text()
	build, err := projectdir.CreatePrivateDirectory(store, name)
	if err != nil {
		return "", "", err
	}
	saved := false
	defer func() {
		_ = build.Close()
		if !saved {
			_ = store.RemoveAll(name)
		}
	}()
	archiveURL, err := downloadUVPythonAsset(ctx, install, job, scratch, asset)
	if err != nil {
		return "", "", err
	}
	// Go already verified this private file against the embedded digest.
	asset.URL, asset.SHA256 = archiveURL, ""
	manifest := filepath.Join(scratch.Name(), "python.json")
	if err := configfile.WriteJSON(manifest, map[string]uvPythonAsset{key: asset}); err != nil {
		return "", "", err
	}
	install.updateProgress(job, "正在准备基础解释器…", nil)
	args := []string{"python", "install", "--offline", "--no-config", "--no-bin", "--no-registry",
		"--install-dir", build.Name(), "--python-downloads-json-url", manifest, key}
	if err := runPrivateUV(ctx, scratch.Name(), uv, args, env, &job.output); err != nil {
		return "", "", fmt.Errorf("无法安装基础解释器：%w", err)
	}
	base := uvBuildExecutable(build.Name(), key, asset)
	if err := probePreparedPython(ctx, scratch.Name(), base, env, asset.version(), uvBasePrefix(base), uvBasePrefix(base)); err != nil {
		return "", "", err
	}
	if err := ctx.Err(); err != nil {
		return "", "", err
	}
	if err := configfile.Write(ready, name); err != nil {
		return "", "", err
	}
	saved = true
	return base, build.Name(), nil
}

func downloadUVPythonAsset(ctx context.Context, install *toolInstallation, job *toolInstallJob, scratch *os.Root, asset uvPythonAsset) (string, error) {
	client, err := install.proxy.DownloadClient(ctx)
	if err != nil {
		return "", err
	}
	digest, err := hex.DecodeString(asset.SHA256)
	if err != nil {
		return "", err
	}
	// uv recognizes the archive format from the name in the local URI.
	const name = "python.tar.gz"
	file, err := scratch.OpenFile(name, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return "", err
	}
	message := "正在下载 Python " + asset.version() + "…"
	install.updateMessage(job, message)
	err = downloadVerifiedArchive(ctx, releaseHTTPClient(client), file, asset.URL, sha256.New(), digest, 256<<20, func(total int64) io.Writer {
		return &archiveDownloadProgress{total: total, report: func(percent int) {
			install.updateProgress(job, message, &percent)
		}}
	})
	if err := errors.Join(err, file.Close()); err != nil {
		return "", fmt.Errorf("无法下载或核验 Python 发行包：%w", err)
	}
	path := filepath.ToSlash(filepath.Join(scratch.Name(), name))
	address := url.URL{Scheme: "file", Path: path}
	if runtime.GOOS == "windows" {
		if tail, unc := strings.CutPrefix(path, "//"); unc {
			host, rest, _ := strings.Cut(tail, "/")
			address.Host, address.Path = host, "/"+rest
		} else {
			address.Path = "/" + path
		}
	}
	return address.String(), nil
}

func uvBuildExecutable(root, key string, asset uvPythonAsset) string {
	if runtime.GOOS == "windows" {
		return filepath.Join(root, key, "python.exe")
	}
	return filepath.Join(root, key, "bin", "python"+asset.series())
}

func uvBasePrefix(base string) string {
	if runtime.GOOS == "windows" {
		return filepath.Dir(base)
	}
	return filepath.Dir(filepath.Dir(base))
}

func privatePythonEnvironment(scratch string) []string {
	path := "/usr/bin:/bin:/usr/sbin:/sbin"
	env := []string{
		"HOME=" + scratch, "XDG_CONFIG_HOME=" + scratch, "XDG_DATA_HOME=" + scratch, "XDG_CACHE_HOME=" + scratch,
		"TMPDIR=" + scratch, "TMP=" + scratch, "TEMP=" + scratch, "UV_CACHE_DIR=" + filepath.Join(scratch, "cache"),
	}
	if runtime.GOOS == "windows" {
		system := os.Getenv("SystemRoot")
		path = filepath.Join(system, "System32")
		env = append(env, "SystemRoot="+system, "WINDIR="+system,
			"USERPROFILE="+scratch, "APPDATA="+scratch, "LOCALAPPDATA="+scratch)
	}
	return append(env, "PATH="+path)
}

func runPrivateUV(ctx context.Context, dir, path string, args, env []string, log io.Writer) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	return localcmd.RunInDirectory(ctx, dir, path, append([]string{"--no-progress", "--color", "never"}, args...), env, log, log)
}

func probePreparedPython(ctx context.Context, dir, executable string, env []string, version, prefix, basePrefix string) error {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	const script = "import json,sys; print(json.dumps([sys.version.split()[0],sys.prefix,sys.base_prefix]))"
	var stdout, stderr bytes.Buffer
	err := localcmd.RunInDirectory(ctx, dir, executable, []string{"-I", "-B", "-c", script}, env, &stdout, &stderr)
	if err != nil {
		return fmt.Errorf("无法运行已准备的 Python：%w %s", err, strings.TrimSpace(stderr.String()))
	}
	var state []string
	if json.Unmarshal(stdout.Bytes(), &state) != nil || len(state) != 3 || state[0] != version ||
		!samePythonPath(state[1], prefix) || !samePythonPath(state[2], basePrefix) {
		return errors.New("Python 返回的版本或环境路径与选定构建不一致")
	}
	return nil
}
