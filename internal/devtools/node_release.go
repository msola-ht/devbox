package devtools

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/json"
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
	"slices"
	"strconv"
	"strings"
	"time"
)

const nodeReleaseBase = "https://nodejs.org/dist/"
const defaultNodeMajor = 24

// End dates follow the Node.js Release Working Group schedule.
var nodeLTSLines = []struct {
	major int
	end   time.Time
}{
	{22, time.Date(2027, time.April, 30, 0, 0, 0, 0, time.UTC)},
	{24, time.Date(2028, time.April, 30, 0, 0, 0, 0, time.UTC)},
	{26, time.Date(2029, time.April, 30, 0, 0, 0, 0, time.UTC)},
}

func nodeInstallMajors(now time.Time) []int {
	majors := make([]int, 0, len(nodeLTSLines))
	for _, line := range nodeLTSLines {
		if now.Before(line.end) {
			majors = append(majors, line.major)
		}
	}
	return majors
}

func defaultNodeInstallMajor(majors []int) int {
	if slices.Contains(majors, defaultNodeMajor) {
		return defaultNodeMajor
	}
	if len(majors) != 0 {
		return majors[len(majors)-1]
	}
	return 0
}

func knownNodeMajor(major int) bool {
	for _, line := range nodeLTSLines {
		if line.major == major {
			return true
		}
	}
	return false
}

var stableNodeVersion = regexp.MustCompile(`^v[1-9][0-9]*\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)

func parseNodeVersion(version string) [3]int {
	var parts [3]int
	if !stableNodeVersion.MatchString(version) {
		return parts
	}
	for i, part := range strings.Split(version[1:], ".") {
		value, err := strconv.Atoi(part)
		if err != nil {
			return [3]int{}
		}
		parts[i] = value
	}
	return parts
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

func (i *toolInstallation) downloadNodeArchive(ctx context.Context, client *http.Client, archive *os.File, release nodeRelease, job *toolInstallJob) error {
	const message = "正在下载 Node.js…"
	i.updateMessage(job, message)
	if err := downloadVerifiedArchive(ctx, client, archive, nodeReleaseBase+release.version+"/"+release.name,
		sha256.New(), release.sum, maxNodeArchiveBytes, func(total int64) io.Writer {
			return &archiveDownloadProgress{total: total, report: func(percent int) {
				i.updateProgress(job, message, &percent)
			}}
		}); err != nil {
		return fmt.Errorf("无法下载或校验 Node.js 发行包：%w", err)
	}
	percent := 100
	i.updateProgress(job, "正在准备 Node.js 和 npm…", &percent)
	return nil
}

func resolveNodeLTS(ctx context.Context, client *http.Client, major int) (string, error) {
	const maxIndexBytes = 4 << 20
	body, err := fetchReleaseText(ctx, client, nodeReleaseBase+"index.json", maxIndexBytes)
	if err != nil {
		return "", fmt.Errorf("无法获取 Node.js 发行索引：%w", err)
	}
	var releases []struct {
		Version string `json:"version"`
		LTS     any    `json:"lts"` // An LTS codename or false for a Current release.
	}
	if err := json.Unmarshal([]byte(body), &releases); err != nil {
		return "", fmt.Errorf("无法解析 Node.js 发行索引：%w", err)
	}
	var newest [3]int
	var version string
	for _, release := range releases {
		if codename, ok := release.LTS.(string); !ok || codename == "" {
			continue
		}
		parsed := parseNodeVersion(release.Version)
		if parsed[0] == major && slices.Compare(parsed[:], newest[:]) > 0 {
			newest, version = parsed, release.Version
		}
	}
	if version == "" {
		return "", fmt.Errorf("官方发行索引没有 Node.js %d LTS 版本", major)
	}
	return version, nil
}

func fetchNodeRelease(ctx context.Context, client *http.Client, version string) (nodeRelease, error) {
	const maxNodeChecksumsBytes = 16 << 10
	list, err := fetchReleaseText(ctx, client, nodeReleaseBase+version+"/SHASUMS256.txt", maxNodeChecksumsBytes)
	if err != nil {
		return nodeRelease{}, fmt.Errorf("无法获取 Node.js %s 校验清单：%w", version, err)
	}
	name := "node-" + version + nodeAssetSuffix()
	for line := range strings.SplitSeq(list, "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 || strings.TrimPrefix(fields[1], "*") != name {
			continue
		}
		sum, err := decodeReleaseSHA256(fields[0])
		return nodeRelease{version: version, name: name, sum: sum}, err
	}
	return nodeRelease{}, fmt.Errorf("Node.js %s 官方校验清单没有当前平台的发行包", version)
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
