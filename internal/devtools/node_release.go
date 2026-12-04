package devtools

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const nodeReleaseBase = "https://nodejs.org/dist/"
const nodeReleaseLine = "24"

var nodeReleaseVersion = regexp.MustCompile(`^v` + nodeReleaseLine + `\.[0-9]+\.[0-9]+$`)

func nodePlatformAtLeast(version string, minMajor, minMinor int) bool {
	majorPart, rest, _ := strings.Cut(version, ".")
	minorPart, _, _ := strings.Cut(rest, ".")
	major, majorErr := strconv.Atoi(majorPart)
	minor, minorErr := strconv.Atoi(minorPart)
	return majorErr == nil && minorErr == nil && (major > minMajor || (major == minMajor && minor >= minMinor))
}

func nodeAssetSuffix() string {
	arch := runtime.GOARCH
	if arch == "amd64" {
		arch = "x64"
	}
	if runtime.GOOS == "windows" {
		return "-win-" + arch + ".zip"
	}
	return "-" + runtime.GOOS + "-" + arch + ".tar.gz"
}

type nodeRelease struct {
	version string
	name    string
	sum     []byte
}

const maxNodeArchiveBytes = 128 << 20

// Download directly into the open private file. Hash the bytes sent to that
// handle and rewind it for extraction; there is no pathname reopen in between.
func (i *toolInstallation) downloadNodeArchive(ctx context.Context, client *http.Client, archive *os.File, release nodeRelease, job *toolInstallJob) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, nodeReleaseBase+release.version+"/"+release.name, nil)
	if err != nil {
		return err
	}
	const message = "正在下载 Node.js…"
	i.updateMessage(job, message)
	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("无法下载 Node.js：%w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("Node.js 发行服务返回 HTTP %d", response.StatusCode)
	}
	if response.ContentLength > maxNodeArchiveBytes {
		return errors.New("Node.js 发行包超出下载上限")
	}
	digest := sha256.New()
	progress := &nodeDownloadProgress{total: response.ContentLength, report: func(percent int) {
		i.updateProgress(job, message, &percent)
	}}
	written, err := copyBinaryFile(ctx, io.MultiWriter(archive, digest, progress), io.LimitReader(response.Body, maxNodeArchiveBytes+1))
	if err != nil {
		return fmt.Errorf("无法保存 Node.js 发行包：%w", err)
	}
	if written > maxNodeArchiveBytes {
		return errors.New("Node.js 发行包超出下载上限")
	}
	if !bytes.Equal(digest.Sum(nil), release.sum) {
		return errors.New("Node.js 发行包与官方 SHA-256 校验值不一致")
	}
	percent := 100
	i.updateProgress(job, "正在准备 Node.js 和 npm…", &percent)
	_, err = archive.Seek(0, io.SeekStart)
	return err
}

type nodeDownloadProgress struct {
	total, received int64
	last            time.Time
	report          func(int)
}

func (p *nodeDownloadProgress) Write(data []byte) (int, error) {
	p.received += int64(len(data))
	if p.total > p.received && time.Since(p.last) >= 200*time.Millisecond {
		p.report(int(p.received * 100 / p.total))
		p.last = time.Now()
	}
	return len(data), nil
}

func selectNodeRelease(list string) (nodeRelease, error) {
	suffix := nodeAssetSuffix()
	for line := range strings.SplitSeq(list, "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 {
			continue
		}
		name := strings.TrimPrefix(fields[1], "*")
		if !strings.HasPrefix(name, "node-") || !strings.HasSuffix(name, suffix) {
			continue
		}
		version := strings.TrimSuffix(strings.TrimPrefix(name, "node-"), suffix)
		if !nodeReleaseVersion.MatchString(version) {
			continue
		}
		sum, err := decodeReleaseSHA256(fields[0])
		return nodeRelease{version: version, name: name, sum: sum}, err
	}
	return nodeRelease{}, errors.New("官方校验清单没有当前平台的 Node.js 发行包")
}

// Only the upstream POSIX entry points are links. Create them after extracting
// the regular files, so an archive entry cannot use a link as a parent directory.
var nodeReleaseLinks = map[string]string{
	"bin/npm":      "../lib/node_modules/npm/bin/npm-cli.js",
	"bin/npx":      "../lib/node_modules/npm/bin/npx-cli.js",
	"bin/corepack": "../lib/node_modules/corepack/dist/corepack.js",
}

func unpackNodeRelease(ctx context.Context, root *os.Root, archive *os.File, name string) error {
	prefix := strings.TrimSuffix(strings.TrimSuffix(name, ".tar.gz"), ".zip")
	const maxBytes = 512 << 20
	const maxEntries = 20000
	var total int64
	var count int
	put := func(full string, mode fs.FileMode, size int64, contents io.Reader) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		full = strings.TrimSuffix(full, "/")
		if full == prefix && mode.IsDir() {
			return nil
		}
		rel, ok := strings.CutPrefix(full, prefix+"/")
		if !ok || !fs.ValidPath(rel) || rel == "." || strings.ContainsAny(rel, `\:`) {
			return fmt.Errorf("Node.js 发行包路径无效：%s", full)
		}
		count++
		if count > maxEntries || size < 0 || size > maxBytes-total {
			return errors.New("Node.js 发行包超出解包上限")
		}
		total += size
		rel = filepath.FromSlash(rel)
		if mode.IsDir() {
			return root.MkdirAll(rel, 0755)
		}
		if !mode.IsRegular() {
			return fmt.Errorf("Node.js 发行包文件类型无效：%s", full)
		}
		if err := root.MkdirAll(filepath.Dir(rel), 0755); err != nil {
			return err
		}
		f, err := root.OpenFile(rel, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644|mode.Perm()&0111)
		if err != nil {
			return err
		}
		written, err := copyBinaryFile(ctx, f, io.LimitReader(contents, size+1))
		if err := errors.Join(err, f.Close()); err != nil {
			return err
		}
		if written != size {
			return fmt.Errorf("Node.js 发行包文件大小不符：%s", full)
		}
		return nil
	}
	if strings.HasSuffix(name, ".zip") {
		info, err := archive.Stat()
		if err != nil {
			return err
		}
		z, err := zip.NewReader(archive, info.Size())
		if err != nil {
			return err
		}
		for _, entry := range z.File {
			if rel, ok := strings.CutPrefix(entry.Name, prefix+"/"); ok && isWindowsNPMLauncher(rel) {
				continue
			}
			if entry.UncompressedSize64 > maxBytes {
				return errors.New("Node.js 发行包超出解包上限")
			}
			body, err := entry.Open()
			if err != nil {
				return err
			}
			if err := errors.Join(put(entry.Name, entry.Mode(), int64(entry.UncompressedSize64), body), body.Close()); err != nil {
				return err
			}
		}
		// The upstream launchers can redirect to npm from a user's configured
		// prefix. Keep workspace commands bound to this bundle's own CLI.
		for _, tool := range []string{"npm", "npx"} {
			cmd := "@ECHO OFF\r\nSETLOCAL DisableDelayedExpansion\r\n" +
				`"%~dp0node.exe" "%~dp0node_modules\npm\bin\` + tool + "-cli.js\" %*\r\n"
			sh := "#!/bin/sh\n" +
				`basedir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd) || exit 1` + "\n" +
				`exec "$basedir/node.exe" "$basedir/node_modules/npm/bin/` + tool + `-cli.js" "$@"` + "\n"
			if err := put(prefix+"/"+tool+".cmd", 0755, int64(len(cmd)), strings.NewReader(cmd)); err != nil {
				return err
			}
			if err := put(prefix+"/"+tool, 0755, int64(len(sh)), strings.NewReader(sh)); err != nil {
				return err
			}
		}
		return nil
	}
	compressed, err := gzip.NewReader(archive)
	if err != nil {
		return err
	}
	defer compressed.Close()
	t := tar.NewReader(compressed)
	links := make(map[string]string, len(nodeReleaseLinks))
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		header, err := t.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if header.Typeflag == tar.TypeSymlink {
			rel, ok := strings.CutPrefix(header.Name, prefix+"/")
			if !ok || nodeReleaseLinks[rel] == "" || nodeReleaseLinks[rel] != header.Linkname || links[rel] != "" {
				return fmt.Errorf("Node.js 发行包含未知入口链接：%s", header.Name)
			}
			links[rel] = header.Linkname
			continue
		}
		if header.Typeflag != tar.TypeReg && header.Typeflag != tar.TypeDir {
			return fmt.Errorf("Node.js 发行包包含不支持的条目：%s", header.Name)
		}
		if err := put(header.Name, header.FileInfo().Mode(), header.Size, t); err != nil {
			return err
		}
	}
	for name, target := range links {
		info, err := root.Lstat(path.Join(path.Dir(name), target))
		if err != nil || !info.Mode().IsRegular() {
			return fmt.Errorf("Node.js 发行包缺少链接目标：%s", name)
		}
		if err := root.Symlink(target, name); err != nil {
			return err
		}
	}
	return nil
}

func isWindowsNPMLauncher(name string) bool {
	switch name {
	case "npm", "npm.cmd", "npm.ps1", "npx", "npx.cmd", "npx.ps1":
		return true
	}
	return false
}
