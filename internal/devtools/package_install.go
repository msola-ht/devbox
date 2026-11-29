package devtools

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"devbox/internal/localcmd"
)

type packageCommand struct {
	path string
	args []string
	env  []string
	dir  string
}

type commandEngineHooks struct {
	lockKey        string
	busyMessage    string
	native         bool
	prepare        func(ctx context.Context, ic installContext) (packageCommand, error)
	interpretError func(ic installContext, cmd packageCommand, exitErr *exec.ExitError) (ToolInstallStatus, string, bool)
	verify         func(ic installContext, results, companion []ToolDetection) (ToolInstallStatus, string)
}

func runCommandEngine(ctx context.Context, ic installContext, hooks commandEngineHooks) (ToolInstallStatus, string) {
	installation := &ic.service.installation
	if hooks.lockKey != "" {
		if !installation.claimInstaller(hooks.lockKey) {
			return installFailed, hooks.busyMessage
		}
		defer installation.releaseInstaller(hooks.lockKey)
	}

	results, err := ic.recipe.detect(ic.service, ctx, true)
	if err != nil {
		return installFailed, fmt.Sprintf("安装前无法检测 %s（%v）。", ic.recipe.name, err)
	}
	if slices.ContainsFunc(results, func(result ToolDetection) bool { return availableForInstall(ic.tool, result) }) {
		ic.service.refreshCompanionTool(ctx, ic.spec.companion)
		return installSucceeded, fmt.Sprintf("已检测到可用的 %s。", ic.recipe.name)
	}

	cmd, err := hooks.prepare(ctx, ic)
	if errors.Is(err, errMissingInstaller) {
		return installMissingInstaller, err.Error()
	}
	if err != nil {
		return installFailed, err.Error()
	}

	message := fmt.Sprintf("正在安装 %s…", ic.recipe.name)
	var runErr error
	if hooks.native {
		runErr = installation.runNativePackageCommand(ctx, ic.job, cmd, message+" 如系统要求，请完成授权。")
	} else {
		installation.updateMessage(ic.job, message)
		runErr = cmd.run(ctx, ic.job)
	}
	if errors.Is(runErr, context.Canceled) && ctx.Err() == nil {
		return installCanceled, "安装已取消。"
	}

	installation.closeCancellation(ctx, ic.job, fmt.Sprintf("正在重新检测 %s…", ic.recipe.name))
	results, companion, err := ic.service.refreshInstalledTool(ic.recipe, ic.spec.companion)

	var exitErr *exec.ExitError
	if hooks.interpretError != nil && errors.As(runErr, &exitErr) {
		if status, msg, handled := hooks.interpretError(ic, cmd, exitErr); handled {
			return status, msg
		}
	}
	if runErr != nil {
		return installFailed, fmt.Sprintf("安装 %s 失败（%v）。请查看任务输出。", ic.recipe.name, runErr)
	}
	if err != nil || !slices.ContainsFunc(results, func(result ToolDetection) bool { return availableForInstall(ic.tool, result) }) {
		return installNotDetected, fmt.Sprintf("安装命令已完成，暂未检出可用的 %s。", ic.recipe.name)
	}
	if hooks.verify != nil {
		return hooks.verify(ic, results, companion)
	}
	if ic.spec.verifyCompanion && ic.spec.companion != "" && !slices.ContainsFunc(companion, availableTool) {
		return installNotDetected, fmt.Sprintf("已检测到 %s，暂未检出同一安装包提供的 %s。", ic.recipe.name, installRecipes[ic.spec.companion].name)
	}
	return installSucceeded, fmt.Sprintf("已安装 %s。", ic.recipe.name)
}

type winGetEngine struct{}

func (winGetEngine) cancelMessage(recipe installRecipe) string {
	return defaultInstallCancelMessage(recipe)
}

func (winGetEngine) run(ctx context.Context, ic installContext) (ToolInstallStatus, string) {
	return runCommandEngine(ctx, ic, commandEngineHooks{
		lockKey:     windowsPkgLockKey,
		busyMessage: "同一安装渠道已有任务进行中，请稍后重试。",
		native:      true,
		prepare: func(ctx context.Context, ic installContext) (packageCommand, error) {
			return ic.service.winGetCommand(ctx, ic.spec.packageID, ic.spec.installerType)
		},
		interpretError: func(ic installContext, _ packageCommand, exitErr *exec.ExitError) (ToolInstallStatus, string, bool) {
			switch uint32(exitErr.ExitCode()) {
			case 0x8a150046:
				return installFailed, "WinGet 源条款尚未接受。请在终端运行 winget search --source winget --id " + ic.spec.packageID + "，阅读提示后重试。", true
			case 0x8a150041:
				return installFailed, "此软件包需要接受许可条款。请在终端运行 winget install --exact --source winget --id " + ic.spec.packageID + "，查看并处理提示。", true
			default:
				return "", "", false
			}
		},
	})
}

type aptEngine struct{}

func (aptEngine) cancelMessage(recipe installRecipe) string {
	return defaultInstallCancelMessage(recipe)
}

func (aptEngine) run(ctx context.Context, ic installContext) (ToolInstallStatus, string) {
	return runCommandEngine(ctx, ic, commandEngineHooks{
		lockKey:     string(channelAPT),
		busyMessage: "同一安装渠道已有任务进行中，请稍后重试。",
		native:      true,
		prepare: func(ctx context.Context, ic installContext) (packageCommand, error) {
			return ic.service.aptCommand(ctx, ic.spec.packages)
		},
		interpretError: func(_ installContext, cmd packageCommand, exitErr *exec.ExitError) (ToolInstallStatus, string, bool) {
			if cmd.path != "/usr/bin/pkexec" {
				return "", "", false
			}
			switch exitErr.ExitCode() {
			case 126:
				return installCanceled, "已取消系统授权。", true
			case 127:
				return installFailed, "无法完成系统授权。请查看任务输出，或在终端使用 APT 安装。", true
			default:
				return "", "", false
			}
		},
	})
}

type npmEngine struct{}

func (npmEngine) cancelMessage(recipe installRecipe) string {
	return defaultInstallCancelMessage(recipe)
}

func (npmEngine) run(ctx context.Context, ic installContext) (ToolInstallStatus, string) {
	return runCommandEngine(ctx, ic, commandEngineHooks{
		lockKey:     string(channelNPM),
		busyMessage: "同一安装渠道已有任务进行中，请稍后重试。",
		native:      false,
		prepare: func(ctx context.Context, ic installContext) (packageCommand, error) {
			return ic.service.npmCommand(ctx, ic.spec.packageID, ic.spec.minNodeMajor)
		},
		verify: func(ic installContext, results, _ []ToolDetection) (ToolInstallStatus, string) {
			bin := userBinDir()
			target := filepath.Join(bin, ic.recipe.bin)
			if availableAt(results, target) {
				return installSucceeded, fmt.Sprintf("已安装 %s 到 %s。", ic.recipe.name, bin)
			}
			return installNotDetected, fmt.Sprintf("npm 安装已完成，暂未在 %s 检出 %s。", bin, ic.recipe.name)
		},
	})
}

func (s *Service) refreshInstalledTool(recipe installRecipe, companionTool InstallTool) ([]ToolDetection, []ToolDetection, error) {
	ctx := s.installation.ctx
	var companion []ToolDetection
	var checks sync.WaitGroup
	if companionTool != "" {
		checks.Go(func() { companion = s.refreshCompanionTool(ctx, companionTool) })
	}
	results, err := recipe.detect(s, ctx, true)
	checks.Wait()
	return results, companion, err
}

func (s *Service) refreshCompanionTool(ctx context.Context, companionTool InstallTool) []ToolDetection {
	if companionTool != "" {
		if other, ok := installRecipes[companionTool]; ok {
			results, _ := other.detect(s, ctx, true)
			return results
		}
	}
	return nil
}

func availableTool(result ToolDetection) bool { return result.Status == statusAvailable }

func availableAt(results []ToolDetection, expected string) bool {
	resolved, _ := filepath.EvalSymlinks(expected)
	return slices.ContainsFunc(results, func(result ToolDetection) bool {
		if !availableTool(result) {
			return false
		}
		if result.Path == expected {
			return true
		}
		actual := result.resolvedPath
		if actual == "" {
			actual, _ = filepath.EvalSymlinks(result.Path)
		}
		return resolved != "" && actual == resolved
	})
}

var errMissingInstaller = errors.New("缺少安装程序")

func (cmd packageCommand) run(ctx context.Context, job *toolInstallJob) error {
	return localcmd.RunInDirectory(ctx, cmd.dir, cmd.path, cmd.args, cmd.env, &job.output, &job.output)
}

func (i *toolInstallation) runNativePackageCommand(ctx context.Context, job *toolInstallJob, cmd packageCommand, message string) error {
	if !i.beginNativeInstall(ctx, job, message) {
		return context.Canceled
	}
	defer i.endNativeInstall(job)
	return cmd.run(context.WithoutCancel(ctx), job)
}

func (s *Service) winGetCommand(ctx context.Context, packageID, installerType string) (packageCommand, error) {
	results, err := s.DetectWinGet(ctx, true)
	if err != nil {
		return packageCommand{}, fmt.Errorf("无法检测 WinGet：%w", err)
	}
	index := slices.IndexFunc(results, availableTool)
	if index < 0 {
		return packageCommand{}, fmt.Errorf("WinGet 当前不可用，请在「系统包管理器」中安装或修复：%w", errMissingInstaller)
	}
	args := []string{
		"install", "--id", packageID, "--exact", "--source", "winget", "--no-upgrade", "--disable-interactivity",
	}
	if installerType != "" {
		args = append(args, "--installer-type", installerType)
	}
	return packageCommand{path: results[index].Path, args: args}, nil
}

func (s *Service) aptCommand(ctx context.Context, packages []string) (packageCommand, error) {
	const apt = "/usr/bin/apt-get"
	if _, err := exec.LookPath(apt); err != nil {
		return packageCommand{}, fmt.Errorf("未找到 APT：%w", errMissingInstaller)
	}
	args := []string{"--assume-yes", "--no-upgrade", "--no-remove"}
	mode, scheme, proxyURL, err := s.installation.proxy.ResolveProxy(ctx)
	if err != nil {
		return packageCommand{}, fmt.Errorf("无法准备 APT 代理设置（%v）。", err)
	}
	switch mode {
	case "direct":
		args = append(args, "-o", "Acquire::http::Proxy=false", "-o", "Acquire::https::Proxy=false")
	case "manual":
		if proxyURL != "" {
			aptProxy := proxyURL
			if scheme == "socks5" {
				aptProxy = "socks5h://" + strings.TrimPrefix(proxyURL, "socks5://")
			}
			args = append(args, "-o", "Acquire::http::Proxy="+aptProxy, "-o", "Acquire::https::Proxy="+aptProxy)
		}
	}
	args = append(args, "install")
	args = append(args, packages...)
	if os.Geteuid() == 0 {
		return packageCommand{path: apt, args: args}, nil
	}
	const pkexec = "/usr/bin/pkexec"
	if _, err := exec.LookPath(pkexec); err != nil {
		return packageCommand{}, fmt.Errorf("未找到系统授权程序 pkexec，请通过终端使用 APT：%w", errMissingInstaller)
	}
	return packageCommand{path: pkexec, args: append([]string{"--disable-internal-agent", apt}, args...)}, nil
}

func (s *Service) npmCommand(ctx context.Context, packageSpec string, minNodeMajor int) (packageCommand, error) {
	results, err := s.DetectNPM(ctx, true)
	if err != nil {
		return packageCommand{}, err
	}
	if !slices.ContainsFunc(results, availableTool) {
		return packageCommand{}, fmt.Errorf("请先在开发工具页安装 Node.js 和 npm：%w", errMissingInstaller)
	}
	probeCtx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	var path string
	for _, result := range results {
		if !availableTool(result) || probeCtx.Err() != nil {
			continue
		}
		node, err := exec.LookPath(filepath.Join(filepath.Dir(result.Path), "node"))
		if err != nil {
			node, err = exec.LookPath("node")
		}
		if err != nil || !filepath.IsAbs(node) {
			continue
		}
		output, err := runJavaScriptVersion(probeCtx, node, nil)
		major, _, _ := strings.Cut(strings.TrimPrefix(firstOutputLine(output), "v"), ".")
		version, _ := strconv.Atoi(major)
		if err == nil && version >= minNodeMajor {
			path = result.Path
			break
		}
	}
	if err := probeCtx.Err(); err != nil {
		return packageCommand{}, fmt.Errorf("无法检查 npm 使用的 Node.js：%w", err)
	}
	if path == "" {
		return packageCommand{}, fmt.Errorf("未找到使用 Node.js %d 或更新版本的 npm，请先安装兼容的 Node.js 和 npm：%w", minNodeMajor, errMissingInstaller)
	}
	bin := userBinDir()
	if bin == "" {
		return packageCommand{}, errors.New("无法确定用户工具目录。")
	}
	prefix := filepath.Dir(bin)
	env, err := s.installation.proxy.CommandEnvironment(ctx)
	if err != nil {
		return packageCommand{}, err
	}
	return packageCommand{
		path: path,
		args: []string{"install", "--global", "--prefix", prefix, packageSpec},
		dir:  filepath.Dir(prefix),
		env:  append(env, "PATH="+filepath.Dir(path)+string(os.PathListSeparator)+os.Getenv("PATH")),
	}, nil
}
