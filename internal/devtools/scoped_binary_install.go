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
	"slices"

	"devbox/internal/configfile"
	"devbox/internal/projectdir"
)

type preparedScopedRelease struct {
	directory string // empty if the verified installation is already current
	version   string
	asset     string
}

type prepareScopedRelease func(ctx context.Context, temp, currentVersion, currentAsset string) (preparedScopedRelease, error)

func (tool scopedBinaryTool) run(ctx context.Context, ic installContext, prepare prepareScopedRelease) (ToolInstallStatus, string) {
	job := ic.job
	install := &ic.service.installation
	name := tool.name
	bin := filepath.Join(ic.project, scopedBinaryBin)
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
	if !os.SameFile(ic.observed.directory, opened) {
		return installFailed, "工作区目录已变化，请检查路径后重新选择操作。"
	}
	fmt.Fprintf(&job.output, "正在检查工作区目录 %s 中的 %s。\n", root.Name(), name)
	original, err := tool.read(ctx, root)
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
				return installNotDetected, scopedBinaryExecutionBlockedMessage
			}
			return installSucceeded, fmt.Sprintf("当前目录已安装 %s %s。", name, original.version)
		}
		if original.firstFile() >= 0 {
			return installFailed, fmt.Sprintf("当前目录已有来源待确认的 %s 入口，请在管理中明确选择替换。", name)
		}
	case replaceAction:
		if original.firstFile() < 0 || original.version != "" ||
			!original.scopedEntrySnapshot.same(ic.observed.entries) {
			return installFailed, fmt.Sprintf("当前目录中的 %s 状态已变化，请刷新后重新选择操作。", name)
		}
		checkCtx, cancel := context.WithTimeout(ctx, scopedDetectionTimeout)
		digests, err := tool.replacementDigests(checkCtx, root, original.scopedEntrySnapshot)
		cancel()
		if err != nil {
			return installFailed, err.Error()
		}
		if !slices.Equal(digests, ic.observed.replaceDigests) {
			return installFailed, fmt.Sprintf("当前目录中的 %s 入口内容已变化，请刷新后重新选择替换。", name)
		}
	case updateAction, uninstallAction:
		if original.version == "" {
			return installFailed, fmt.Sprintf("当前目录没有通过校验的 %s 安装，请刷新后重新选择操作。", name)
		}
	}

	if ic.action == uninstallAction {
		return tool.apply(ctx, ic, root, original, "", nil)
	}

	if err := ctx.Err(); err != nil {
		return installCanceled, err.Error()
	}
	temp, err := os.MkdirTemp("", "devbox-"+string(tool.id)+"-")
	if err != nil {
		return installFailed, fmt.Sprintf("无法准备 %s 临时目录（%v）。", name, err)
	}
	defer os.RemoveAll(temp)
	release, err := prepare(ctx, temp, original.version, original.asset)
	if err != nil {
		return installFailed, err.Error()
	}
	if release.directory == "" {
		current, err := tool.read(ctx, root)
		if err != nil {
			return installFailed, err.Error()
		}
		if !original.matches(current) || !sameScopedBinaryDir(original.bin, current.bin) {
			return installFailed, fmt.Sprintf("检查更新期间 %s 安装位置已变化，请刷新后重试。", name)
		}
		if err := projectdir.CheckLocationContext(ctx, root); err != nil {
			return installFailed, err.Error()
		}
		if current.executionBlocked {
			return installNotDetected, scopedBinaryExecutionBlockedMessage
		}
		return installSucceeded, fmt.Sprintf("当前目录中的 %s 已是最新版本。", name)
	}

	record := scopedBinaryRecord{
		Version: release.version, OS: runtime.GOOS, Arch: runtime.GOARCH,
		Asset: release.asset, Digests: make([]string, len(tool.names)),
	}
	return tool.apply(ctx, ic, root, original, release.directory, &record)
}

func (tool scopedBinaryTool) apply(ctx context.Context, ic installContext, root *os.Root, original scopedBinaryState, extracted string, record *scopedBinaryRecord) (ToolInstallStatus, string) {
	name := tool.name
	if err := tool.write(ctx, ic, root, original, extracted, record); err != nil {
		if errors.Is(err, context.Canceled) {
			return installCanceled, "操作已取消。"
		}
		return installFailed, err.Error()
	}
	probeCtx, cancel := context.WithTimeout(ctx, scopedDetectionTimeout)
	defer cancel()
	verified := tool.inspect(probeCtx, root).result
	if err := probeCtx.Err(); err != nil {
		return installNotDetected, fmt.Sprintf("%s 文件操作已完成，复检失败（%v）。", name, err)
	}
	if record == nil {
		if verified.Status == statusNotFound {
			return installSucceeded, fmt.Sprintf("已从工作区移除 %s。", name)
		}
		return installNotDetected, fmt.Sprintf("已移除原有 %s，复检结果：%s", name, tool.verificationMessage(verified))
	}
	if verified.Status == statusAvailable && verified.Version == record.Version {
		return installSucceeded, fmt.Sprintf("工作区中的 %s %s 已就绪。", name, verified.Version)
	}
	return installNotDetected, fmt.Sprintf("已写入 %s %s，复检结果：%s", name, record.Version, tool.verificationMessage(verified))
}

func (tool scopedBinaryTool) write(ctx context.Context, ic installContext, root *os.Root, original scopedBinaryState, extracted string, record *scopedBinaryRecord) error {
	name := tool.name
	current, err := tool.files(ctx, root)
	if err != nil {
		return err
	}
	if !original.scopedEntrySnapshot.same(current.scopedEntrySnapshot) {
		return fmt.Errorf("%s 安装位置已变化，请刷新后重试", name)
	}
	if err := projectdir.CheckLocationContext(ctx, root); err != nil {
		return err
	}
	if current.bin == nil {
		if err := createScopedBinaryBin(ctx, root); err != nil {
			return fmt.Errorf("无法准备工作区中的工具位置（%w）。", err)
		}
	}

	bin, err := root.OpenRoot(filepath.FromSlash(scopedBinaryBin))
	if err != nil {
		return err
	}
	defer bin.Close()
	binInfo, err := bin.Stat(".")
	if err != nil {
		return err
	}
	if current.bin != nil && !sameScopedBinaryDir(binInfo, current.bin) {
		return errors.New("工作区工具目录已变化，请刷新后重试")
	}
	if err := projectdir.CheckLocationContext(ctx, bin); err != nil {
		return err
	}
	if err := checkScopedBinaryBin(root, binInfo); err != nil {
		return err
	}
	stageName := ".devbox-" + string(tool.id) + "-" + rand.Text()
	if err := bin.Mkdir(stageName, 0700); err != nil {
		return fmt.Errorf("无法准备 %s 暂存目录（%w）", name, err)
	}
	stage, err := bin.OpenRoot(stageName)
	if err != nil {
		return fmt.Errorf("无法打开 %s 暂存目录 %s（%w）", name, filepath.Join(bin.Name(), stageName), err)
	}
	stageInfo, err := stage.Stat(".")
	if err != nil {
		_ = stage.Close()
		return fmt.Errorf("无法检查 %s 暂存目录 %s（%w）", name, stage.Name(), err)
	}
	tx := scopedBinaryTransaction{
		tool: tool, root: root, bin: bin, binInfo: binInfo, stage: stage, stageName: stageName, stageInfo: stageInfo,
		stageFiles: make(map[string]fs.FileInfo),
	}
	defer func() {
		defer stage.Close()
		if !tx.keepStage {
			if err := tx.cleanStage(); err != nil {
				fmt.Fprintf(&ic.job.output, "无法清理 %s 暂存目录 %s（%v）。\n", name, stage.Name(), err)
			}
		}
	}()
	staged := make([]fs.FileInfo, len(tool.names))
	if record != nil {
		fmt.Fprintf(&ic.job.output, "正在暂存已核验发行包中的 %s。\n", name)
		for index, entry := range tool.names {
			digest, info, err := stageScopedBinary(ctx, stage, entry, filepath.Join(extracted, entry))
			if info != nil {
				tx.stageFiles[entry] = info
			}
			if err != nil {
				return fmt.Errorf("无法暂存 %s（%w）", entry, err)
			}
			record.Digests[index] = digest
			staged[index] = info
		}
	}
	current, err = tool.read(ctx, root)
	if err != nil {
		return err
	}
	if !original.matches(current) || !sameScopedBinaryDir(binInfo, current.bin) {
		return fmt.Errorf("暂存期间 %s 安装位置已变化，请刷新后重试", name)
	}
	if err := tx.checkLocation(ctx); err != nil {
		return err
	}
	install := &ic.service.installation
	message := fmt.Sprintf("正在写入并复检 %s…", name)
	if record == nil {
		message = fmt.Sprintf("正在移除工作区中的 %s…", name)
	}
	if !install.closeCancellation(ctx, ic.job, message) {
		return context.Canceled
	}

	fmt.Fprintln(&ic.job.output, message)
	var replaceDigests []string
	if ic.action == replaceAction {
		replaceDigests = ic.observed.replaceDigests
	}
	err = tx.commit(context.WithoutCancel(ctx), original, staged, record, replaceDigests)
	close(ic.job.commitDone)
	ic.service.invalidateGlobalBinaryTool(tool.id)
	if err != nil {
		fmt.Fprintln(&ic.job.output, err)
		return fmt.Errorf("无法完成工作区中的 %s 操作（%w）", name, err)
	}
	return nil
}

func createScopedBinaryBin(ctx context.Context, root *os.Root) error {
	if err := root.Mkdir(".local", 0755); err != nil && !errors.Is(err, fs.ErrExist) {
		return err
	}
	local, err := root.OpenRoot(".local")
	if err != nil {
		return err
	}
	defer local.Close()
	info, err := local.Stat(".")
	if err != nil {
		return err
	}
	if err := checkScopedBinaryDirectory(root, ".local", info); err != nil {
		return err
	}
	if err := projectdir.CheckLocationContext(ctx, local); err != nil {
		return err
	}
	if err := local.Mkdir("bin", 0755); err != nil && !errors.Is(err, fs.ErrExist) {
		return err
	}
	return nil
}

func checkScopedBinaryDirectory(root *os.Root, name string, expected fs.FileInfo) error {
	info, err := root.Lstat(name)
	if err != nil {
		return err
	}
	if !info.IsDir() || (expected != nil && !sameScopedBinaryDir(info, expected)) {
		return fmt.Errorf("工作区工具目录 %s 已变化，请刷新后重试", name)
	}
	return nil
}

func checkScopedBinaryBin(root *os.Root, expected fs.FileInfo) error {
	if err := checkScopedBinaryDirectory(root, ".local", nil); err != nil {
		return err
	}
	return checkScopedBinaryDirectory(root, scopedBinaryBin, expected)
}

func (tool scopedBinaryTool) verificationMessage(result ToolDetection) string {
	if result.Status == statusAvailable {
		return fmt.Sprintf("当前目录检测到 %s %s。", tool.name, result.Version)
	}
	return result.Message
}

func stageScopedBinary(ctx context.Context, stage *os.Root, name, source string) (string, fs.FileInfo, error) {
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
	_, copyErr := copyBinaryFile(ctx, io.MultiWriter(output, digest), input)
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

type scopedBinaryTransaction struct {
	tool       scopedBinaryTool
	root       *os.Root
	bin        *os.Root
	binInfo    fs.FileInfo
	stage      *os.Root
	stageName  string
	stageInfo  fs.FileInfo
	stageFiles map[string]fs.FileInfo
	keepStage  bool
}

func (tx scopedBinaryTransaction) cleanStage() error {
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

func (tx scopedBinaryTransaction) checkStage() error {
	info, err := tx.bin.Lstat(tx.stageName)
	if err != nil {
		return err
	}
	if !sameScopedBinaryDir(info, tx.stageInfo) {
		return errors.New("工具暂存目录已变化")
	}
	return nil
}

func (tx scopedBinaryTransaction) checkLocation(ctx context.Context) error {
	if err := projectdir.CheckLocationContext(ctx, tx.root); err != nil {
		return err
	}
	if err := projectdir.CheckLocationContext(ctx, tx.bin); err != nil {
		return err
	}
	if err := checkScopedBinaryBin(tx.root, tx.binInfo); err != nil {
		return err
	}
	return tx.checkStage()
}

func checkScopedBinaryFile(dir *os.Root, name string, expected fs.FileInfo) error {
	current, err := dir.Lstat(name)
	if err != nil {
		return err
	}
	if !sameScopedBinaryFile(current, expected) {
		return fmt.Errorf("工具操作期间 %s 已变化", name)
	}
	return nil
}

// Keep the source handle open to obtain its current identity after the move.
// Some filesystems assign a different file ID when the directory entry moves.
func moveScopedBinaryFile(from *os.Root, name string, to *os.Root, dest string, expected fs.FileInfo) (fs.FileInfo, error) {
	if err := checkScopedBinaryFile(from, name, expected); err != nil {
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
	if !sameScopedBinaryFile(opened, expected) {
		return nil, fmt.Errorf("工具操作期间 %s 已变化", name)
	}
	if err := projectdir.RenameNoReplace(from, name, to, dest); err != nil {
		return nil, err
	}
	moved, err := file.Stat()
	if err != nil {
		return expected, err
	}
	return moved, checkScopedBinaryFile(to, dest, moved)
}

func (tx *scopedBinaryTransaction) takeIntoStage(name, dest string, expected fs.FileInfo) (fs.FileInfo, error) {
	moved, err := moveScopedBinaryFile(tx.bin, name, tx.stage, dest, expected)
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
func (tx *scopedBinaryTransaction) commit(ctx context.Context, original scopedBinaryState, staged []fs.FileInfo, record *scopedBinaryRecord, replaceDigests []string) error {
	names := tx.tool.names
	backedUp := make([]fs.FileInfo, len(names))
	published := make([]fs.FileInfo, len(names))
	rollback := func(cause error) error {
		var restoreErr error
		for index := len(names) - 1; index >= 0; index-- {
			name := names[index]
			if published[index] != nil {
				_, err := tx.takeIntoStage(name, name+".new", published[index])
				restoreErr = errors.Join(restoreErr, err)
			}
			if backedUp[index] != nil {
				_, err := moveScopedBinaryFile(tx.stage, name+".old", tx.bin, name, backedUp[index])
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
		published[index], err = moveScopedBinaryFile(tx.stage, name, tx.bin, name, staged[index])
		if err != nil {
			return rollback(fmt.Errorf("无法无覆盖地发布 %s（%w）", name, err))
		}
	}
	if replaceDigests != nil {
		if err := tx.verifyReplacedEntries(ctx, backedUp, replaceDigests); err != nil {
			return rollback(err)
		}
	}
	if err := tx.checkLocation(ctx); err != nil {
		return rollback(err)
	}
	for index, name := range names {
		if record != nil {
			if err := checkScopedBinaryFile(tx.bin, name, published[index]); err != nil {
				return rollback(err)
			}
		} else if _, err := tx.bin.Lstat(name); !errors.Is(err, fs.ErrNotExist) {
			if err == nil {
				err = fmt.Errorf("卸载期间 %s 出现了新的入口", name)
			}
			return rollback(err)
		}
	}
	recordName := tx.tool.recordName(tx.root)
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

// Check the captured files, not the paths that now contain the published binaries.
func (tx *scopedBinaryTransaction) verifyReplacedEntries(ctx context.Context, backedUp []fs.FileInfo, digests []string) error {
	ctx, cancel := context.WithTimeout(ctx, scopedDetectionTimeout)
	defer cancel()
	for index, name := range tx.tool.names {
		if backedUp[index] == nil {
			continue
		}
		digest, _, err := scopedBinaryDigest(ctx, tx.stage, name+".old", backedUp[index], false)
		if err != nil {
			return fmt.Errorf("无法复核待替换入口 %s（%w）", name, err)
		}
		if digest != digests[index] {
			return fmt.Errorf("待替换入口 %s 的内容已变化，请刷新后重新选择替换", name)
		}
	}
	return ctx.Err()
}
