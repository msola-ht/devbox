package devtools

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"

	"devbox/internal/configfile"
	"devbox/internal/projectdir"
)

func runScopedUV(ctx context.Context, ic installContext) (ToolInstallStatus, string) {
	s, job := ic.service, ic.job
	install := &s.installation
	root, err := projectdir.Open(ic.project)
	if err != nil {
		return installFailed, err.Error()
	}
	defer root.Close()
	opened, err := root.Stat(".")
	if err != nil || !os.SameFile(ic.projectInfo, opened) {
		return installFailed, "指定目录已变化，请重新选择目录。"
	}

	bin := filepath.Join(ic.project, scopedUVBin)
	lockKey := "user_bin:" + bin
	if !install.claimInstaller(lockKey) {
		return installFailed, "当前目录已有安装任务进行中，请稍后重试。"
	}
	defer install.releaseInstaller(lockKey)

	original, err := readScopedUV(ctx, root)
	if err != nil {
		return installFailed, err.Error()
	}
	switch ic.action {
	case installAction:
		if original.version != "" {
			return installSucceeded, fmt.Sprintf("当前目录已安装 uv %s。", original.version)
		}
		if original.hasFiles() {
			return installFailed, "当前目录已有来源待确认的 uv 或 uvx，请在管理中明确选择替换。"
		}
	case replaceAction:
		if !original.hasFiles() || original.version != "" {
			return installFailed, "当前目录中的 uv 状态已变化，请刷新后重新选择操作。"
		}
	case updateAction, uninstallAction:
		if original.version == "" {
			return installFailed, "当前目录没有通过校验的 uv 安装，请刷新后重新选择操作。"
		}
	}

	if ic.action == uninstallAction {
		return applyScopedUV(ctx, ic, root, original, "", nil)
	}

	temp, err := os.MkdirTemp("", "devbox-uv-")
	if err != nil {
		return installFailed, fmt.Sprintf("无法准备 uv 下载目录（%v）。", err)
	}
	defer os.RemoveAll(temp)
	client, err := install.proxy.DownloadClient(ctx)
	if err != nil {
		return installFailed, fmt.Sprintf("无法准备 uv 下载（%v）。", err)
	}
	defer client.CloseIdleConnections()
	release, err := install.downloadUVRelease(ctx, client, temp, original.version, job)
	if err != nil {
		return installFailed, err.Error()
	}
	if release.archive == "" {
		current, err := readScopedUV(ctx, root)
		if err != nil {
			return installFailed, err.Error()
		}
		if !original.matches(current) || !sameScopedUVDir(original.bin, current.bin) {
			return installFailed, "检查更新期间 uv 安装位置已变化，请刷新后重试。"
		}
		if err := projectdir.CheckLocation(root); err != nil {
			return installFailed, err.Error()
		}
		return installSucceeded, "当前目录中的 uv 已是最新版本。"
	}

	extracted := filepath.Join(temp, "bin")
	install.updateMessage(job, "正在解包并检查 uv…")
	if err := extractUVRelease(ctx, release.archive, extracted); err != nil {
		return installFailed, err.Error()
	}
	record := scopedUVRecord{Version: release.version, OS: runtime.GOOS, Arch: runtime.GOARCH}
	return applyScopedUV(ctx, ic, root, original, extracted, &record)
}

func applyScopedUV(ctx context.Context, ic installContext, root *os.Root, original scopedUVState, extracted string, record *scopedUVRecord) (ToolInstallStatus, string) {
	current, err := scopedUVFiles(root)
	if err != nil {
		return installFailed, err.Error()
	}
	if !original.sameFiles(current) || !sameScopedUVDir(original.bin, current.bin) {
		return installFailed, "uv 安装位置已变化，请刷新后重试。"
	}
	if err := projectdir.CheckLocation(root); err != nil {
		return installFailed, err.Error()
	}
	if current.bin == nil {
		if err := root.MkdirAll(scopedUVBin, 0755); err != nil {
			return installFailed, fmt.Sprintf("无法准备指定目录的工具位置（%v）。", err)
		}
	}

	bin, err := root.OpenRoot(filepath.FromSlash(scopedUVBin))
	if err != nil {
		return installFailed, err.Error()
	}
	defer bin.Close()
	binInfo, err := bin.Stat(".")
	if err != nil {
		return installFailed, err.Error()
	}
	if current.bin != nil && !sameScopedUVDir(binInfo, current.bin) {
		return installFailed, "uv 工具目录已变化，请刷新后重试。"
	}
	if err := projectdir.CheckLocation(bin); err != nil {
		return installFailed, err.Error()
	}
	stageName := ".devbox-uv-" + rand.Text()
	if err := bin.Mkdir(stageName, 0700); err != nil {
		return installFailed, fmt.Sprintf("无法准备 uv 暂存目录（%v）。", err)
	}
	stage, err := bin.OpenRoot(stageName)
	if err != nil {
		return installFailed, err.Error()
	}
	stageInfo, err := stage.Stat(".")
	if err != nil {
		_ = stage.Close()
		return installFailed, err.Error()
	}
	tx := scopedUVTransaction{root: root, bin: bin, stage: stage, stageName: stageName, stageInfo: stageInfo}
	keepStage := false
	defer func() {
		_ = stage.Close()
		if !keepStage && tx.checkStage() == nil {
			_ = bin.RemoveAll(stageName)
		}
	}()
	var staged [2]fs.FileInfo
	if record != nil {
		for index, name := range scopedUVNames() {
			digest, info, err := stageScopedUV(ctx, stage, name, filepath.Join(extracted, name))
			if err != nil {
				return installFailed, fmt.Sprintf("无法暂存 %s（%v）。", name, err)
			}
			record.Digests[index] = digest
			staged[index] = info
		}
	}
	current, err = readScopedUV(ctx, root)
	if err != nil {
		return installFailed, err.Error()
	}
	if !original.matches(current) || !sameScopedUVDir(binInfo, current.bin) {
		return installFailed, "暂存期间 uv 安装位置已变化，请刷新后重试。"
	}
	if err := tx.checkLocation(); err != nil {
		return installFailed, err.Error()
	}
	install := &ic.service.installation
	message := "正在写入并复检 uv…"
	if record == nil {
		message = "正在移除指定目录中的 uv…"
	}
	if !install.closeCancellation(ctx, ic.job, message) {
		return installCanceled, "操作已取消。"
	}

	keepStage, err = tx.commit(original, staged, record)
	verified, verifyErr := ic.service.DetectScopedTool(install.ctx, toolUV, ic.project, true)
	if err != nil {
		return installFailed, fmt.Sprintf("无法完成指定目录中的 uv 操作（%v）。", err)
	}
	if record == nil {
		return installSucceeded, "已从指定目录移除 uv。"
	}
	if verifyErr == nil && len(verified) > 0 && verified[0].Status == statusExecutionBlocked {
		return installNotDetected, verified[0].Message
	}
	if verifyErr != nil || len(verified) == 0 || verified[0].Status != statusAvailable {
		return installNotDetected, "uv 已写入指定目录，暂未通过安装校验。"
	}
	return installSucceeded, fmt.Sprintf("指定目录中的 uv %s 已就绪。", verified[0].Version)
}

func stageScopedUV(ctx context.Context, stage *os.Root, name, source string) (string, fs.FileInfo, error) {
	if err := ctx.Err(); err != nil {
		return "", nil, err
	}
	input, err := os.Open(source)
	if err != nil {
		return "", nil, err
	}
	defer input.Close()
	output, err := stage.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0755)
	if err != nil {
		return "", nil, err
	}
	digest := sha256.New()
	_, copyErr := io.Copy(io.MultiWriter(output, digest), input)
	info, statErr := output.Stat()
	if err := errors.Join(copyErr, statErr, output.Close()); err != nil {
		return "", nil, err
	}
	closed, err := stage.Lstat(name)
	if err != nil {
		return "", nil, err
	}
	if !closed.Mode().IsRegular() || !os.SameFile(info, closed) || info.Size() != closed.Size() {
		return "", nil, fmt.Errorf("暂存期间 %s 已变化", name)
	}
	return fmt.Sprintf("%x", digest.Sum(nil)), closed, nil
}

type scopedUVTransaction struct {
	root      *os.Root
	bin       *os.Root
	stage     *os.Root
	stageName string
	stageInfo fs.FileInfo
}

func (tx scopedUVTransaction) checkStage() error {
	info, err := tx.bin.Lstat(tx.stageName)
	if err != nil {
		return err
	}
	if !sameScopedUVDir(info, tx.stageInfo) {
		return errors.New("uv 暂存目录已变化")
	}
	return nil
}

func (tx scopedUVTransaction) checkLocation() error {
	if err := projectdir.CheckLocation(tx.root); err != nil {
		return err
	}
	if err := projectdir.CheckLocation(tx.bin); err != nil {
		return err
	}
	return tx.checkStage()
}

func checkScopedUVFile(dir *os.Root, name string, expected fs.FileInfo) error {
	current, err := dir.Lstat(name)
	if err != nil {
		return err
	}
	if !sameScopedUVFile(current, expected) {
		return fmt.Errorf("uv 操作期间 %s 已变化", name)
	}
	return nil
}

// Keep the source handle open to obtain its current identity after the move.
// Some filesystems assign a different file ID when the directory entry moves.
func moveScopedUVFile(from *os.Root, name string, to *os.Root, dest string, expected fs.FileInfo) (fs.FileInfo, error) {
	if err := checkScopedUVFile(from, name, expected); err != nil {
		return nil, err
	}
	file, err := from.Open(name)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !sameScopedUVFile(opened, expected) {
		return nil, fmt.Errorf("uv 操作期间 %s 已变化", name)
	}
	if err := projectdir.RenameNoReplace(from, name, to, dest); err != nil {
		return nil, err
	}
	moved, err := file.Stat()
	if err != nil {
		return expected, err
	}
	return moved, checkScopedUVFile(to, dest, moved)
}

// Commit keeps old entries in staging until the files and app record are ready.
// A nil record removes the verified entries using the same recovery path.
func (tx scopedUVTransaction) commit(original scopedUVState, staged [2]fs.FileInfo, record *scopedUVRecord) (bool, error) {
	names := scopedUVNames()
	var backedUp, published [2]fs.FileInfo
	rollback := func(cause error) (bool, error) {
		var restoreErr error
		for index := len(names) - 1; index >= 0; index-- {
			name := names[index]
			if published[index] != nil {
				_, err := moveScopedUVFile(tx.bin, name, tx.stage, name+".new", published[index])
				restoreErr = errors.Join(restoreErr, err)
			}
			if backedUp[index] != nil {
				_, err := moveScopedUVFile(tx.stage, name+".old", tx.bin, name, backedUp[index])
				restoreErr = errors.Join(restoreErr, err)
			}
		}
		if restoreErr != nil {
			return true, errors.Join(cause, fmt.Errorf("恢复旧文件失败，请检查原工具目录中的 %s：%w", tx.stageName, restoreErr))
		}
		return false, cause
	}

	for index, name := range names {
		if err := tx.checkLocation(); err != nil {
			return rollback(err)
		}
		if original.files[index] != nil {
			var err error
			backedUp[index], err = moveScopedUVFile(tx.bin, name, tx.stage, name+".old", original.files[index])
			if err != nil {
				return rollback(err)
			}
		}
		if record == nil {
			continue
		}
		var err error
		published[index], err = moveScopedUVFile(tx.stage, name, tx.bin, name, staged[index])
		if err != nil {
			return rollback(fmt.Errorf("无法无覆盖地发布 %s（%w）", name, err))
		}
	}
	if err := tx.checkLocation(); err != nil {
		return rollback(err)
	}
	if record != nil {
		if err := configfile.Write(scopedUVRecordName(tx.root), *record); err != nil {
			return rollback(err)
		}
	}
	return false, nil
}
