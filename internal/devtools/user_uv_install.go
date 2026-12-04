package devtools

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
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
		return uvWorkspaceRelease.run(ctx, ic)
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
	bin, err = filepath.EvalSymlinks(bin)
	if err != nil {
		return installFailed, fmt.Sprintf("无法确认用户工具目录（%v）。", err)
	}
	lockKey := "user_bin:" + bin
	if !install.claimInstaller(lockKey) {
		return installFailed, "同一安装渠道已有任务进行中，请稍后重试。"
	}
	defer install.releaseInstaller(lockKey)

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
	release, err := install.downloadBinaryRelease(ctx, client, uvReleaseSource, temp, "", "", job)
	if err != nil {
		return installFailed, err.Error()
	}
	stage := filepath.Join(temp, "bin")
	install.updateMessage(job, "正在解包并检查 uv…")
	if err := extractBinaryRelease(ctx, release.archive, stage, uvBinaries, uvReleaseSource.zipMatchBasename); err != nil {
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
	project := filepath.Dir(filepath.Dir(bin))
	if filepath.Join(project, scopedBinaryBin) == bin {
		defer func() {
			s.invalidateScopedDetection(installTarget{tool: toolUV, project: project})
			s.onToolEntriesChanged(ToolEntriesChange{Tool: toolUV, Project: project})
		}()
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
