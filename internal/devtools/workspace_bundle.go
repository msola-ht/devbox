package devtools

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"devbox/internal/configfile"
	"devbox/internal/projectdir"
)

const workspaceBundleStore = ".local/opt"
const bundleTreeCheckTimeout = 30 * time.Second

// openVerifiedChild refuses links and binds the opened directory to the named entry.
func openVerifiedChild(parent *os.Root, name string) (*os.Root, fs.FileInfo, error) {
	info, err := parent.Lstat(name)
	if err != nil {
		return nil, nil, err
	}
	if !info.IsDir() {
		return nil, nil, fmt.Errorf("%s 不是可管理的普通目录", filepath.Join(parent.Name(), name))
	}
	child, err := parent.OpenRoot(name)
	if err != nil {
		return nil, nil, err
	}
	opened, err := child.Stat(".")
	if err == nil && !os.SameFile(opened, info) {
		err = fmt.Errorf("目录 %s 已变化，请重新检测", child.Name())
	}
	if err != nil {
		_ = child.Close()
		return nil, nil, err
	}
	return child, opened, nil
}

func openBundleStore(ctx context.Context, workspace *os.Root, create bool) (*os.Root, fs.FileInfo, error) {
	if err := projectdir.CheckLocationContext(ctx, workspace); err != nil {
		return nil, nil, err
	}
	if create {
		if err := mkdirBundleStorePart(workspace, ".local"); err != nil {
			return nil, nil, err
		}
	}
	local, _, err := openVerifiedChild(workspace, ".local")
	if err != nil {
		return nil, nil, err
	}
	defer local.Close()
	if create {
		if err := projectdir.CheckLocationContext(ctx, local); err != nil {
			return nil, nil, err
		}
		if err := mkdirBundleStorePart(local, "opt"); err != nil {
			return nil, nil, err
		}
	}
	return openVerifiedChild(local, "opt")
}

func mkdirBundleStorePart(root *os.Root, name string) error {
	if err := root.Mkdir(name, 0755); err != nil && !errors.Is(err, fs.ErrExist) {
		return err
	}
	return nil
}

func openBundleStoreForAction(ctx context.Context, workspace *os.Root, expected fs.FileInfo, create bool) (*os.Root, error) {
	store, info, err := openBundleStore(ctx, workspace, create)
	if err != nil {
		return nil, err
	}
	if expected != nil && !os.SameFile(info, expected) {
		_ = store.Close()
		return nil, errors.New("工作区运行时目录已变化，请重新检测")
	}
	return store, nil
}

// Recovery text must not point through an unverified directory or link.
func bundleRecoveryPath(ctx context.Context, workspace *os.Root, name string, storeInfo, entryInfo fs.FileInfo) string {
	if storeInfo == nil || entryInfo == nil {
		return ""
	}
	store, err := openBundleStoreForAction(ctx, workspace, storeInfo, false)
	if err != nil {
		return ""
	}
	defer store.Close()
	bundle, info, err := openVerifiedChild(store, name)
	if err != nil {
		return ""
	}
	defer bundle.Close()
	if !os.SameFile(info, entryInfo) || projectdir.CheckLocationContext(ctx, bundle) != nil {
		return ""
	}
	return bundle.Name()
}

type workspaceBundleStage struct {
	store, root    *os.Root
	name           string
	info, prepared fs.FileInfo
	retain         bool
}

func makeWorkspaceBundleStage(store *os.Root, bundleName string) (*workspaceBundleStage, error) {
	name := ".devbox-" + bundleName + "-" + rand.Text()
	root, err := projectdir.CreatePrivateDirectory(store, name)
	if err != nil {
		return nil, fmt.Errorf("无法建立私有暂存目录：%w", err)
	}
	info, err := root.Stat(".")
	if err != nil {
		_ = root.Close()
		return nil, err
	}
	return &workspaceBundleStage{store: store, root: root, name: name, info: info}, nil
}

func (s *workspaceBundleStage) prepare(prepare func(*os.Root) error) error {
	if err := s.root.Mkdir("new", 0755); err != nil {
		return err
	}
	bundle, info, err := openVerifiedChild(s.root, "new")
	if err != nil {
		return err
	}
	s.prepared = info
	defer bundle.Close()
	return prepare(bundle)
}

func (s *workspaceBundleStage) finish(log io.Writer) {
	defer s.root.Close()
	if !s.retain {
		if err := s.clean(); err != nil {
			fmt.Fprintf(log, "暂存目录 %s 未清理：%v\n", s.root.Name(), err)
		}
	}
}

func (s *workspaceBundleStage) clean() error {
	if err := checkScopedBinaryDirectory(s.store, s.name, s.info); err != nil {
		return err
	}
	if s.prepared != nil {
		err := checkScopedBinaryDirectory(s.root, "new", s.prepared)
		if err == nil {
			err = s.root.RemoveAll("new")
		}
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	if err := s.root.Close(); err != nil {
		return err
	}
	if err := checkScopedBinaryDirectory(s.store, s.name, s.info); err != nil {
		return err
	}
	return s.store.Remove(s.name)
}

type workspaceBundleChange struct {
	name, recordName string
	original         fs.FileInfo
	verifyOld        func(context.Context, *os.Root, string, fs.FileInfo) error
	verifyPublished  func(context.Context, *os.Root, string, fs.FileInfo) error
	record           any
	incoming         *bundleDirectory
}

type bundleDirectory struct {
	parent *os.Root
	name   string
	info   fs.FileInfo
}

// commitWorkspaceBundle is the shared cancellable boundary for directory publishing.
// The tool owns record contents, verification, cache invalidation and final detection.
func (i *toolInstallation) commitWorkspaceBundle(ctx context.Context, job *toolInstallJob, workspace *os.Root, stage *workspaceBundleStage, change workspaceBundleChange, message string) (string, bool, error) {
	if err := errors.Join(projectdir.CheckLocationContext(ctx, workspace), projectdir.CheckLocationContext(ctx, stage.store), projectdir.CheckLocationContext(ctx, stage.root)); err != nil {
		return "", false, err
	}
	if !i.closeCancellation(ctx, job, message) {
		return "", false, context.Canceled
	}
	defer close(job.commitDone)
	retain, err := publishWorkspaceBundle(context.WithoutCancel(ctx), workspace, stage, change)
	stage.retain = retain
	if err != nil {
		fmt.Fprintln(&job.output, err)
		return "", true, err
	}
	if stage.retain {
		fmt.Fprintf(&job.output, "旧目录保留在 %s。\n", filepath.Join(stage.root.Name(), "old"))
		return "旧目录已保留，位置见任务输出。", true, nil
	}
	return "", true, nil
}

func publishWorkspaceBundle(ctx context.Context, workspace *os.Root, stage *workspaceBundleStage, c workspaceBundleChange) (bool, error) {
	store, staging := stage.store, stage.root
	incoming := c.incoming
	if incoming == nil && stage.prepared != nil {
		incoming = &bundleDirectory{staging, "new", stage.prepared}
	}
	if c.incoming != nil {
		if err := projectdir.CheckLocationContext(ctx, incoming.parent); err != nil {
			return false, err
		}
	}
	var old, published fs.FileInfo
	recoveryIncomplete := func(err error) (bool, error) {
		return true, errors.Join(err, fmt.Errorf("恢复未完成，保留目录：%s", staging.Name()))
	}
	rollback := func(cause error) (bool, error) {
		var restoreErr error
		if published != nil {
			var retained bool
			_, retained, restoreErr = moveBundleIntoStage(store, c.name, incoming.parent, incoming.name, published)
			if retained {
				return recoveryIncomplete(errors.Join(cause, restoreErr))
			}
		}
		if old != nil {
			_, err := moveBundleDirectory(staging, "old", store, c.name, old)
			restoreErr = errors.Join(restoreErr, err)
		}
		if restoreErr != nil {
			return recoveryIncomplete(errors.Join(cause, restoreErr))
		}
		if published != nil && c.incoming == nil {
			return true, errors.Join(cause, fmt.Errorf("已恢复原状态；曾发布的目录保留在 %s", filepath.Join(staging.Name(), "new")))
		}
		if old != nil {
			return false, errors.Join(cause, errors.New("原目录已恢复"))
		}
		return false, cause
	}
	if c.original != nil {
		moved, retained, err := moveBundleIntoStage(store, c.name, staging, "old", c.original)
		if err != nil {
			if retained {
				return recoveryIncomplete(err)
			}
			return false, err
		}
		old = moved
		if err := c.verifyOld(ctx, staging, "old", old); err != nil {
			return rollback(err)
		}
	}
	if incoming != nil {
		moved, retained, err := moveBundleIntoStage(incoming.parent, incoming.name, store, c.name, incoming.info)
		if err != nil {
			if retained {
				return recoveryIncomplete(err)
			}
			return rollback(err)
		}
		published = moved
	}
	if err := errors.Join(projectdir.CheckLocationContext(ctx, workspace), projectdir.CheckLocationContext(ctx, store), projectdir.CheckLocationContext(ctx, staging)); err != nil {
		return rollback(err)
	}
	if published != nil {
		if err := checkScopedBinaryDirectory(store, c.name, published); err != nil {
			return rollback(err)
		}
		if c.verifyPublished != nil {
			if err := c.verifyPublished(ctx, store, c.name, published); err != nil {
				return rollback(err)
			}
		}
		if err := configfile.Write(c.recordName, c.record); err != nil {
			return rollback(err)
		}
	} else {
		if _, err := store.Lstat(c.name); !errors.Is(err, fs.ErrNotExist) {
			if err == nil {
				err = fmt.Errorf("卸载期间出现新的目录：%s", c.name)
			}
			return rollback(err)
		}
		name, err := configfile.Path(c.recordName)
		if err != nil {
			return rollback(err)
		}
		if err := os.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return rollback(err)
		}
	}
	// An external process can still hold a handle or cwd inside a published tree.
	return old != nil, nil
}

// A successful rename into private staging owns the destination name. If
// verification failed after the move, restore the actual entry before any
// other directory can be put at the published name.
func moveBundleIntoStage(from *os.Root, name string, staging *os.Root, dest string, expected fs.FileInfo) (fs.FileInfo, bool, error) {
	moved, err := moveBundleDirectory(from, name, staging, dest, expected)
	if moved == nil || err == nil {
		return moved, false, err
	}
	if restoreErr := projectdir.RenameDirectoryNoReplace(staging, dest, from, name); restoreErr != nil {
		return nil, true, errors.Join(err, restoreErr)
	}
	return nil, false, errors.Join(err, errors.New("已将实际移走的目录放回原位"))
}

func moveBundleDirectory(from *os.Root, name string, to *os.Root, dest string, expected fs.FileInfo) (fs.FileInfo, error) {
	child, info, err := openVerifiedChild(from, name)
	if err != nil {
		return nil, err
	}
	defer child.Close()
	if !os.SameFile(info, expected) {
		return nil, fmt.Errorf("目录 %s 已变化，未进行替换", child.Name())
	}
	if err := projectdir.RenameDirectoryNoReplace(from, name, to, dest); err != nil {
		return nil, err
	}
	moved, err := child.Stat(".")
	if err != nil {
		return info, err
	}
	return moved, checkScopedBinaryDirectory(to, dest, moved)
}

func withPrivateArchive(root *os.Root, use func(*os.File) error) (err error) {
	const name = "archive"
	f, err := root.OpenFile(name, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, f.Close(), root.Remove(name)) }()
	return use(f)
}

type archiveDownloadProgress struct {
	total, received int64
	last            time.Time
	report          func(int)
}

func (p *archiveDownloadProgress) Write(data []byte) (int, error) {
	p.received += int64(len(data))
	if p.total > p.received && time.Since(p.last) >= 200*time.Millisecond {
		p.report(int(p.received * 100 / p.total))
		p.last = time.Now()
	}
	return len(data), nil
}

// downloadVerifiedArchive hashes exactly the bytes written to the held file
// and rewinds that same handle for extraction.
func downloadVerifiedArchive(ctx context.Context, client *http.Client, archive *os.File, address string, digest hash.Hash, expected []byte, maxBytes int64, progress func(int64) io.Writer) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return err
	}
	response, err := client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("发行服务返回 HTTP %d", response.StatusCode)
	}
	if response.ContentLength > maxBytes {
		return errors.New("发行包超出下载上限")
	}
	var output io.Writer = io.MultiWriter(archive, digest)
	if progress != nil {
		output = io.MultiWriter(archive, digest, progress(response.ContentLength))
	}
	written, err := copyBinaryFile(ctx, output, io.LimitReader(response.Body, maxBytes+1))
	if err != nil {
		return err
	}
	if written > maxBytes {
		return errors.New("发行包超出下载上限")
	}
	if !bytes.Equal(digest.Sum(nil), expected) {
		return errors.New("发行包与官方摘要不一致")
	}
	_, err = archive.Seek(0, io.SeekStart)
	return err
}

func verifyWorkspaceBundleTree(ctx context.Context, parent *os.Root, name string, expected fs.FileInfo, digest string, links map[string]string) error {
	ctx, cancel := context.WithTimeout(ctx, bundleTreeCheckTimeout)
	defer cancel()
	bundle, info, err := openVerifiedChild(parent, name)
	if err != nil {
		return err
	}
	defer bundle.Close()
	if !os.SameFile(info, expected) {
		return fmt.Errorf("目录 %s 已变化，请重新检测", bundle.Name())
	}
	current, err := bundleTreeDigest(ctx, bundle, links)
	if err != nil {
		return fmt.Errorf("无法核对目录 %s：%w", bundle.Name(), err)
	}
	if current != digest {
		return fmt.Errorf("目录 %s 含有新增或修改的文件", bundle.Name())
	}
	return projectdir.CheckLocationContext(ctx, bundle)
}

func bundleTreeDigest(ctx context.Context, bundle *os.Root, links map[string]string) (string, error) {
	h := sha256.New()
	err := fs.WalkDir(bundle.FS(), ".", func(rel string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := e.Info()
		if err != nil {
			return err
		}
		return hashBundleEntry(ctx, bundle, h, rel, info, links)
	})
	return fmt.Sprintf("%x", h.Sum(nil)), err
}

func hashBundleEntry(ctx context.Context, bundle *os.Root, h hash.Hash, rel string, info fs.FileInfo, links map[string]string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	var value string
	var err error
	switch {
	case info.IsDir():
	case info.Mode().IsRegular():
		value, _, err = scopedBinaryDigest(ctx, bundle, filepath.FromSlash(rel), info, false)
	case info.Mode()&fs.ModeSymlink != 0:
		value, err = bundle.Readlink(filepath.FromSlash(rel))
		if err == nil && (links[rel] == "" || links[rel] != value) {
			err = errors.New("存在未知的运行时链接")
		}
	default:
		err = errors.New("存在特殊文件")
	}
	if err != nil {
		return fmt.Errorf("检查 %s：%w", rel, err)
	}
	mode := info.Mode().Type()
	if runtime.GOOS != "windows" {
		mode |= info.Mode().Perm() & 0111
	}
	fmt.Fprintf(h, "%q %d %q\n", rel, mode, value)
	return nil
}
