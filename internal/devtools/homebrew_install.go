package devtools

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"

	"devbox/internal/localcmd"
)

type homebrewEngine struct{}

func (homebrewEngine) cancelMessage(recipe installRecipe) string {
	return defaultInstallCancelMessage(recipe)
}

func (homebrewEngine) run(ctx context.Context, ic installContext) (ToolInstallStatus, string) {
	s, tool, recipe, spec, job := ic.service, ic.tool, ic.recipe, ic.spec, ic.job
	brews, err := s.DetectHomebrew(ctx, true)
	if err != nil {
		return installFailed, fmt.Sprintf("无法检测 Homebrew（%v）。", err)
	}
	index := slices.IndexFunc(brews, availableTool)
	if index < 0 {
		return installMissingHomebrew, "未找到可用的 Homebrew。请先安装 Homebrew，再重试。"
	}
	brew := brews[index].Path
	output, err := runCommand(ctx, brew, []string{"--prefix"})
	prefix := firstOutputLine(output)
	if err != nil || !filepath.IsAbs(prefix) {
		return installFailed, "无法读取 Homebrew 安装位置。请检查 Homebrew 后重试。"
	}
	prefix, err = filepath.EvalSymlinks(prefix)
	if err != nil {
		return installFailed, fmt.Sprintf("无法访问 Homebrew 安装位置（%v）。", err)
	}
	install := &s.installation
	lockKey := "homebrew:" + prefix
	if !install.claimInstaller(lockKey) {
		return installFailed, "该 Homebrew 正在安装另一个工具。请在当前任务完成后重试。"
	}
	defer install.releaseInstaller(lockKey)

	bindir := filepath.Join(prefix, "bin")
	if spec.kegOnly {
		bindir = filepath.Join(prefix, "opt", spec.packageID, "bin")
	}
	location := homebrewLocation{bin: filepath.Join(bindir, recipe.bin)}
	if output, err := runCommand(ctx, brew, []string{"--cellar"}); err == nil {
		if cellar := firstOutputLine(output); filepath.IsAbs(cellar) {
			location.cellar = cellar
		}
	}
	s.homebrewPaths.remember(tool, spec.companion, location)

	results, err := recipe.detect(s, ctx, true)
	if err != nil {
		return installFailed, fmt.Sprintf("安装前无法检测 %s（%v）。", recipe.name, err)
	}
	if slices.ContainsFunc(results, func(result ToolDetection) bool { return availableForInstall(tool, result) }) {
		s.refreshCompanionTool(ctx, spec.companion)
		return installSucceeded, fmt.Sprintf("已检测到可用的 %s。", recipe.name)
	}
	env, err := install.proxy.CommandEnvironment(ctx)
	if err != nil {
		return installFailed, fmt.Sprintf("无法准备 Homebrew 安装环境（%v）。", err)
	}
	env = append(env,
		"HOMEBREW_NO_ASK=1",
		"HOMEBREW_NO_AUTO_UPDATE=1",
		"HOMEBREW_NO_INSTALL_CLEANUP=1",
		"HOMEBREW_NO_INSTALL_UPGRADE=1",
		"HOMEBREW_NO_INSTALLED_DEPENDENTS_CHECK=1",
		"NONINTERACTIVE=1",
	)
	install.updateMessage(job, fmt.Sprintf("正在通过 Homebrew 安装 %s…", recipe.name))
	runErr := localcmd.Run(ctx, brew, []string{"install", "--formula", spec.packageID}, env, &job.output, &job.output)

	// The command has finished changing the system. Finish detection even if the user canceled it.
	install.closeCancellation(ctx, job, fmt.Sprintf("正在重新检测 %s…", recipe.name))
	results, companion, err := s.refreshInstalledTool(recipe, spec.companion)
	if runErr != nil {
		return installFailed, fmt.Sprintf("Homebrew 安装 %s 失败（%v）。", recipe.name, runErr)
	}
	if err != nil {
		return installNotDetected, fmt.Sprintf("Homebrew 安装命令已完成，重新检测 %s 失败（%v）。", recipe.name, err)
	}
	if availableAt(results, location.bin) {
		if spec.verifyCompanion && spec.companion != "" {
			other := installRecipes[spec.companion]
			if !availableAt(companion, filepath.Join(bindir, other.bin)) {
				return installNotDetected, fmt.Sprintf("已检测到 %s，暂未检出同一 formula 提供的 %s。", recipe.name, other.name)
			}
		}
		if spec.kegOnly {
			return installSucceeded, fmt.Sprintf("已通过 Homebrew 安装 %s。终端若未检出，可将 %s 加入 PATH。", recipe.name, bindir)
		}
		return installSucceeded, fmt.Sprintf("已通过 Homebrew 安装 %s。", recipe.name)
	}
	return installNotDetected, fmt.Sprintf("Homebrew 安装命令已完成，未能读取该安装的 %s 版本。", recipe.name)
}
