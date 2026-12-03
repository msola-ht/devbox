package devtools

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"devbox/internal/projectdir"
)

func userBinDir() string {
	home, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(home) {
		return ""
	}
	return filepath.Join(home, ".local", "bin")
}

type astralUVEngine struct{}

func (astralUVEngine) cancelMessage(recipe installRecipe) string {
	return defaultInstallCancelMessage(recipe)
}

func (astralUVEngine) run(ctx context.Context, ic installContext) (ToolInstallStatus, string) {
	if ic.project != "" {
		return runScopedUV(ctx, ic)
	}
	return runGlobalUserUV(ctx, ic)
}

func runGlobalUserUV(ctx context.Context, ic installContext) (ToolInstallStatus, string) {
	s, recipe, job := ic.service, ic.recipe, ic.job
	install := &s.installation
	bin := userBinDir()
	if bin == "" {
		return installFailed, "无法确定用户工具目录。"
	}
	lockKey := "user_bin:" + bin
	if !install.claimInstaller(lockKey) {
		return installFailed, "同一安装渠道已有任务进行中，请稍后重试。"
	}
	defer install.releaseInstaller(lockKey)

	results, err := recipe.detect(s, ctx, true)
	if err != nil {
		return installFailed, fmt.Sprintf("安装前无法检测 %s（%v）。", recipe.name, err)
	}
	if slices.ContainsFunc(results, availableTool) {
		return installSucceeded, fmt.Sprintf("已检测到可用的 %s。", recipe.name)
	}
	if err := os.MkdirAll(bin, 0755); err != nil {
		return installFailed, fmt.Sprintf("无法创建用户工具目录（%v）。", err)
	}
	for _, name := range []string{"uv", "uvx"} {
		path := filepath.Join(bin, name)
		if _, err := os.Lstat(path); err == nil {
			return installFailed, fmt.Sprintf("安装位置已有 %s。请检查并移走该入口后重试。", path)
		} else if !errors.Is(err, fs.ErrNotExist) {
			return installFailed, fmt.Sprintf("无法检查安装位置 %s（%v）。", path, err)
		}
	}
	temp, err := os.MkdirTemp(bin, ".devbox-uv-")
	if err != nil {
		return installFailed, fmt.Sprintf("无法准备 uv 安装目录（%v）。", err)
	}
	defer os.RemoveAll(temp)

	client, err := install.proxy.DownloadClient(ctx)
	if err != nil {
		return installFailed, fmt.Sprintf("无法准备 uv 下载（%v）。", err)
	}
	defer client.CloseIdleConnections()
	archive, err := install.downloadUVRelease(ctx, client, temp, "", job)
	if err != nil {
		return installFailed, err.Error()
	}
	stage := filepath.Join(temp, "bin")
	install.updateMessage(job, "正在解包并检查 uv…")
	if err := extractUVRelease(ctx, archive, stage); err != nil {
		return installFailed, err.Error()
	}
	if result := detectVersion(ctx, filepath.Join(stage, "uv"), "uv "); result.Status != statusAvailable {
		return installFailed, result.Message
	}

	if !install.closeCancellation(ctx, job, "正在写入并复检 uv…") {
		return installCanceled, "安装已取消。"
	}
	// Link on the same filesystem so an existing entry is never overwritten.
	stagedUVX, uvx := filepath.Join(stage, "uvx"), filepath.Join(bin, "uvx")
	if err := os.Link(stagedUVX, uvx); err != nil {
		return installFailed, fmt.Sprintf("无法安装 uvx（%v）。", err)
	}
	if err := os.Link(filepath.Join(stage, "uv"), filepath.Join(bin, "uv")); err != nil {
		if original, originalErr := os.Stat(stagedUVX); originalErr == nil {
			if current, currentErr := os.Lstat(uvx); currentErr == nil && os.SameFile(original, current) {
				if removeErr := os.Remove(uvx); removeErr != nil {
					return installFailed, fmt.Sprintf("无法安装 uv（%v）。已写入的 uvx 保留在 %s（%v）。", err, uvx, removeErr)
				}
			}
		}
		_, _ = s.DetectUV(install.ctx, true)
		return installFailed, fmt.Sprintf("无法安装 uv（%v）。", err)
	}
	results, err = s.DetectUV(install.ctx, true)
	if err == nil && availableAt(results, filepath.Join(bin, "uv")) {
		return installSucceeded, fmt.Sprintf("已安装 uv 到 %s。", bin)
	}
	return installNotDetected, "uv 已写入用户工具目录，暂未检出可用版本。"
}

func runScopedUV(ctx context.Context, ic installContext) (ToolInstallStatus, string) {
	s, job := ic.service, ic.job
	install := &s.installation
	homeDir := ic.project
	root, err := projectdir.Open(homeDir)
	if err != nil {
		return installFailed, err.Error()
	}
	_ = root.Close()

	bin := filepath.Join(homeDir, ".local", "bin")
	lockKey := "scoped_bin:" + bin
	if !install.claimInstaller(lockKey) {
		return installFailed, "当前目录已有安装任务进行中，请稍后重试。"
	}
	defer install.releaseInstaller(lockKey)

	uvName, uvxName := uvBinaryNames()
	uvPath, uvxPath := filepath.Join(bin, uvName), filepath.Join(bin, uvxName)

	if ic.action == uninstallAction {
		if !install.closeCancellation(ctx, job, "正在移除指定目录中的 uv…") {
			return installCanceled, "已取消卸载。"
		}
		if err := removeIfExists(uvPath); err != nil {
			return installFailed, fmt.Sprintf("无法移除 %s（%v）。", uvPath, err)
		}
		if err := removeIfExists(uvxPath); err != nil {
			return installFailed, fmt.Sprintf("无法移除 %s（%v）。", uvxPath, err)
		}
		_, _ = s.DetectScopedTool(install.ctx, toolUV, homeDir, true)
		return installSucceeded, "已从指定目录移除 uv。"
	}

	currentVersion := ""
	existing, _ := s.detectScopedUV(ctx, homeDir)
	if len(existing) > 0 && existing[0].Status == statusAvailable {
		if ic.action == installAction {
			return installSucceeded, fmt.Sprintf("当前目录已安装 uv %s。", existing[0].Version)
		}
		currentVersion = existing[0].Version
	}

	if err := os.MkdirAll(bin, 0755); err != nil {
		return installFailed, fmt.Sprintf("无法创建工具目录（%v）。", err)
	}
	temp, err := os.MkdirTemp(bin, ".devbox-uv-")
	if err != nil {
		return installFailed, fmt.Sprintf("无法准备 uv 临时目录（%v）。", err)
	}
	defer os.RemoveAll(temp)

	client, err := install.proxy.DownloadClient(ctx)
	if err != nil {
		return installFailed, fmt.Sprintf("无法准备 uv 下载（%v）。", err)
	}
	defer client.CloseIdleConnections()

	archive, err := install.downloadUVRelease(ctx, client, temp, currentVersion, job)
	if err != nil {
		return installFailed, err.Error()
	}
	if archive == "" {
		return installSucceeded, "当前目录中的 uv 已是最新版本。"
	}

	stage := filepath.Join(temp, "bin")
	install.updateMessage(job, "正在解包并检查 uv…")
	if err := extractUVRelease(ctx, archive, stage); err != nil {
		return installFailed, err.Error()
	}

	env, err := projectdir.ApplyHomeEnv(nil, homeDir)
	if err != nil {
		return installFailed, err.Error()
	}
	stagedUV, stagedUVX := filepath.Join(stage, uvName), filepath.Join(stage, uvxName)
	if result := detectVersionWithEnv(ctx, stagedUV, "uv ", env); result.Status != statusAvailable {
		return installFailed, result.Message
	}

	commitMsg := "正在写入并复检 uv…"
	if ic.action == updateAction {
		commitMsg = "正在替换并复检 uv…"
	}
	if !install.closeCancellation(ctx, job, commitMsg) {
		if ic.action == updateAction {
			return installCanceled, "已取消更新。"
		}
		return installCanceled, "安装已取消。"
	}

	if err := replaceBinaries(
		binaryReplacement{src: stagedUVX, dst: uvxPath},
		binaryReplacement{src: stagedUV, dst: uvPath},
	); err != nil {
		return installFailed, fmt.Sprintf("无法写入 uv 工具（%v）。", err)
	}

	verified, err := s.DetectScopedTool(install.ctx, toolUV, homeDir, true)
	if err == nil && len(verified) > 0 && verified[0].Status == statusAvailable {
		if ic.action == updateAction {
			return installSucceeded, fmt.Sprintf("已更新指定目录中的 uv 到 %s。", verified[0].Version)
		}
		return installSucceeded, fmt.Sprintf("已安装 uv %s 到 %s。", verified[0].Version, bin)
	}
	return installNotDetected, "uv 已写入指定目录，暂未检出可用版本。"
}

func removeIfExists(path string) error {
	err := os.Remove(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

type binaryReplacement struct {
	src string
	dst string
}

// replaceBinaries replaces one or more binaries transactionally, rolling back any
// already replaced files if a later replacement fails.
func replaceBinaries(items ...binaryReplacement) error {
	type committed struct {
		dst    string
		backup string
		hadOld bool
	}
	done := make([]committed, 0, len(items))

	rollback := func() {
		for idx := len(done) - 1; idx >= 0; idx-- {
			entry := done[idx]
			_ = os.Remove(entry.dst)
			if entry.hadOld {
				_ = os.Rename(entry.backup, entry.dst)
			}
		}
	}

	for _, item := range items {
		backup := item.dst + ".devbox-old"
		_ = os.Remove(backup)
		hadOld := false
		if _, err := os.Lstat(item.dst); err == nil {
			if err := os.Rename(item.dst, backup); err != nil {
				rollback()
				return err
			}
			hadOld = true
		}
		if err := os.Rename(item.src, item.dst); err != nil {
			if hadOld {
				_ = os.Rename(backup, item.dst)
			}
			rollback()
			return err
		}
		done = append(done, committed{dst: item.dst, backup: backup, hadOld: hadOld})
	}

	for _, entry := range done {
		if entry.hadOld {
			_ = os.Remove(entry.backup)
		}
	}
	return nil
}
