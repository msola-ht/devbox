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
	uvReleaseLatestURL = "https://github.com/astral-sh/uv/releases/latest"
	uvReleaseDownload  = "https://github.com/astral-sh/uv/releases/download/"
	maxUVBinarySize    = 128 << 20
	maxChecksumBytes   = 4096
)

func uvBinaryNames() (uvName, uvxName string) {
	if runtime.GOOS == "windows" {
		return "uv.exe", "uvx.exe"
	}
	return "uv", "uvx"
}

func uvReleaseAssetName() (string, error) {
	var arch string
	switch runtime.GOARCH {
	case "arm64":
		arch = "aarch64"
	case "amd64":
		arch = "x86_64"
	default:
		return "", fmt.Errorf("当前架构 %s 不支持 uv 安装", runtime.GOARCH)
	}
	switch runtime.GOOS {
	case "darwin":
		return "uv-" + arch + "-apple-darwin.tar.gz", nil
	case "linux":
		return "uv-" + arch + "-unknown-linux-musl.tar.gz", nil
	case "windows":
		return "uv-" + arch + "-pc-windows-msvc.zip", nil
	default:
		return "", fmt.Errorf("当前平台 %s 不支持 uv 安装", runtime.GOOS)
	}
}

func fetchUVAssetSHA256(ctx context.Context, client *http.Client, checksumURL string) ([]byte, error) {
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
	body, err := io.ReadAll(io.LimitReader(response.Body, maxChecksumBytes))
	if err != nil {
		return nil, err
	}
	fields := strings.Fields(string(body))
	if len(fields) == 0 {
		return nil, errors.New("uv 校验文件内容为空")
	}
	sum, err := hex.DecodeString(fields[0])
	if err != nil || len(sum) != sha256.Size {
		return nil, errors.New("uv 发行包缺少有效的 SHA-256 校验值")
	}
	return sum, nil
}

type uvRelease struct {
	archive string
	version string
	asset   string
}

// An empty archive means the target already has the latest release and asset.
func (i *toolInstallation) downloadUVRelease(ctx context.Context, client *http.Client, directory, currentVersion, currentAsset string, job *toolInstallJob) (uvRelease, error) {
	name, err := uvReleaseAssetName()
	if err != nil {
		return uvRelease{}, err
	}
	downloadClient := *client
	downloadClient.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme != "https" || len(via) >= 10 {
			return errors.New("uv 下载的重定向无效")
		}
		return nil
	}
	i.updateMessage(job, "正在查询 uv 最新版本…")
	tag, err := resolveGitHubLatestTag(ctx, &downloadClient, uvReleaseLatestURL, 15*time.Second)
	if err != nil {
		return uvRelease{}, fmt.Errorf("无法查询 uv 最新版本：%w", err)
	}
	if current, _, _ := strings.Cut(currentVersion, " "); current != "" && current == tag &&
		(currentAsset == name || (runtime.GOOS != "linux" && currentAsset == "")) {
		return uvRelease{version: tag, asset: name}, nil
	}

	assetURL := uvReleaseDownload + tag + "/" + name
	checksumURL := assetURL + ".sha256"
	sum, err := fetchUVAssetSHA256(ctx, &downloadClient, checksumURL)
	if err != nil {
		return uvRelease{}, fmt.Errorf("无法获取 uv 校验文件：%w", err)
	}

	archive := filepath.Join(directory, name)
	req, err := grab.NewRequest(archive, assetURL)
	if err != nil {
		return uvRelease{}, err
	}
	req.SetChecksum(sha256.New(), sum, true)
	req.AfterCopy = func(*grab.Response) error {
		percent := 100
		i.updateProgress(job, "正在校验 uv 发行包…", &percent)
		return nil
	}
	downloader := grab.NewClient()
	downloader.HTTPClient = &downloadClient
	downloadCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()

	const downloading = "正在下载 uv…"
	percent := 0
	i.updateProgress(job, downloading, &percent)
	response := downloader.Do(req.WithContext(downloadCtx))
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-response.Done:
			if err := response.Err(); err != nil {
				return uvRelease{}, fmt.Errorf("无法下载或校验 uv 发行包：%w", err)
			}
			return uvRelease{archive: archive, version: tag, asset: name}, nil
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

func extractUVRelease(ctx context.Context, archive, bin string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if strings.HasSuffix(archive, ".zip") {
		return extractUVZip(ctx, archive, bin)
	}
	return extractUVTarGz(ctx, archive, bin)
}

func extractUVTarGz(ctx context.Context, archive, bin string) error {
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
	remaining := map[string]string{directory + "/uv": "uv", directory + "/uvx": "uvx"}
	reader := tar.NewReader(compressed)
	for len(remaining) > 0 {
		if err := ctx.Err(); err != nil {
			return err
		}
		entry, err := reader.Next()
		if err == io.EOF {
			return errors.New("uv 发行包缺少 uv 或 uvx")
		}
		if err != nil {
			return err
		}
		name, needed := remaining[entry.Name]
		if !needed {
			continue
		}
		if entry.Typeflag != tar.TypeReg || entry.Size <= 0 || entry.Size > maxUVBinarySize {
			return fmt.Errorf("发行包中的 %s 不是可用的工具文件", name)
		}
		output, err := os.OpenFile(filepath.Join(bin, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0755)
		if err != nil {
			return err
		}
		_, copyErr := copyUVFile(ctx, output, io.LimitReader(reader, maxUVBinarySize+1))
		if err := errors.Join(copyErr, output.Close()); err != nil {
			return err
		}
		delete(remaining, entry.Name)
	}
	return nil
}

func extractUVZip(ctx context.Context, archive, bin string) error {
	reader, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer reader.Close()
	if err := os.Mkdir(bin, 0755); err != nil {
		return err
	}

	uvName, uvxName := uvBinaryNames()
	remaining := map[string]struct{}{uvName: {}, uvxName: {}}
	for _, entry := range reader.File {
		if err := ctx.Err(); err != nil {
			return err
		}
		if entry.FileInfo().IsDir() {
			continue
		}
		base := filepath.Base(entry.Name)
		if _, needed := remaining[base]; !needed {
			continue
		}
		if !entry.Mode().IsRegular() || entry.UncompressedSize64 == 0 || entry.UncompressedSize64 > maxUVBinarySize {
			return fmt.Errorf("发行包中的 %s 不是可用的工具文件", base)
		}
		src, err := entry.Open()
		if err != nil {
			return err
		}
		dst, err := os.OpenFile(filepath.Join(bin, base), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0755)
		if err != nil {
			_ = src.Close()
			return err
		}
		written, copyErr := copyUVFile(ctx, dst, io.LimitReader(src, maxUVBinarySize+1))
		closeErr := errors.Join(dst.Close(), src.Close())
		if copyErr != nil || closeErr != nil {
			return errors.Join(copyErr, closeErr)
		}
		if written > maxUVBinarySize {
			return fmt.Errorf("发行包中的 %s 超出允许大小", base)
		}
		delete(remaining, base)
		if len(remaining) == 0 {
			return nil
		}
	}
	return errors.New("uv 发行包缺少 uv 或 uvx")
}

func copyUVFile(ctx context.Context, dst io.Writer, src io.Reader) (int64, error) {
	return io.CopyBuffer(dst, uvFileReader{ctx: ctx, Reader: src}, make([]byte, 64<<10))
}

type uvFileReader struct {
	ctx context.Context
	io.Reader
}

func (r uvFileReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	n, err := r.Reader.Read(p)
	if canceled := r.ctx.Err(); canceled != nil {
		return 0, canceled
	}
	return n, err
}
