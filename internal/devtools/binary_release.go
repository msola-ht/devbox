package devtools

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/cavaliergopher/grab/v3"
)

const (
	maxBinarySize    = 128 << 20
	maxChecksumBytes = 4096
)

func executableName(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

type githubBinarySource struct {
	name                      string
	repo                      string
	versionedAssetName        bool
	certutilChecksumOnWindows bool
	acceptLegacyAsset         bool
	zipMatchBasename          bool
}

var uvReleaseSource = githubBinarySource{
	name: "uv", repo: "astral-sh/uv",
	acceptLegacyAsset: runtime.GOOS != "linux",
	zipMatchBasename:  true,
}

type scopedGitHubRelease struct {
	tool   scopedBinaryTool
	source githubBinarySource
}

var uvWorkspaceRelease = scopedGitHubRelease{tool: scopedUV, source: uvReleaseSource}

var ripgrepWorkspaceRelease = scopedGitHubRelease{
	tool: scopedRipgrep,
	source: githubBinarySource{
		name: "ripgrep", repo: "BurntSushi/ripgrep",
		versionedAssetName: true, certutilChecksumOnWindows: true,
	},
}

func (channel scopedGitHubRelease) run(ctx context.Context, ic installContext) (ToolInstallStatus, string) {
	install := &ic.service.installation
	return channel.tool.run(ctx, ic, func(ctx context.Context, temp, currentVersion, currentAsset string) (preparedScopedRelease, error) {
		client, err := install.proxy.DownloadClient(ctx)
		if err != nil {
			return preparedScopedRelease{}, fmt.Errorf("无法准备 %s 下载（%w）", channel.source.name, err)
		}
		defer client.CloseIdleConnections()
		release, err := install.downloadBinaryRelease(ctx, client, channel.source, temp, currentVersion, currentAsset, ic.job)
		if err != nil || release.archive == "" {
			return preparedScopedRelease{}, err
		}
		directory := filepath.Join(temp, "bin")
		install.updateMessage(ic.job, fmt.Sprintf("正在解包并检查 %s…", channel.source.name))
		if err := extractBinaryRelease(ctx, release.archive, directory, channel.tool.names, channel.source.zipMatchBasename); err != nil {
			return preparedScopedRelease{}, err
		}
		return preparedScopedRelease{directory: directory, version: release.version, asset: release.asset}, nil
	})
}

func (source githubBinarySource) assetName(tag string) (string, error) {
	prefix := source.name
	if source.versionedAssetName {
		prefix += "-" + tag
	}
	var arch string
	switch runtime.GOARCH {
	case "arm64":
		arch = "aarch64"
	case "amd64":
		arch = "x86_64"
	default:
		return "", fmt.Errorf("当前架构 %s 不支持 %s 安装", runtime.GOARCH, source.name)
	}
	switch runtime.GOOS {
	case "darwin":
		return prefix + "-" + arch + "-apple-darwin.tar.gz", nil
	case "linux":
		return prefix + "-" + arch + "-unknown-linux-musl.tar.gz", nil
	case "windows":
		return prefix + "-" + arch + "-pc-windows-msvc.zip", nil
	default:
		return "", fmt.Errorf("当前平台 %s 不支持 %s 安装", runtime.GOOS, source.name)
	}
}

func fetchAssetSHA256(ctx context.Context, client *http.Client, checksumURL string, certutil bool) ([]byte, error) {
	reqCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, checksumURL, nil)
	if err != nil {
		return nil, err
	}
	response, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub 返回 HTTP %d", response.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxChecksumBytes+1))
	if err != nil {
		return nil, err
	}
	if len(body) > maxChecksumBytes {
		return nil, errors.New("发行包校验文件超出允许大小")
	}
	return parseAssetSHA256(string(body), certutil)
}

func parseAssetSHA256(body string, certutil bool) ([]byte, error) {
	var value string
	if certutil {
		lines := strings.Split(strings.TrimSpace(body), "\n")
		if len(lines) == 3 {
			value = strings.Join(strings.Fields(lines[1]), "")
		}
	} else {
		value, _, _ = strings.Cut(strings.TrimSpace(body), "\n")
		fields := strings.Fields(value)
		if len(fields) != 0 {
			value = fields[0]
		}
	}
	sum, err := hex.DecodeString(value)
	if err != nil || len(sum) != sha256.Size {
		return nil, errors.New("发行包缺少有效的 SHA-256 校验值")
	}
	return sum, nil
}

type binaryRelease struct {
	archive string
	version string
	asset   string
}

// An empty archive means the target already has the latest release and asset.
func (i *toolInstallation) downloadBinaryRelease(ctx context.Context, client *http.Client, source githubBinarySource, directory, currentVersion, currentAsset string, job *toolInstallJob) (binaryRelease, error) {
	downloadClient := *client
	downloadClient.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme != "https" || len(via) >= 10 {
			return errors.New("发行包下载的重定向无效")
		}
		return nil
	}
	baseURL := "https://github.com/" + source.repo + "/releases/"
	i.updateMessage(job, fmt.Sprintf("正在查询 %s 最新版本…", source.name))
	tag, err := resolveGitHubLatestTag(ctx, &downloadClient, baseURL+"latest", 15*time.Second)
	if err != nil {
		return binaryRelease{}, fmt.Errorf("无法查询 %s 最新版本：%w", source.name, err)
	}
	name, err := source.assetName(tag)
	if err != nil {
		return binaryRelease{}, err
	}
	if current, _, _ := strings.Cut(currentVersion, " "); current != "" && current == tag &&
		(currentAsset == name || (source.acceptLegacyAsset && currentAsset == "")) {
		return binaryRelease{version: tag, asset: name}, nil
	}

	assetURL := baseURL + "download/" + tag + "/" + name
	checksumURL := assetURL + ".sha256"
	sum, err := fetchAssetSHA256(ctx, &downloadClient, checksumURL, source.certutilChecksumOnWindows && runtime.GOOS == "windows")
	if err != nil {
		return binaryRelease{}, fmt.Errorf("无法获取 %s 校验文件：%w", source.name, err)
	}

	archive := filepath.Join(directory, name)
	req, err := grab.NewRequest(archive, assetURL)
	if err != nil {
		return binaryRelease{}, err
	}
	req.SetChecksum(sha256.New(), sum, true)
	req.AfterCopy = func(*grab.Response) error {
		percent := 100
		i.updateProgress(job, fmt.Sprintf("正在校验 %s 发行包…", source.name), &percent)
		return nil
	}
	downloader := grab.NewClient()
	downloader.HTTPClient = &downloadClient
	downloadCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()

	downloading := fmt.Sprintf("正在下载 %s…", source.name)
	percent := 0
	i.updateProgress(job, downloading, &percent)
	response := downloader.Do(req.WithContext(downloadCtx))
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-response.Done:
			if err := response.Err(); err != nil {
				return binaryRelease{}, fmt.Errorf("无法下载或校验 %s 发行包：%w", source.name, err)
			}
			return binaryRelease{archive: archive, version: tag, asset: name}, nil
		case <-ticker.C:
			if total := response.Size(); total > 0 {
				if received := response.BytesComplete(); received < total {
					percent := int(float64(received) / float64(total) * 100)
					i.updateProgress(job, downloading, &percent)
				}
			}
		}
	}
}

func extractBinaryRelease(ctx context.Context, archive, bin string, names []string, zipMatchBasename bool) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if strings.HasSuffix(archive, ".zip") {
		return extractBinaryZip(ctx, archive, bin, names, zipMatchBasename)
	}
	return extractBinaryTarGz(ctx, archive, bin, names)
}

func archiveMembers(directory string, names []string) map[string]string {
	members := make(map[string]string, len(names))
	for _, name := range names {
		entry := name
		if directory != "" {
			entry = directory + "/" + name
		}
		members[entry] = name
	}
	return members
}

func extractBinaryTarGz(ctx context.Context, archive, bin string, names []string) error {
	file, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer file.Close()
	compressed, err := gzip.NewReader(file)
	if err != nil {
		return err
	}
	defer compressed.Close()
	if err := os.Mkdir(bin, 0755); err != nil {
		return err
	}

	directory := strings.TrimSuffix(filepath.Base(archive), ".tar.gz")
	remaining := archiveMembers(directory, names)
	reader := tar.NewReader(compressed)
	for len(remaining) > 0 {
		if err := ctx.Err(); err != nil {
			return err
		}
		entry, err := reader.Next()
		if err == io.EOF {
			return fmt.Errorf("发行包缺少所需的工具文件（%s）", strings.Join(names, "、"))
		}
		if err != nil {
			return err
		}
		name, needed := remaining[entry.Name]
		if !needed {
			continue
		}
		if entry.Typeflag != tar.TypeReg || entry.Size <= 0 || entry.Size > maxBinarySize {
			return fmt.Errorf("发行包中的 %s 不是可用的工具文件", name)
		}
		if err := extractBinaryFile(ctx, bin, name, reader); err != nil {
			return err
		}
		delete(remaining, entry.Name)
	}
	return nil
}

func extractBinaryZip(ctx context.Context, archive, bin string, names []string, matchBasename bool) error {
	reader, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer reader.Close()
	if err := os.Mkdir(bin, 0755); err != nil {
		return err
	}

	directory := strings.TrimSuffix(filepath.Base(archive), ".zip")
	if matchBasename {
		directory = ""
	}
	remaining := archiveMembers(directory, names)
	for _, entry := range reader.File {
		if err := ctx.Err(); err != nil {
			return err
		}
		if entry.FileInfo().IsDir() {
			continue
		}
		key := entry.Name
		if matchBasename {
			key = filepath.Base(key)
		}
		name, needed := remaining[key]
		if !needed {
			continue
		}
		if !entry.Mode().IsRegular() || entry.UncompressedSize64 == 0 || entry.UncompressedSize64 > maxBinarySize {
			return fmt.Errorf("发行包中的 %s 不是可用的工具文件", name)
		}
		src, err := entry.Open()
		if err != nil {
			return err
		}
		if err := errors.Join(extractBinaryFile(ctx, bin, name, src), src.Close()); err != nil {
			return err
		}
		delete(remaining, key)
		if len(remaining) == 0 {
			return nil
		}
	}
	return fmt.Errorf("发行包缺少所需的工具文件（%s）", strings.Join(names, "、"))
}

func extractBinaryFile(ctx context.Context, bin, name string, src io.Reader) error {
	dst, err := os.OpenFile(filepath.Join(bin, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0755)
	if err != nil {
		return err
	}
	written, copyErr := copyBinaryFile(ctx, dst, io.LimitReader(src, maxBinarySize+1))
	if err := errors.Join(copyErr, dst.Close()); err != nil {
		return err
	}
	if written > maxBinarySize {
		return fmt.Errorf("发行包中的 %s 超出允许大小", name)
	}
	return nil
}

func copyBinaryFile(ctx context.Context, dst io.Writer, src io.Reader) (int64, error) {
	return io.CopyBuffer(dst, binaryFileReader{ctx: ctx, Reader: src}, make([]byte, 64<<10))
}

type binaryFileReader struct {
	ctx context.Context
	io.Reader
}

func (r binaryFileReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	n, err := r.Reader.Read(p)
	if canceled := r.ctx.Err(); canceled != nil {
		return 0, canceled
	}
	return n, err
}
