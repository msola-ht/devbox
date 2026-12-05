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
	"maps"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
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
	name              string
	repo              string
	versionPrefix     string
	asset             func(version string) (githubBinaryAsset, error)
	acceptLegacyAsset bool
}

type githubBinaryAsset struct {
	name             string
	checksumList     string // empty when the asset has its own .sha256 file
	certutilChecksum bool
	memberDirectory  string
	zipMatchBasename bool
}

type scopedGitHubRelease struct {
	tool   scopedBinaryTool
	source githubBinarySource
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
		install.updateMessage(ic.job, fmt.Sprintf("正在准备 %s 安装文件…", channel.source.name))
		if err := extractBinaryRelease(ctx, release, directory, channel.tool.names); err != nil {
			return preparedScopedRelease{}, err
		}
		return preparedScopedRelease{directory: directory, version: release.version, asset: release.asset.name}, nil
	})
}

func fetchAssetSHA256(ctx context.Context, client *http.Client, downloadURL string, asset githubBinaryAsset) ([]byte, error) {
	checksumFile := asset.checksumList
	if checksumFile == "" {
		checksumFile = asset.name + ".sha256"
	}
	body, err := fetchChecksumList(ctx, client, downloadURL+url.PathEscape(checksumFile))
	if err != nil {
		return nil, err
	}
	return parseAssetSHA256(body, asset)
}

func fetchChecksumList(ctx context.Context, client *http.Client, checksumURL string) (string, error) {
	return fetchReleaseText(ctx, client, checksumURL, maxChecksumBytes)
}

func fetchReleaseText(ctx context.Context, client *http.Client, url string, maxBytes int64) (string, error) {
	reqCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	response, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("发行服务返回 HTTP %d", response.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxBytes+1))
	if err != nil {
		return "", err
	}
	if int64(len(body)) > maxBytes {
		return "", errors.New("发行服务响应超出允许大小")
	}
	return string(body), nil
}

func parseAssetSHA256(body string, asset githubBinaryAsset) ([]byte, error) {
	var value string
	switch {
	case asset.checksumList != "":
		for line := range strings.SplitSeq(body, "\n") {
			fields := strings.Fields(line)
			if len(fields) == 2 && strings.TrimPrefix(fields[1], "*") == asset.name {
				value = fields[0]
				break
			}
		}
	case asset.certutilChecksum:
		lines := strings.Split(strings.TrimSpace(body), "\n")
		if len(lines) == 3 {
			value = strings.Join(strings.Fields(lines[1]), "")
		}
	default:
		value, _, _ = strings.Cut(strings.TrimSpace(body), "\n")
		fields := strings.Fields(value)
		if len(fields) != 0 {
			value = fields[0]
		}
	}
	return decodeReleaseSHA256(value)
}

func decodeReleaseSHA256(value string) ([]byte, error) {
	sum, err := hex.DecodeString(value)
	if err != nil || len(sum) != sha256.Size {
		return nil, errors.New("发行包缺少有效的 SHA-256 校验值")
	}
	return sum, nil
}

type binaryRelease struct {
	archive string
	version string
	asset   githubBinaryAsset
}

// An empty archive means the target already has the latest release and asset.
func (i *toolInstallation) downloadBinaryRelease(ctx context.Context, client *http.Client, source githubBinarySource, directory, currentVersion, currentAsset string, job *toolInstallJob) (binaryRelease, error) {
	downloadClient := releaseHTTPClient(client)
	baseURL := "https://github.com/" + source.repo + "/releases/"
	i.updateMessage(job, fmt.Sprintf("正在查询 %s 最新版本…", source.name))
	tag, err := resolveGitHubLatestTag(ctx, downloadClient, baseURL+"latest", 15*time.Second)
	if err != nil {
		return binaryRelease{}, fmt.Errorf("无法查询 %s 最新版本：%w", source.name, err)
	}
	version := strings.TrimPrefix(tag, source.versionPrefix)
	asset, err := source.asset(version)
	if err != nil {
		return binaryRelease{}, err
	}
	if current, _, _ := strings.Cut(currentVersion, " "); current != "" && current == version &&
		(currentAsset == asset.name || (source.acceptLegacyAsset && currentAsset == "")) {
		return binaryRelease{version: version, asset: asset}, nil
	}

	downloadURL := baseURL + "download/" + url.PathEscape(tag) + "/"
	sum, err := fetchAssetSHA256(ctx, downloadClient, downloadURL, asset)
	if err != nil {
		return binaryRelease{}, fmt.Errorf("无法获取 %s 校验文件：%w", source.name, err)
	}

	archive := filepath.Join(directory, asset.name)
	req, err := grab.NewRequest(archive, downloadURL+url.PathEscape(asset.name))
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
	downloader.HTTPClient = downloadClient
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
			return binaryRelease{archive: archive, version: version, asset: asset}, nil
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

func releaseHTTPClient(client *http.Client) *http.Client {
	copy := *client
	copy.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme != "https" || len(via) >= 10 {
			return errors.New("发行包下载的重定向无效")
		}
		return nil
	}
	return &copy
}

func extractBinaryRelease(ctx context.Context, release binaryRelease, bin string, names []string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.Mkdir(bin, 0755); err != nil {
		return err
	}
	asset := release.asset
	members := archiveMembers(asset.memberDirectory, names)
	switch {
	case strings.HasSuffix(asset.name, ".zip"):
		return extractBinaryZip(ctx, release.archive, bin, members, asset.zipMatchBasename)
	case strings.HasSuffix(asset.name, ".tar.gz"):
		return extractBinaryTarGz(ctx, release.archive, bin, members)
	default:
		if len(names) != 1 {
			return errors.New("独立二进制发行文件只能提供一个工具入口")
		}
		file, err := os.Open(release.archive)
		if err != nil {
			return err
		}
		defer file.Close()
		return extractBinaryFile(ctx, bin, names[0], file)
	}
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

func extractBinaryTarGz(ctx context.Context, archive, bin string, remaining map[string]string) error {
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
	reader := tar.NewReader(compressed)
	for len(remaining) > 0 {
		if err := ctx.Err(); err != nil {
			return err
		}
		entry, err := reader.Next()
		if err == io.EOF {
			return missingBinaryMembers(remaining)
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

func extractBinaryZip(ctx context.Context, archive, bin string, remaining map[string]string, matchBasename bool) error {
	reader, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer reader.Close()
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
	return missingBinaryMembers(remaining)
}

func missingBinaryMembers(remaining map[string]string) error {
	return fmt.Errorf("发行包缺少所需的工具文件（%s）", strings.Join(slices.Sorted(maps.Values(remaining)), "、"))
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
	if written == 0 || written > maxBinarySize {
		return fmt.Errorf("发行包中的 %s 大小无效", name)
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
