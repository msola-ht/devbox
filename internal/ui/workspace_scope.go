package desktop

import (
	"context"
	"path/filepath"
	"slices"

	"devbox/internal/projectdir"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const maxRecentProjects = 5

type workspaceScope struct {
	window         *ui.Context
	lifetime       context.Context
	directory      projectdir.Service
	project        *ui.Signal[string]
	defaultProject *ui.Signal[string]
	busy           *ui.Signal[bool]
	restoring      *ui.Signal[bool]
	prefs          *Preferences
	cancelOpen     context.CancelFunc
}

func newWorkspaceScope(window *ui.Context, prefs *Preferences) *workspaceScope {
	lifetime, cancel := context.WithCancel(context.Background())
	ui.OnCleanup(cancel)
	scope := &workspaceScope{
		window: window, lifetime: lifetime, project: ui.NewSignal(""),
		defaultProject: ui.NewSignal(prefs.DefaultProject),
		busy:           ui.NewSignal(false), restoring: ui.NewSignal(prefs.Project != ""),
		prefs: prefs, cancelOpen: func() {},
	}
	ui.Watch(scope.project.Get, func(string, string) { scope.cancelOpen() })
	if prefs.Project != "" {
		scope.selectRecent(prefs.Project, func(string, error) { scope.restoring.Set(false) })
	}
	return scope
}

func (s *workspaceScope) label(path string) string {
	if path != "" && path == s.defaultProject.Get() {
		return "默认工作区"
	}
	return filepath.Base(path)
}

func (s *workspaceScope) choose() (string, error) {
	path, err := s.directory.SelectDirectory()
	if err == nil && path != "" {
		err = s.directory.ValidateDirectory(s.lifetime, path)
	}
	return path, err
}

func (s *workspaceScope) openDirectory(path string) {
	s.cancelOpen()
	ctx, cancel := context.WithCancel(s.lifetime)
	s.cancelOpen = cancel
	go func() {
		err := s.directory.OpenDirectory(ctx, path)
		s.window.Post(func() {
			defer cancel()
			if err != nil && ctx.Err() == nil {
				s.window.Toast(err.Error())
			}
		})
	}()
}

func (s *workspaceScope) selectProject(resolve func() (string, error), finish func(string, error)) {
	if s.busy.Peek() {
		return
	}
	s.busy.Set(true)
	go func() {
		path, err := resolve()
		s.window.Post(func() {
			if s.lifetime.Err() != nil {
				return
			}
			s.busy.Set(false)
			if err == nil && path != "" {
				s.removeRecent(path)
				recent := append([]string{path}, s.prefs.RecentProjects...)
				s.prefs.RecentProjects = recent[:min(maxRecentProjects, len(recent))]
				s.prefs.Project = path
				s.project.Set(path)
			} else if err != nil {
				s.window.Toast("无法使用工作区：" + err.Error())
			}
			if finish != nil {
				finish(path, err)
			}
			if err == nil && path != "" {
				s.prefs.save()
			}
		})
	}()
}

func (s *workspaceScope) removeRecent(path string) {
	s.prefs.RecentProjects = slices.DeleteFunc(s.prefs.RecentProjects, func(item string) bool { return item == path })
}

func (s *workspaceScope) selectRecent(path string, finish func(string, error)) {
	s.selectProject(func() (string, error) {
		return path, s.directory.ValidateDirectory(s.lifetime, path)
	}, func(path string, err error) {
		if err != nil {
			s.removeRecent(path)
			if s.prefs.Project == path {
				s.prefs.Project = ""
				s.project.Set("")
			}
			s.prefs.save()
		}
		if finish != nil {
			finish(path, err)
		}
	})
}

func (s *workspaceScope) scopeIcon() *ui.SVG {
	path := s.project.Get()
	if path == "" {
		return globeIcon
	}
	if path == s.defaultProject.Get() {
		return homeIcon
	}
	return folderIcon
}

func (s *workspaceScope) switcher(expanded func() bool, compactHeader bool, closeDrawer func()) {
	title := func() string {
		if s.busy.Get() {
			return "正在处理工作区…"
		}
		if s.project.Get() != "" {
			return "工作区"
		}
		return "全局环境"
	}
	subtitle := func() string {
		if s.busy.Get() {
			return "请稍候"
		}
		if path := s.project.Get(); path != "" {
			return s.label(path)
		}
		return "本机系统环境"
	}
	compactLabel := func() string {
		if s.busy.Get() {
			return "处理中…"
		}
		if path := s.project.Get(); path != "" {
			return s.label(path)
		}
		return "全局环境"
	}
	closeScope := func() {
		if closeDrawer != nil {
			closeDrawer()
		}
	}
	buildMenu := func(menu *ui.Menu) {
		menu.MaxWidth(288)
		current := s.project.Peek()
		selected := func(path string, err error) {
			if err == nil && path != "" {
				closeScope()
			}
		}
		menu.Item("全局环境").Radio(current == "").OnClick(func() {
			s.prefs.Project = ""
			s.project.Set("")
			s.prefs.save()
			closeScope()
		})
		for _, path := range s.prefs.RecentProjects {
			itemLabel := filepath.Base(path)
			if path == s.prefs.DefaultProject {
				itemLabel = "默认工作区"
			}
			menu.Item(itemLabel).Subtitle(path).Radio(current == path).OnClick(func() {
				s.selectRecent(path, selected)
			})
		}
		menu.Separator()
		if !slices.Contains(s.prefs.RecentProjects, s.prefs.DefaultProject) {
			menu.Item("使用默认工作区").OnClick(func() {
				s.selectProject(func() (string, error) {
					return s.directory.EnsureDefaultDirectory(s.lifetime)
				}, func(path string, err error) {
					if err == nil && path != "" {
						s.prefs.DefaultProject = path
						s.defaultProject.Set(path)
					}
					selected(path, err)
				})
			})
		}
		menu.Item("选择工作区目录…").OnClick(func() { s.selectProject(s.choose, selected) })
		if current != "" {
			menu.Separator()
			menu.Item("复制工作区路径").OnClick(func() {
				copyText(s.window, current)
				closeScope()
			})
			menu.Item("在文件管理器中打开").OnClick(func() {
				closeScope()
				s.openDirectory(current)
			})
		}
	}
	tooltip := func() string {
		if path := s.project.Get(); path != "" {
			return path
		}
		return title()
	}

	if compactHeader {
		ui.ButtonBase().Label(func() string { return "作用范围 · " + compactLabel() }).
			Tooltip(tooltip).Disabled(s.busy).
			Style(btnSm, btnOutline, style.MaxWidth(176), style.MinWidth(0)).
			PopoverMenuButton(buildMenu, popoverMenuOpts).Children(func() {
			ui.Show(s.busy, func() {
				ui.Spinner().AccessHidden(true).Style(style.Width(14), style.Height(14), style.NoShrink(true))
			}, func() {
				ui.Icon(s.scopeIcon).AccessHidden(true).Style(style.Width(14), style.Height(14), style.NoShrink(true))
			})
			ui.Text(compactLabel).Style(style.SingleLine(true), style.MinWidth(0), style.Shrink(1))
			ui.Icon(chevronsUpDownIcon).AccessHidden(true).Style(style.Width(13), style.Height(13), style.NoShrink(true), style.TextColor(style.Palette.TextMuted))
		})
		return
	}

	ui.ButtonBase().Label(func() string { return "作用范围 · " + compactLabel() }).
		Tooltip(tooltip).Disabled(s.busy).
		Style(
			style.Radius(8), style.Background(style.Transparent), style.BorderWidth(0),
			style.Cursor(style.CursorPointer),
			style.Hover(style.Background(navHighlight)),
			style.Pressed(style.Background(navHighlightPressed)),
			style.Dynamic(func() style.Attr {
				if expanded() {
					return style.Of(style.Width(style.Fill), style.MinHeight(48), style.Padding(6, 8), style.Gap(8), style.Justify(style.Start))
				}
				return style.Of(style.Width(32), style.Height(32), style.Padding(0), style.Justify(style.Center), style.AlignSelf(style.Center))
			}),
		).PopoverMenuButton(buildMenu, popoverMenuOpts).Children(func() {
		ui.Box().AccessHidden(true).Style(
			style.Width(32), style.Height(32), style.Radius(8), style.NoShrink(true),
			style.Align(style.Center), style.Justify(style.Center),
			style.Background(sidebarPrimary), style.TextColor(sidebarPrimaryText),
		).Children(func() {
			ui.Show(s.busy, func() {
				ui.Spinner().AccessHidden(true).Style(style.Width(16), style.Height(16), style.TextColor(sidebarPrimaryText))
			}, func() {
				ui.Icon(s.scopeIcon).AccessHidden(true).Style(style.Width(16), style.Height(16))
			})
		})
		ui.Show(expanded, func() {
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(1)).Children(func() {
				ui.Text(title).Style(style.FontWeight(style.Medium), style.SingleLine(true))
				ui.Text(subtitle).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
			})
			ui.Icon(chevronsUpDownIcon).AccessHidden(true).Style(style.Width(14), style.Height(14), style.NoShrink(true), style.TextColor(style.Palette.TextMuted))
		})
	})
}
