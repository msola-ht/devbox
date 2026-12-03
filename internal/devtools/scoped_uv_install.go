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
	job := ic.job
	install := &ic.service.installation
	bin := filepath.Join(ic.project, scopedUVBin)
	lockKey := "user_bin:" + bin
	if !install.claimInstaller(lockKey) {
		return installFailed, "当前目录已有安装任务进行中，请稍后重试。"
	}
	defer install.releaseInstaller(lockKey)

	root, err := projectdir.OpenContext(ctx, ic.project)
	if err != nil {
		return installFailed, fmt.Sprintf("无法打开工作区目录，请检查路径或重新选择目录（%v）。", err)
	}
	defer root.Close()
	opened, err := root.Stat(".")
	if err != nil {
		return installFailed, err.Error()
	}
	if !os.SameFile(ic.projectInfo, opened) {
		return installFailed, "工作区目录已变化，请检查路径后重新选择操作。"
	}
	fmt.Fprintf(&job.output, "正在检查工作区目录 %s 中的 uv 和 uvx。\n", root.Name())
	original, err := readScopedUV(ctx, root)
	if err != nil {
		return installFailed, err.Error()
	}
	switch ic.action {
	case installAction:
		if original.version != "" {
			if err := projectdir.CheckLocationContext(ctx, root); err != nil {
				return installFailed, err.Error()
			}
			if original.executionBlocked {
				return installNotDetected, scopedUVExecutionBlockedMessage
			}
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

	if err := ctx.Err(); err != nil {
		return installCanceled, err.Error()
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
	release, err := install.downloadUVRelease(ctx, client, temp, original.version, original.asset, job)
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
		if err := projectdir.CheckLocationContext(ctx, root); err != nil {
			return installFailed, err.Error()
		}
		if current.executionBlocked {
			return installNotDetected, scopedUVExecutionBlockedMessage
		}
		return installSucceeded, "当前目录中的 uv 已是最新版本。"
	}

	extracted := filepath.Join(temp, "bin")
	install.updateMessage(job, "正在解包并检查 uv…")
	if err := extractUVRelease(ctx, release.archive, extracted); err != nil {
		return installFailed, err.Error()
	}
	record := scopedUVRecord{Version: release.version, OS: runtime.GOOS, Arch: runtime.GOARCH, Asset: release.asset}
	return applyScopedUV(ctx, ic, root, original, extracted, &record)
}

func applyScopedUV(ctx context.Context, ic installContext, root *os.Root, original scopedUVState, extracted string, record *scopedUVRecord) (ToolInstallStatus, string) {
	if err := writeScopedUV(ctx, ic, root, original, extracted, record); err != nil {
		if errors.Is(err, context.Canceled) {
			return installCanceled, "操作已取消。"
		}
		return installFailed, err.Error()
	}
	verified, verifyErr := detectScopedUVAtRoot(ctx, root)
	if verifyErr != nil {
		return installNotDetected, fmt.Sprintf("uv 文件操作已完成，复检失败（%v）。", verifyErr)
	}
	if record == nil {
		if verified.Status == statusNotFound {
			return installSucceeded, "已从工作区移除 uv。"
		}
		return installNotDetected, fmt.Sprintf("已移除原有 uv 和 uvx，复检结果：%s", scopedUVVerificationMessage(verified))
	}
	if verified.Status == statusAvailable && verified.Version == record.Version {
		return installSucceeded, fmt.Sprintf("工作区中的 uv %s 已就绪。", verified.Version)
	}
	return installNotDetected, fmt.Sprintf("已写入 uv %s，复检结果：%s", record.Version, scopedUVVerificationMessage(verified))
}

func writeScopedUV(ctx context.Context, ic installContext, root *os.Root, original scopedUVState, extracted string, record *scopedUVRecord) error {
	current, err := scopedUVFiles(ctx, root)
	if err != nil {
		return err
	}
	if !original.sameFiles(current) || !sameScopedUVDir(original.bin, current.bin) {
		return errors.New("uv 安装位置已变化，请刷新后重试。")
	}
	if err := projectdir.CheckLocationContext(ctx, root); err != nil {
		return err
	}
	if current.bin == nil {
		if err := root.MkdirAll(scopedUVBin, 0755); err != nil {
			return fmt.Errorf("无法准备工作区中的工具位置（%w）。", err)
		}
	}

	bin, err := root.OpenRoot(filepath.FromSlash(scopedUVBin))
	if err != nil {
		return err
	}
	defer bin.Close()
	binInfo, err := bin.Stat(".")
	if err != nil {
		return err
	}
	if current.bin != nil && !sameScopedUVDir(binInfo, current.bin) {
		return errors.New("uv 工具目录已变化，请刷新后重试。")
	}
	if err := projectdir.CheckLocationContext(ctx, bin); err != nil {
		return err
	}
	stageName := ".devbox-uv-" + rand.Text()
	if err := bin.Mkdir(stageName, 0700); err != nil {
		return fmt.Errorf("无法准备 uv 暂存目录（%w）。", err)
	}
	stage, err := bin.OpenRoot(stageName)
	if err != nil {
		return fmt.Errorf("无法打开 uv 暂存目录 %s（%w）。", filepath.Join(bin.Name(), stageName), err)
	}
	stageInfo, err := stage.Stat(".")
	if err != nil {
		_ = stage.Close()
		return fmt.Errorf("无法检查 uv 暂存目录 %s（%w）。", stage.Name(), err)
	}
	tx := scopedUVTransaction{
		root: root, bin: bin, stage: stage, stageName: stageName, stageInfo: stageInfo,
		stageFiles: make(map[string]fs.FileInfo),
	}
	defer func() {
		defer stage.Close()
		if !tx.keepStage {
			if err := tx.cleanStage(); err != nil {
				fmt.Fprintf(&ic.job.output, "无法清理 uv 暂存目录 %s（%v）。\n", stage.Name(), err)
			}
		}
	}()
	var staged [2]fs.FileInfo
	if record != nil {
		fmt.Fprintln(&ic.job.output, "正在暂存已核验发行包中的 uv 和 uvx。")
		for index, name := range scopedUVNames() {
			digest, info, err := stageScopedUV(ctx, stage, name, filepath.Join(extracted, name))
			if info != nil {
				tx.stageFiles[name] = info
			}
			if err != nil {
				return fmt.Errorf("无法暂存 %s（%w）。", name, err)
			}
			record.Digests[index] = digest
			staged[index] = info
		}
	}
	current, err = readScopedUV(ctx, root)
	if err != nil {
		return err
	}
	if !original.matches(current) || !sameScopedUVDir(binInfo, current.bin) {
		return errors.New("暂存期间 uv 安装位置已变化，请刷新后重试。")
	}
	if err := tx.checkLocation(ctx); err != nil {
		return err
	}
	install := &ic.service.installation
	message := "正在写入并复检 uv…"
	if record == nil {
		message = "正在移除工作区中的 uv…"
	}
	if !install.closeCancellation(ctx, ic.job, message) {
		return context.Canceled
	}

	fmt.Fprintln(&ic.job.output, message)
	err = tx.commit(context.WithoutCancel(ctx), original, staged, record)
	close(ic.job.commitDone)
	ic.service.invalidateGlobalUV()
	if err != nil {
		fmt.Fprintln(&ic.job.output, err)
		return fmt.Errorf("无法完成工作区中的 uv 操作（%w）。", err)
	}
	return nil
}

func scopedUVVerificationMessage(result ToolDetection) string {
	if result.Status == statusAvailable {
		return fmt.Sprintf("当前目录检测到 uv %s。", result.Version)
	}
	return result.Message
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
	if err := ctx.Err(); err != nil {
		return "", nil, err
	}
	output, err := stage.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0755)
	if err != nil {
		return "", nil, err
	}
	digest := sha256.New()
	_, copyErr := copyUVFile(ctx, io.MultiWriter(output, digest), input)
	info, statErr := output.Stat()
	if err := errors.Join(copyErr, statErr, output.Close()); err != nil {
		return "", info, err
	}
	closed, err := stage.Lstat(name)
	if err != nil {
		return "", info, err
	}
	if !closed.Mode().IsRegular() || !os.SameFile(info, closed) || info.Size() != closed.Size() {
		return "", info, fmt.Errorf("暂存期间 %s 已变化", name)
	}
	return fmt.Sprintf("%x", digest.Sum(nil)), closed, nil
}

type scopedUVTransaction struct {
	root       *os.Root
	bin        *os.Root
	stage      *os.Root
	stageName  string
	stageInfo  fs.FileInfo
	stageFiles map[string]fs.FileInfo
	keepStage  bool
}

func (tx scopedUVTransaction) cleanStage() error {
	for name, expected := range tx.stageFiles {
		current, err := tx.stage.Lstat(name)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if !current.Mode().IsRegular() || !os.SameFile(current, expected) {
			return fmt.Errorf("暂存文件 %s 已变化", name)
		}
		if err := tx.stage.Remove(name); err != nil {
			return err
		}
	}
	if err := tx.checkStage(); err != nil {
		return err
	}
	if err := tx.stage.Close(); err != nil {
		return err
	}
	return tx.bin.Remove(tx.stageName)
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

func (tx scopedUVTransaction) checkLocation(ctx context.Context) error {
	if err := projectdir.CheckLocationContext(ctx, tx.root); err != nil {
		return err
	}
	if err := projectdir.CheckLocationContext(ctx, tx.bin); err != nil {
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
	file, err := projectdir.OpenFileForCheck(from, name)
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

func (tx *scopedUVTransaction) takeIntoStage(name, dest string, expected fs.FileInfo) (fs.FileInfo, error) {
	moved, err := moveScopedUVFile(tx.bin, name, tx.stage, dest, expected)
	if moved == nil {
		return nil, err
	}
	if err == nil {
		tx.stageFiles[dest] = moved
		return moved, nil
	}

	// A successful rename into private staging owns the destination name.
	// If the post-rename check failed, put back the actual moved entry.
	if restoreErr := projectdir.RenameNoReplace(tx.stage, dest, tx.bin, name); restoreErr != nil {
		tx.keepStage = true
		return nil, errors.Join(err, fmt.Errorf("无法将移走的入口 %s 放回原位（%w）", filepath.Join(tx.stage.Name(), dest), restoreErr))
	}
	return nil, err
}

// Commit keeps old entries in staging until the files and app record are ready.
// A nil record removes the verified entries using the same recovery path.
func (tx *scopedUVTransaction) commit(ctx context.Context, original scopedUVState, staged [2]fs.FileInfo, record *scopedUVRecord) error {
	names := scopedUVNames()
	var backedUp, published [2]fs.FileInfo
	rollback := func(cause error) error {
		var restoreErr error
		for index := len(names) - 1; index >= 0; index-- {
			name := names[index]
			if published[index] != nil {
				_, err := tx.takeIntoStage(name, name+".new", published[index])
				restoreErr = errors.Join(restoreErr, err)
			}
			if backedUp[index] != nil {
				_, err := moveScopedUVFile(tx.stage, name+".old", tx.bin, name, backedUp[index])
				restoreErr = errors.Join(restoreErr, err)
			}
		}
		if restoreErr != nil || tx.keepStage {
			tx.keepStage = true
			return errors.Join(cause, restoreErr, fmt.Errorf("自动恢复未完成。请检查保留的暂存目录 %s（目录移动后请在原工具目录的新位置查找）", tx.stage.Name()))
		}
		return cause
	}

	for index, name := range names {
		if err := tx.checkLocation(ctx); err != nil {
			return rollback(err)
		}
		if original.files[index] != nil {
			var err error
			backedUp[index], err = tx.takeIntoStage(name, name+".old", original.files[index])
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
	if err := tx.checkLocation(ctx); err != nil {
		return rollback(err)
	}
	for index, name := range names {
		if record != nil {
			if err := checkScopedUVFile(tx.bin, name, published[index]); err != nil {
				return rollback(err)
			}
		} else if _, err := tx.bin.Lstat(name); !errors.Is(err, fs.ErrNotExist) {
			if err == nil {
				err = fmt.Errorf("卸载期间 %s 出现了新的入口", name)
			}
			return rollback(err)
		}
	}
	recordName := scopedUVRecordName(tx.root)
	if record != nil {
		if err := configfile.Write(recordName, *record); err != nil {
			return rollback(err)
		}
	} else {
		path, err := configfile.Path(recordName)
		if err != nil {
			return rollback(err)
		}
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return rollback(err)
		}
	}
	return nil
}
