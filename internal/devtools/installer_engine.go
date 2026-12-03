package devtools

import (
	"context"
	"fmt"
	"io/fs"
)

const windowsPkgLockKey = "windows_pkg"

type installContext struct {
	service     *Service
	tool        InstallTool
	project     string
	projectInfo fs.FileInfo
	action      ToolInstallAction
	recipe      installRecipe
	spec        installSpec
	job         *toolInstallJob
}

// installerEngine encapsulates one installation channel's lifecycle.
type installerEngine interface {
	run(ctx context.Context, ic installContext) (ToolInstallStatus, string)
	cancelMessage(recipe installRecipe) string
}

var channelEngines = map[InstallChannel]installerEngine{
	channelHomebrew:     homebrewEngine{},
	channelWinGet:       winGetEngine{},
	channelAPT:          aptEngine{},
	channelNPM:          npmEngine{},
	channelAstral:       astralUVEngine{},
	channelAppInstaller: winGetMaintenanceEngine{},
	channelChocolatey:   chocolateyEngine{},
}

func defaultInstallCancelMessage(recipe installRecipe) string {
	return fmt.Sprintf("已取消 %s 安装。安装期间的本机变更可能已生效。", recipe.name)
}
