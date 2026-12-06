package devtools

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/ecdsa"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

const pnpmRegistry = "https://registry.npmjs.org"
const pnpmReleaseMajor = 12

var pnpmReleaseTag = fmt.Sprintf("latest-%d", pnpmReleaseMajor)

type pnpmReleaseEngine struct{}

func (pnpmReleaseEngine) cancelMessage(recipe installRecipe) string {
	return defaultInstallCancelMessage(recipe)
}

func (pnpmReleaseEngine) run(ctx context.Context, ic installContext) (ToolInstallStatus, string) {
	i := &ic.service.installation
	var client *http.Client
	defer func() {
		if client != nil {
			client.CloseIdleConnections()
		}
	}()
	return scopedPNPMBundle.run(ctx, ic, inspectPNPMBundleState, func(ctx context.Context, installedVersion string) (scopedBundleRelease, error) {
		i.updateMessage(ic.job, fmt.Sprintf("正在查询 pnpm %d…", pnpmReleaseMajor))
		raw, err := i.proxy.DownloadClient(ctx)
		if err != nil {
			return scopedBundleRelease{}, fmt.Errorf("无法查询 pnpm 发行版本：%w", err)
		}
		client = pnpmRegistryClient(raw)
		common, err := readPNPMPackage(ctx, client, "pnpm", pnpmReleaseTag)
		if err != nil {
			return scopedBundleRelease{}, fmt.Errorf("无法查询 pnpm 发行版本：%w", err)
		}
		candidate, _ := parsePNPMVersion(common.Version)
		if installed, ok := parsePNPMVersion(installedVersion); ok && slices.Compare(candidate[:], installed[:]) < 0 {
			return scopedBundleRelease{}, errors.New("发行版本低于已安装的 pnpm，已保留当前版本。")
		}
		return scopedBundleRelease{version: common.Version, prepare: func(staging, bundle *os.Root) (scopedBundlePublication, error) {
			native, err := readPNPMPackage(ctx, client, pnpmPlatformPackage(detectHostPlatform()), common.Version)
			if err != nil {
				return scopedBundlePublication{}, fmt.Errorf("无法查询 pnpm 平台发行包：%w", err)
			}
			fmt.Fprintf(&ic.job.output, "pnpm %s：%s 和 %s\n", common.Version, native.Name, common.Name)
			if err := preparePNPMRelease(ctx, client, staging, bundle, native, common, func(message string) {
				i.updateMessage(ic.job, message)
			}); err != nil {
				return scopedBundlePublication{}, err
			}
			i.updateMessage(ic.job, "正在核对 pnpm 与随附工具…")
			record, err := preparePNPMRecord(ctx, bundle, common.Version)
			return scopedBundlePublication{record: record}, err
		}}, nil
	})
}

// Public npm Registry key pinned by pnpm's official get.pnpm.io installer.
const pnpmRegistryKeyID = "SHA256:DhQ8wR5APBvFHLF/+Tc+AYvPOdTpcIDqOhxsBHRwC7U"
const pnpmRegistryKey = "MFkwEwYHKoZIzj0CAQYIKoZIzj0DAQcDQgAEY6Ya7W++7aUPzvMTrezH6Ycx3c+HOKYCcNGybJZSCJq/fd7Qa8uuAKtdIkUQtQiEKERhAmE5lMMJhP8OkDOa2g=="

var pnpmSigningKey = sync.OnceValues(func() (*ecdsa.PublicKey, error) {
	der, err := base64.StdEncoding.DecodeString(pnpmRegistryKey)
	if err != nil {
		return nil, err
	}
	key, err := x509.ParsePKIXPublicKey(der)
	if err != nil {
		return nil, err
	}
	public, ok := key.(*ecdsa.PublicKey)
	if !ok {
		return nil, errors.New("npm Registry 公钥类型无效")
	}
	return public, nil
})

func pnpmPlatformPackage(platform hostPlatform) string {
	osName, arch := platform.goos, platform.goarch
	if osName == "windows" {
		osName = "win32"
	}
	if arch == "amd64" {
		arch = "x64"
	}
	return "@pnpm/exe." + osName + "-" + arch
}

func isPNPMRegistryURL(u *url.URL) bool {
	return u.Scheme == "https" && u.Host == "registry.npmjs.org" && u.User == nil
}

func pnpmRegistryClient(client *http.Client) *http.Client {
	copy := releaseHTTPClient(client)
	checkHTTPS := copy.CheckRedirect
	copy.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if !isPNPMRegistryURL(req.URL) {
			return errors.New("pnpm 下载跳转到了非官方 npm Registry")
		}
		return checkHTTPS(req, via)
	}
	return copy
}

type pnpmPackage struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Dist    struct {
		Tarball    string `json:"tarball"`
		Integrity  string `json:"integrity"`
		Signatures []struct {
			KeyID     string `json:"keyid"`
			Signature string `json:"sig"`
		} `json:"signatures"`
	} `json:"dist"`
	sum []byte
}

func readPNPMPackage(ctx context.Context, client *http.Client, name, selector string) (pnpmPackage, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	var m pnpmPackage
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, pnpmRegistry+"/"+url.PathEscape(name)+"/"+url.PathEscape(selector), nil)
	if err != nil {
		return m, err
	}
	response, err := client.Do(request)
	if err != nil {
		return m, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return m, fmt.Errorf("npm Registry 返回 HTTP %d", response.StatusCode)
	}
	const maxMetadata = 1 << 20
	data, err := io.ReadAll(io.LimitReader(response.Body, maxMetadata+1))
	if err != nil {
		return m, err
	}
	if len(data) > maxMetadata || json.Unmarshal(data, &m) != nil {
		return m, errors.New("npm Registry 包信息无效")
	}
	version, valid := parsePNPMVersion(m.Version)
	if m.Name != name || !valid || version[0] != pnpmReleaseMajor ||
		(selector != pnpmReleaseTag && m.Version != selector) {
		return m, fmt.Errorf("npm Registry 返回的 %s 发行版本不匹配", name)
	}
	tarball, err := url.Parse(m.Dist.Tarball)
	if err != nil || !isPNPMRegistryURL(tarball) {
		return m, fmt.Errorf("%s 发行包地址不属于官方 npm Registry", name)
	}
	integrity, ok := strings.CutPrefix(m.Dist.Integrity, "sha512-")
	m.sum, err = base64.StdEncoding.Strict().DecodeString(integrity)
	if !ok || err != nil || len(m.sum) != sha512.Size {
		return m, fmt.Errorf("%s 缺少有效的 SHA-512 摘要", name)
	}
	key, err := pnpmSigningKey()
	if err != nil {
		return m, err
	}
	message := sha256.Sum256([]byte(name + "@" + m.Version + ":" + m.Dist.Integrity))
	for _, entry := range m.Dist.Signatures {
		if entry.KeyID != pnpmRegistryKeyID {
			continue
		}
		signature, err := base64.StdEncoding.Strict().DecodeString(entry.Signature)
		if err == nil && ecdsa.VerifyASN1(key, message[:], signature) {
			return m, nil
		}
		return m, fmt.Errorf("%s 的 npm Registry 签名无效", name)
	}
	if len(m.Dist.Signatures) == 0 {
		return m, fmt.Errorf("%s 缺少 npm Registry 签名", name)
	}
	return m, errors.New("npm Registry 签名密钥已变化，请更新 Devbox 后重试")
}

func preparePNPMRelease(ctx context.Context, client *http.Client, stage, bundle *os.Root, native, common pnpmPackage, progress func(string)) error {
	for _, pkg := range []struct {
		info     pnpmPackage
		path     string
		dir      bool
		progress string
	}{
		{native, pnpmEntryName(), false, "正在下载 pnpm 程序（1/2）…"},
		{common, "dist", true, "正在下载 pnpm 随附工具（2/2）…"},
	} {
		progress(pkg.progress)
		if err := withPrivateArchive(stage, func(archive *os.File) error {
			if err := downloadVerifiedArchive(ctx, client, archive, pkg.info.Dist.Tarball, sha512.New(), pkg.info.sum, 64<<20, nil); err != nil {
				return err
			}
			return unpackPNPMPackage(ctx, bundle, archive, pkg.path, pkg.dir)
		}); err != nil {
			return fmt.Errorf("无法准备 %s：%w", pkg.info.Name, err)
		}
	}
	return nil
}

// Read only the known package member or subtree. Its published layout uses
// regular files and directories, including the companion node-gyp scripts.
func unpackPNPMPackage(ctx context.Context, root *os.Root, archive *os.File, wanted string, tree bool) error {
	stream, err := gzip.NewReader(archive)
	if err != nil {
		return err
	}
	defer stream.Close()
	t := tar.NewReader(stream)
	const maxUnpacked = 128 << 20
	const maxEntries = 10000
	var total int64
	count, found := 0, false
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		h, err := t.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		count++
		if count > maxEntries || h.Size < 0 || h.Size > maxUnpacked-total {
			return errors.New("pnpm 归档超出解包上限")
		}
		total += h.Size
		rel, ok := strings.CutPrefix(strings.TrimSuffix(h.Name, "/"), "package/")
		if !ok || (rel != wanted && (!tree || !strings.HasPrefix(rel, wanted+"/"))) {
			if _, err := copyBinaryFile(ctx, io.Discard, t); err != nil {
				return err
			}
			continue
		}
		if !fs.ValidPath(rel) || strings.ContainsAny(rel, `\:`) {
			return fmt.Errorf("pnpm 发行包路径无效：%s", rel)
		}
		filename := filepath.FromSlash(rel)
		if h.Typeflag == tar.TypeDir && tree {
			if err := root.MkdirAll(filename, 0755); err != nil {
				return err
			}
			continue
		}
		if h.Typeflag != tar.TypeReg || (tree && rel == wanted) {
			return fmt.Errorf("pnpm 发行包文件类型无效：%s", rel)
		}
		if err := root.MkdirAll(filepath.Dir(filename), 0755); err != nil {
			return err
		}
		mode := fs.FileMode(0644) | h.FileInfo().Mode().Perm()&0111
		if !tree {
			mode = 0755
		}
		file, err := root.OpenFile(filename, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
		if err != nil {
			return err
		}
		_, err = copyBinaryFile(ctx, file, t)
		if err := errors.Join(err, file.Close()); err != nil {
			return err
		}
		found = true
	}
	if !found {
		return fmt.Errorf("pnpm 官方发行包缺少 %s", wanted)
	}
	return nil
}
