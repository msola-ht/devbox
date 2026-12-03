package shellenv

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

var errProfileChanged = errors.New("Shell 配置在操作期间发生变化，请重新读取后重试。")

type profileSnapshot struct {
	content string
	info    fs.FileInfo
}

func sameProfileInfo(a, b fs.FileInfo) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.Mode().IsRegular() && b.Mode().IsRegular() && os.SameFile(a, b) &&
		a.Mode() == b.Mode() && a.Size() == b.Size() && a.ModTime().Equal(b.ModTime())
}

func (s profileSnapshot) matches(other profileSnapshot) bool {
	return sameProfileInfo(s.info, other.info) && s.content == other.content
}

func readProfile(ctx context.Context, path string) (profileSnapshot, error) {
	if err := ctx.Err(); err != nil {
		return profileSnapshot{}, err
	}
	// Nonblocking open prevents a FIFO from holding the service lock forever.
	file, err := os.OpenFile(path, os.O_RDONLY|profileOpenFlags, 0)
	if errors.Is(err, fs.ErrNotExist) {
		return profileSnapshot{}, nil
	}
	if err != nil {
		return profileSnapshot{}, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return profileSnapshot{}, err
	}
	if !info.Mode().IsRegular() {
		return profileSnapshot{}, errors.New("Shell 配置文件不是普通文件，请手动检查。")
	}
	data, err := io.ReadAll(file)
	if err != nil {
		return profileSnapshot{}, err
	}
	finished, err := file.Stat()
	if err != nil {
		return profileSnapshot{}, err
	}
	current, err := os.Stat(path)
	if err != nil {
		return profileSnapshot{}, err
	}
	if !sameProfileInfo(info, finished) || !sameProfileInfo(finished, current) {
		return profileSnapshot{}, errProfileChanged
	}
	if err := ctx.Err(); err != nil {
		return profileSnapshot{}, err
	}
	return profileSnapshot{content: string(data), info: finished}, nil
}

func bashLoginProfile(ctx context.Context, home string) (string, error) {
	for _, name := range []string{".bash_profile", ".bash_login", ".profile"} {
		snapshot, err := readProfile(ctx, filepath.Join(home, name))
		if errors.Is(err, fs.ErrPermission) {
			continue // Bash skips files it cannot read.
		}
		if err != nil {
			return "", fmt.Errorf("无法读取 Bash 登录配置 %s（%w）。", name, err)
		}
		if snapshot.info != nil {
			return name, nil
		}
	}
	return ".bash_profile", nil
}

// writeProfile publishes without discarding concurrent edits. For an existing
// target, an atomic exchange keeps the displaced file as a recovery copy. This
// also preserves writes from editors that still hold its original file handle.
func (s *Service) writeProfile(ctx context.Context, path string, expected profileSnapshot, content string) (string, error) {
	file, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".devbox-backup-*")
	if err != nil {
		return "", err
	}
	staged := file.Name()
	keep := false
	defer func() {
		if !keep {
			_ = os.Remove(staged)
		}
	}()
	perm := fs.FileMode(0644)
	if expected.info != nil {
		perm = expected.info.Mode().Perm()
	}
	if err := file.Chmod(perm); err != nil {
		_ = file.Close()
		return "", err
	}
	_, writeErr := file.WriteString(content)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return "", err
	}
	current, err := readProfile(ctx, path)
	if err != nil {
		return "", err
	}
	if !expected.matches(current) {
		return "", errProfileChanged
	}
	if err := s.commits.begin(ctx); err != nil {
		return "", err
	}
	defer s.commits.pending.Done()
	// From this point, complete publication or recovery even if IPC is canceled.
	if expected.info == nil {
		if err := os.Link(staged, path); err != nil {
			return "", fmt.Errorf("无法无覆盖地创建 Shell 配置，请重新读取后重试（%w）。", err)
		}
		return "", nil
	}
	if err := swapProfileFiles(staged, path); err != nil {
		return "", err
	}
	keep = true
	displaced, err := readProfile(context.WithoutCancel(ctx), staged)
	entry, entryErr := os.Lstat(staged)
	if err == nil && entryErr == nil && entry.Mode().IsRegular() && expected.matches(displaced) {
		return staged, nil
	}
	// Exchange back rather than overwriting: edits to either entry remain in one
	// of these two files. Keep the recovery copy even when restoration succeeds.
	if restoreErr := swapProfileFiles(staged, path); restoreErr != nil {
		return "", fmt.Errorf("Shell 配置发生变化，自动恢复未完成；原入口保留在 %s（%w）。", staged, restoreErr)
	}
	return "", fmt.Errorf("%w 已恢复被替换的入口；另一份内容保留在 %s。", errProfileChanged, staged)
}
