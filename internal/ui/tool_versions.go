package desktop

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"devbox/internal/devtools"
	"heforge-mygoui-shadcn/basenova"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type toolDialogDrafts struct {
	nodeMajor *ui.Signal[string]
	pythonID  *ui.Signal[string]
}

func newToolDialogDrafts(found *[]devtools.ToolDetection) *toolDialogDrafts {
	var initNode, initPython string
	if found != nil && len(*found) > 0 {
		primary := primaryDetection(*found)
		initNode = defaultNodeMajorChoice(primary)
		if primary.WorkspacePython != nil && len(primary.WorkspacePython.Candidates) > 0 {
			initPython = primary.WorkspacePython.Candidates[0].ID
		}
	}
	return &toolDialogDrafts{
		nodeMajor: ui.NewSignal(initNode),
		pythonID:  ui.NewSignal(initPython),
	}
}

func syncToolDialogDrafts(drafts *toolDialogDrafts, result devtools.ToolDetection) {
	if options := result.WorkspaceNode; options != nil && len(options.Majors) > 0 {
		cur := drafts.nodeMajor.Peek()
		major, err := strconv.Atoi(cur)
		currentMajor := nodeMajorVersion(result.Version)
		valid := err == nil && slices.Contains(options.Majors, major)
		if !valid || (result.Status == "available" && cur == currentMajor && len(options.Majors) > 1) {
			drafts.nodeMajor.Set(defaultNodeMajorChoice(result))
		}
	}
	if options := result.WorkspacePython; options != nil && len(options.Candidates) > 0 {
		cur := drafts.pythonID.Peek()
		if !slices.ContainsFunc(options.Candidates, func(c devtools.WorkspacePythonCandidate) bool { return c.ID == cur }) {
			drafts.pythonID.Set(options.Candidates[0].ID)
		}
	}
}

func nodeMajorVersion(version string) string {
	major, _, _ := strings.Cut(strings.TrimPrefix(version, "v"), ".")
	return major
}

func defaultNodeMajorChoice(result devtools.ToolDetection) string {
	options := result.WorkspaceNode
	if options == nil || len(options.Majors) == 0 {
		return ""
	}
	currentMajor := nodeMajorVersion(result.Version)
	if result.Status == "available" && currentMajor != "" {
		// Prefer the first alternative LTS major so the primary switch button is actionable on open.
		for _, major := range options.Majors {
			m := strconv.Itoa(major)
			if m != currentMajor {
				return m
			}
		}
		return currentMajor
	}
	if slices.Contains(options.Majors, options.DefaultMajor) {
		return strconv.Itoa(options.DefaultMajor)
	}
	return strconv.Itoa(options.Majors[0])
}

func workspaceNodeActions(card *toolCardState, result devtools.ToolDetection, selected *ui.Signal[string]) {
	window := ui.Current()
	options := result.WorkspaceNode
	run := func(action devtools.ToolInstallAction, major int) {
		card.start(func(ctx context.Context) (devtools.ToolInstallTask, error) {
			return card.service.StartWorkspaceNodeAction(ctx, card.project, action, major, result.ProjectRevision)
		})
	}
	ui.Column().Style(style.Gap(10), style.Align(style.Stretch)).Children(func() {
		if result.Status == "not_found" || result.Status == "available" {
			currentMajor := nodeMajorVersion(result.Version)
			if len(options.Majors) != 0 {
				radioOptions := make([]basenova.RadioOption[string], 0, len(options.Majors))
				for _, major := range options.Majors {
					val := strconv.Itoa(major)
					label := val
					if result.Status == "available" && val == currentMajor {
						label = val + "（当前）"
					}
					radioOptions = append(radioOptions, basenova.RadioOption[string]{Value: val, Label: label})
				}
				action := devtools.ToolInstallAction("install")
				if result.Status == "available" {
					action = "switch_node"
				}
				actionLabel := func() string {
					m := selected.Get()
					if result.Status == "available" {
						if m != "" && m == currentMajor {
							return "当前已是 " + m + " LTS"
						}
						if m != "" {
							return "切换到 " + m + " LTS"
						}
						return "切换 LTS 版本"
					}
					if m != "" {
						return "安装 Node.js " + m + " LTS"
					}
					return "安装 Node.js 和 npm"
				}
				basenova.Field("Node.js LTS 主版本", "", nil, func() {
					ui.Row().Style(style.Wrap(true), style.Gap(8), style.Align(style.Center)).Children(func() {
						basenova.RadioGroup(selected, "Node.js LTS 主版本", radioOptions, basenova.SizeSM, card.actionDisabled, nil)
						blocked := func() bool {
							m := selected.Get()
							return card.actionDisabled() || m == "" || (result.Status == "available" && m == currentMajor)
						}
						basenova.Button(actionLabel, basenova.SizeSM, basenova.VariantPrimary).
							Disabled(blocked).
							OnClick(func() {
								major, _ := strconv.Atoi(selected.Peek())
								run(action, major)
							})
					})
				})
			} else {
				ui.Text("当前没有仍在维护的 Node.js LTS 版本。").Style(basenova.CardDescStyle)
			}
		}
		if options.PreviousIssue != nil {
			issue := options.PreviousIssue
			basenova.Alert(basenova.AlertConfig{
				Kind:           basenova.AlertWarning,
				Message:        func() string { return issue.Message },
				ActionLabel:    "重新检测",
				ActionDisabled: card.retryDisabled,
				OnAction:       card.refresh,
			})
			if issue.Path != "" {
				basenova.IconTextButton("复制备份路径", basenova.IconCopy, basenova.SizeXS, basenova.VariantGhost).
					Style(style.AlignSelf(style.Start)).
					OnClick(func() { basenova.CopyText(window, issue.Path) })
			}
		}
		if result.Status == "available" && options.PreviousVersion != "" {
			ui.Row().Style(style.Wrap(true), style.Gap(8), style.Align(style.Center)).Children(func() {
				ui.Text("上一套已核验运行时：" + options.PreviousVersion).Style(basenova.CardDescStyle)
				basenova.Button("离线切回 "+options.PreviousVersion, basenova.SizeSM, basenova.VariantOutline).
					Disabled(card.actionDisabled).
					OnClick(func() { run("restore_node", 0) })
			})
		}
	})
}

func canUpdateWorkspaceTool(result devtools.ToolDetection) bool {
	if result.WorkspaceNode == nil {
		return true
	}
	major, err := strconv.Atoi(nodeMajorVersion(result.Version))
	return err == nil && slices.Contains(result.WorkspaceNode.Majors, major)
}

func workspacePythonActions(card *toolCardState, result devtools.ToolDetection, selectedID *ui.Signal[string]) {
	options := result.WorkspacePython
	candidatesByID := make(map[string]devtools.WorkspacePythonCandidate, len(options.Candidates))
	versionCount := make(map[string]int, len(options.Candidates))
	for _, candidate := range options.Candidates {
		candidatesByID[candidate.ID] = candidate
		versionCount[candidate.Version]++
	}
	run := func(action devtools.ToolInstallAction, target string) {
		card.start(func(ctx context.Context) (devtools.ToolInstallTask, error) {
			return card.service.StartWorkspacePythonAction(ctx, card.project, action, target, result.ProjectRevision)
		})
	}
	managed := result.Status == "available" || result.Status == "execution_blocked"
	ui.Column().Style(style.Gap(10), style.Align(style.Stretch)).Children(func() {
		if options.Message != "" {
			ui.Text(options.Message).Style(basenova.CardDescStyle, style.BreakAll(true))
		}
		if len(options.Candidates) != 0 {
			radioOptions := make([]basenova.RadioOption[string], 0, len(options.Candidates))
			for _, candidate := range options.Candidates {
				label := candidate.Version
				if versionCount[candidate.Version] > 1 && candidate.Series != "" {
					label = fmt.Sprintf("%s (%s)", candidate.Version, candidate.Series)
				}
				radioOptions = append(radioOptions, basenova.RadioOption[string]{
					Value: candidate.ID,
					Label: label,
				})
			}
			action, label := devtools.ToolInstallAction("install"), "创建环境"
			if managed {
				action, label = "update", "新建版本并切换"
			}
			basenova.Field("工作区 Python 版本", "", nil, func() {
				ui.Row().Style(style.Wrap(true), style.Gap(8), style.Align(style.Center)).Children(func() {
					basenova.RadioGroup(selectedID, "工作区 Python 版本", radioOptions, basenova.SizeSM, card.actionDisabled, nil)
					basenova.Button(label, basenova.SizeSM, basenova.VariantPrimary).
						Disabled(func() bool {
							_, ok := candidatesByID[selectedID.Get()]
							return card.actionDisabled() || !ok
						}).
						OnClick(func() {
							if _, ok := candidatesByID[selectedID.Peek()]; ok {
								run(action, selectedID.Peek())
							}
						})
				})
				if managed {
					ui.Text(func() string {
						candidate, ok := candidatesByID[selectedID.Get()]
						if !ok {
							return ""
						}
						if result.Version != "" {
							return fmt.Sprintf("Python %s → %s。新环境不继承第三方包，原环境会保留为备份。", result.Version, candidate.Version)
						}
						return fmt.Sprintf("将新建 Python %s 环境，不继承第三方包，原环境会保留为备份。", candidate.Version)
					}).Style(basenova.CaptionStyle, style.BreakAll(true))
				}
			})
		}
		if managed {
			ui.Row().Style(style.Gap(8)).Children(func() {
				basenova.Button("移除环境", basenova.SizeSM, basenova.VariantDestructive).Disabled(card.actionDisabled).OnClick(func() {
					card.askConfirm("移除环境", "当前 .venv 将移出并作为备份保留。", "移除环境", true, func() {
						run("uninstall", "")
					})
				})
			})
		}
		if options.BackupMessage != "" {
			basenova.Alert(basenova.AlertConfig{
				Kind:           basenova.AlertWarning,
				Message:        func() string { return options.BackupMessage },
				ActionLabel:    "重新检测",
				ActionDisabled: card.retryDisabled,
				OnAction:       card.refresh,
			})
		}
		if len(options.Backups) > 0 {
			ui.Divider()
			ui.Column().Style(style.Gap(8), style.Align(style.Stretch)).Children(func() {
				ui.Text("已保留的环境").Style(basenova.SectionTitleStyle)
				for _, backup := range options.Backups {
					ui.Row().Style(basenova.ItemSurfaceStyle, style.Wrap(true), style.Align(style.Center), style.Gap(8), style.Padding(8, 10)).Children(func() {
						ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2)).Children(func() {
							ui.Text(fmt.Sprintf("Python %s · %s", backup.Version, time.UnixMilli(backup.SavedAt).Format("2006-01-02 15:04:05"))).
								Style(basenova.SmallBodyStyle, style.FontWeight(style.Medium), basenova.TabularStyle)
							if backup.Deleting {
								ui.Text("删除未完成").Style(basenova.CaptionStyle, style.TextColor(style.Palette.Danger))
							} else if !backup.Available {
								ui.Text("基础解释器不可用").Style(basenova.CaptionStyle)
							}
						})
						ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
							if backup.Available && !backup.Deleting && (managed || result.Status == "not_found") {
								basenova.Button("恢复环境", basenova.SizeSM, basenova.VariantOutline).Disabled(card.actionDisabled).OnClick(func() {
									card.askConfirm("恢复环境", "将备份恢复为当前 .venv。已有受管环境会保留为备份。", "恢复环境", false, func() {
										run("restore_venv", backup.ID)
									})
								})
							}
							deleteLabel := "删除…"
							confirmTitle := "永久删除备份"
							if backup.Deleting {
								deleteLabel = "继续删除…"
								confirmTitle = "继续删除备份"
							}
							basenova.Button(deleteLabel, basenova.SizeSM, basenova.VariantGhost).Disabled(card.actionDisabled).OnClick(func() {
								card.askConfirm(confirmTitle, "将永久删除所选 Python 环境备份。", confirmTitle, true, func() {
									run("delete_venv_backup", backup.ID)
								})
							})
						})
					})
				}
			})
		}
	})
}
