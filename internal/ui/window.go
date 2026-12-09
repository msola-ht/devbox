package desktop

import (
	"context"
	"runtime"

	"devbox/internal/devtools"
	"devbox/internal/proxy"
	"devbox/internal/runtimeenv"
	"devbox/internal/shellenv"
	"devbox/internal/systeminfo"
	"devbox/internal/workspaceterminal"
	"heforge-mygoui-shadcn/basenova"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"
)

const (
	settingsPage        = "settings"
	sidebarExpanded     = 256
	sidebarExpandedMax  = 360
	sidebarIconBox      = 32
	sidebarOuterPadding = 8
	sidebarRail         = 4
	pagePadding         = 16
	overviewTwoCol      = 768
)

func textScale(ctx *ui.Context) float32 {
	if s := ctx.Preferences().TextScale; s > 0 {
		return s
	}
	return 1
}

func scaled(ctx *ui.Context, base float32) func() float32 {
	return func() float32 { return base * textScale(ctx) }
}

func scaledPad(ctx *ui.Context, edges ...float32) style.Attr {
	return style.Padding(func() style.Edges {
		s := textScale(ctx)
		out := make([]float32, len(edges))
		for i, edge := range edges {
			out[i] = edge * s
		}
		return style.Pad(out...)
	})
}

func sidebarCollapsedWidth(scale float32) float32 {
	return sidebarIconBox*scale + 2*sidebarOuterPadding
}

func sidebarExpandedWidth(scale float32) float32 {
	if scale <= 1 {
		return sidebarExpanded
	}
	return min(sidebarExpanded+(sidebarExpandedMax-sidebarExpanded)*(scale-1), sidebarExpandedMax)
}

// popoverMenuBaseWidth converts a clamped target menu width into the unscaled
// BaseStyle width passed to ui.Menu, which MyGo scales by Theme.Spacing / 4.
func popoverMenuBaseWidth(ctx *ui.Context, base, maxScaled float32) float32 {
	s := textScale(ctx)
	target := min(base*s, maxScaled)
	if winW := ctx.Size().Peek().Width; winW > 0 {
		target = min(target, max(float32(200), winW-16))
	}
	return target / s
}

type pageDefinition struct {
	id, label string
	icon      *ui.SVG
}

var pages = []pageDefinition{
	{"overview", "概览", overviewIcon},
	{"tools", "开发工具", toolsIcon},
	{settingsPage, "设置", settingsIcon},
}

// Content composes the desktop window from the app's services and preferences.
func Content(service *proxy.Service, system *systeminfo.Service, env *runtimeenv.Service, terminal *workspaceterminal.Service, tools *devtools.Service, shell *shellenv.Service, prefs *Preferences, toolChanges *ui.Signal[*devtools.ToolEntriesChange]) *ui.Content {
	return ui.View(func() { workspace(service, system, env, terminal, tools, shell, prefs, toolChanges) })
}

func workspace(service *proxy.Service, system *systeminfo.Service, env *runtimeenv.Service, terminal *workspaceterminal.Service, tools *devtools.Service, shell *shellenv.Service, prefs *Preferences, toolChanges *ui.Signal[*devtools.ToolEntriesChange]) {
	basenova.Setup()
	ctx := ui.Current()
	windowLifetime, cancelWindow := context.WithCancel(context.Background())
	ui.OnCleanup(cancelWindow)
	size := ctx.Size()
	expandedSidebarWidth := func() float32 { return sidebarExpandedWidth(textScale(ctx)) }
	collapsedSidebarWidth := func() float32 { return sidebarCollapsedWidth(textScale(ctx)) }
	compact := ui.NewMemo(func() bool { return size.Get().Width < expandedSidebarWidth()+512 })
	page := ui.NewSignal(prefs.Page)
	sidebar := ui.NewSignal(prefs.SidebarOpen)
	pageScroll := ui.NewScrollState()
	ui.Watch(page.Get, func(value, prev string) {
		if value != prev {
			pageScroll.ScrollTo(0, 0)
		}
		if value != prefs.Page {
			prefs.Page = value
			prefs.save()
		}
	})
	ui.Watch(sidebar.Get, func(value, _ bool) {
		if value != prefs.SidebarOpen {
			prefs.SidebarOpen = value
			prefs.save()
		}
	})
	drawer := ui.NewSignal(false)
	scope := newWorkspaceScope(ctx, windowLifetime, prefs)
	proxySettings := newProxySettings(ctx, windowLifetime, service)
	terminalPrefs := newTerminalSettings(ctx, windowLifetime, terminal)
	sidebarProgress := ui.AnimateTo(func() float32 {
		if sidebar.Get() {
			return 1
		}
		return 0
	}, basenova.SidebarMotion)
	animatedSidebarWidth := func() float32 {
		collapsed := collapsedSidebarWidth()
		expanded := expandedSidebarWidth()
		return collapsed + (expanded-collapsed)*sidebarProgress.Get()
	}
	sidebarWidth := func() float32 {
		if sidebar.Get() {
			return expandedSidebarWidth()
		}
		return collapsedSidebarWidth()
	}
	contentWidth := func() float32 {
		width := size.Get().Width - 2*pagePadding
		if !compact.Get() {
			width -= sidebarWidth() + 1 + sidebarRail
		}
		return max(0, width)
	}
	title := func() string {
		for _, item := range pages {
			if item.id == page.Get() {
				return item.label
			}
		}
		return ""
	}
	closeDrawer := func() { drawer.Set(false) }
	openSettings := func() {
		page.Set(settingsPage)
		closeDrawer()
	}
	shortcut := ui.Ctrl
	if runtime.GOOS == "darwin" {
		shortcut = ui.Cmd
	}
	ui.Watch(compact.Get, func(narrow, _ bool) {
		if !narrow {
			closeDrawer()
		}
	})
	toggleSidebar := func() { sidebar.Set(!sidebar.Peek()) }
	toggle := func() {
		if compact.Peek() {
			drawer.Set(!drawer.Peek())
		} else {
			toggleSidebar()
		}
	}
	navOpen := func() bool {
		if compact.Get() {
			return drawer.Get()
		}
		return sidebar.Get()
	}
	ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Stretch)).Children(func() {
		ui.Shortcut(shortcut, ui.KeyB, toggle)
		ui.Show(func() bool { return !compact.Get() }, func() {
			ui.Column().Style(
				style.Width(animatedSidebarWidth), style.NoShrink(true), style.Overflow(style.ClipX),
			).Children(func() {
				navigation(page, sidebar.Get, sidebarProgress, scope, proxySettings, nil, openSettings)
			})
			basenova.VDivider(0)
			ui.ButtonBase().TabStop(false).AccessHidden(true).FocusRing(false).
				Style(
					style.Width(sidebarRail), style.Padding(0), style.Radius(0), style.BorderWidth(0),
					style.NoShrink(true), style.Background(style.Transparent), style.Cursor(style.CursorPointer),
					style.Hover(style.Background(style.Palette.BorderStrong)),
					ui.Animate(basenova.ColorTransition),
				).OnClick(toggleSidebar)
		})
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.MinHeight(0), style.Align(style.Stretch)).Children(func() {
			header(title, navOpen, compact.Get, shortcut, toggle, prefs, func() {
				ui.Show(compact, func() {
					scope.switcher(nil, nil, true, nil)
				})
				if workspaceterminal.Supported() {
					workspaceTerminalButton(windowLifetime, terminal, scope, terminalPrefs.saving, func() bool {
						return size.Get().Width >= 480+160*textScale(ctx)
					})
				}
			})
			basenova.Separator()
			ui.ScrollView().TrackScroll(pageScroll).Style(style.Grow(1), style.MinHeight(0)).Children(func() {
				ui.Column().Style(style.Padding(pagePadding), style.Align(style.Stretch)).Children(func() {
					ui.DynamicOn(page.Get, func(active string) {
						switch active {
						case "overview":
							overview(system, env, contentWidth)
						case settingsPage:
							ui.Column().Style(style.Align(style.Stretch), style.Gap(16)).Children(func() {
								proxySettings.panel(contentWidth)
								if workspaceterminal.Supported() {
									terminalPrefs.panel()
								}
							})
						case "tools":
							ui.Show(scope.restoring, func() {
								ui.Column().Role(ui.RoleStatus).Label("正在恢复工作区").Style(style.Gap(12), style.Align(style.Stretch)).Children(func() {
									basenova.Skeleton(220, 20, 6)
									basenova.Card(func() {
										basenova.CardBody(func() {
											basenova.Skeleton(140, 16, 6)
											basenova.Skeleton(0, 14, 6)
										})
									})
								})
							}, func() {
								developmentTools(windowLifetime, tools, shell, scope.project, scope.openDirectory, contentWidth, toolChanges)
							})
						}
					})
				})
			})
		})
		ui.DynamicOn(expandedSidebarWidth, func(drawerWidth float32) {
			mobile.Drawer(drawer, mobile.DrawerOptions{Width: drawerWidth}, func() {
				ui.Column().Label("导航抽屉").OverlayShortcut(shortcut, ui.KeyB, closeDrawer).
					Style(style.Grow(1), style.Width(style.Fill), style.Align(style.Stretch)).Children(func() {
					navigation(page, nil, nil, scope, proxySettings, closeDrawer, openSettings)
				})
			})
		})
	})
}

func navigation(page *ui.Signal[string], expanded func() bool, progress *ui.Animated, scope *workspaceScope, settings *proxySettings, choose, openSettings func()) {
	ctx := ui.Current()
	ui.Column().Role(ui.RoleComplementary).Label("侧栏").
		Style(style.Grow(1), style.Align(style.Stretch), style.Background(basenova.SidebarBackground)).
		Children(func() {
			ui.Column().Style(style.Padding(sidebarOuterPadding), style.Align(style.Stretch)).Children(func() {
				scope.switcher(expanded, progress, false, choose)
			})
			nav := ui.Sidebar(page, func() {
				headingStyle := style.Of(
					basenova.CaptionStyle, style.FontWeight(style.Medium),
					scaledPad(ctx, 4, 8), style.Margin(0, 0, 2, 0),
					style.SingleLine(true), style.NoShrink(true),
				)
				if expanded == nil {
					ui.Text("控制台").Style(headingStyle)
				} else {
					collapsed := func() bool { return !expanded() }
					ui.Text("控制台").AccessHidden(collapsed).Style(
						headingStyle,
						style.Collapse(collapsed),
						ui.Animate(basenova.SidebarCollapseTransition),
						ui.LiveOpacity(progress),
					)
				}
				ui.Column().Style(style.Gap(scaled(ctx, 2)), style.Align(style.Stretch)).Children(func() {
					for _, item := range pages {
						el := ui.SidebarItem(item.id, item.icon, item.label).Label(item.label).Style(
							style.Width(style.Fill), style.MinHeight(scaled(ctx, 32)), style.MinWidth(0),
							style.Radius(8), style.NoShrink(true),
							style.Overflow(style.Clip),
						)
						if expanded != nil {
							el.Tooltip(func() string {
								if expanded() {
									return ""
								}
								return item.label
							}).Style(
								style.Padding(func() style.Edges {
									s := textScale(ctx)
									p := progress.Get()
									// Center ui.SidebarItem's fixed 16px icon inside the 32*s collapsed box.
									collapsedPadX := (sidebarIconBox*s - 16) / 2
									padX := collapsedPadX*(1-p) + (8*s)*p
									return style.Pad(6*s, padX)
								}),
								style.Gap(func() float32 { return 8 * textScale(ctx) * progress.Get() }),
							)
						} else {
							el.Style(scaledPad(ctx, 6, 8), style.Gap(scaled(ctx, 8)))
						}
						if choose != nil {
							el.OnClick(func() {
								page.Set(item.id)
								choose()
							})
						}
					}
				})
			}).Label("应用导航").Style(
				style.Grow(1), style.MinHeight(0), style.Padding(sidebarOuterPadding), style.Gap(0), style.Background(style.Transparent),
			)
			if choose != nil {
				// Keep drawer open while arrow keys browse pages; Enter or Space confirms and closes.
				nav.OnKey(func(k ui.KeyEvent) bool {
					if k.Mods == 0 && (k.Key == ui.KeyEnter || k.Key == ui.KeySpace) {
						choose()
						return true
					}
					return false
				})
			}
			basenova.Separator()
			settings.switcher(expanded, progress, func() bool { return page.Peek() == settingsPage }, choose, openSettings)
		})
}

func header(title func() string, navOpen, compact func() bool, shortcut ui.Modifiers, toggle func(), prefs *Preferences, actions func()) {
	ctx := ui.Current()
	label := func() string {
		if compact() {
			if navOpen() {
				return "关闭侧边栏"
			}
			return "打开侧边栏"
		}
		if navOpen() {
			return "折叠侧边栏"
		}
		return "展开侧边栏"
	}
	tooltip := func() string {
		return label() + " (" + ui.ShortcutText(shortcut, ui.KeyB) + ")"
	}
	ui.Row().Style(style.MinHeight(scaled(ctx, 48)), style.NoShrink(true), style.PaddingX(16), style.Align(style.Center), style.Gap(scaled(ctx, 8))).
		Children(func() {
			basenova.IconButton(label, tooltip, sidebarIcon, basenova.SizeSM, basenova.VariantGhost).
				OnClick(toggle)
			basenova.VDivider(0).Style(style.Height(scaled(ctx, 16)))
			ui.Text(title).Style(basenova.SubTitleStyle, style.SingleLine(true), style.MinWidth(0), style.Shrink(1))
			ui.Spacer()
			actions()
			themeButton(prefs)
		})
}

func themeButton(prefs *Preferences) {
	ctx := ui.Current()
	label := func() string {
		if ctx.Theme().Dark {
			return "切换到浅色主题"
		}
		return "切换到深色主题"
	}
	icon := func() *ui.SVG {
		if ctx.Theme().Dark {
			return sunIcon
		}
		return moonIcon
	}
	basenova.IconButton(label, label, icon, basenova.SizeSM, basenova.VariantGhost).OnClick(func() {
		if ctx.Theme().Dark {
			prefs.Theme = mygo.ThemeLight
		} else {
			prefs.Theme = mygo.ThemeDark
		}
		mygo.Theme.SetSource(prefs.Theme)
		prefs.save()
	})
}
