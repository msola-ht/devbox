package desktop

import (
	"context"
	"path/filepath"
	"slices"

	"devbox/internal/projectdir"
	"devbox/internal/ui/basenova"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const maxRecentProjects = 5

type workspaceScope struct {
	window         *ui.Context
	lifetime       context.Context
	directory      projectdir.Service
	project        *ui.Signal[string]
	lastProject    *ui.Signal[string]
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
		lastProject:    ui.NewSignal(prefs.Project),
		defaultProject: ui.NewSignal(prefs.DefaultProject),
		busy:           ui.NewSignal(false), restoring: ui.NewSignal(prefs.Project != ""),
		prefs: prefs, cancelOpen: func() {},
	}
	ui.Watch(scope.project.Get, func(next, _ string) {
		scope.cancelOpen()
		if next != "" {
			scope.lastProject.Set(next)
		}
	})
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
				toastError(s.window, err.Error())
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
				toastError(s.window, "无法使用工作区："+err.Error())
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
		if s.project.Get() != "" {
			return "工作区"
		}
		return "全局环境"
	}
	subtitle := func() string {
		if s.busy.Get() {
			return "正在处理…"
		}
		if path := s.project.Get(); path != "" {
			return s.label(path)
		}
		return "本机系统环境"
	}
	compactLabel := func() string {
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
		menu.MaxWidth(240).Style(style.MinWidth(240))
		current := s.project.Peek()
		pinned := current
		if pinned == "" {
			pinned = s.lastProject.Peek()
		}
		selected := func(path string, err error) {
			if err == nil && path != "" {
				closeScope()
			}
		}
		sectionTitle := "作用范围"
		if s.busy.Peek() {
			sectionTitle = "作用范围 · 处理中…"
		}
		basenova.MenuSectionLabel(menu, sectionTitle)
		basenova.MenuChoice(menu, "全局环境", "本机系统环境", globeIcon, current == "", func() {
			if current != "" {
				s.lastProject.Set(current)
			}
			s.prefs.Project = ""
			s.project.Set("")
			s.prefs.save()
			closeScope()
		})
		if pinned != "" {
			itemLabel := filepath.Base(pinned)
			itemIcon := folderIcon
			if pinned == s.prefs.DefaultProject {
				itemLabel = "默认工作区"
				itemIcon = homeIcon
			}
			basenova.MenuChoice(menu, itemLabel, pinned, itemIcon, current == pinned, func() {
				s.selectRecent(pinned, selected)
			})
		}
		recentOthers := make([]string, 0, len(s.prefs.RecentProjects))
		for _, path := range s.prefs.RecentProjects {
			if path != pinned {
				recentOthers = append(recentOthers, path)
			}
		}
		if len(recentOthers) > 0 {
			menu.Separator()
			basenova.MenuSectionLabel(menu, "最近目录")
			for _, path := range recentOthers {
				itemLabel := filepath.Base(path)
				itemIcon := folderIcon
				if path == s.prefs.DefaultProject {
					itemLabel = "默认工作区"
					itemIcon = homeIcon
				}
				basenova.MenuChoice(menu, itemLabel, path, itemIcon, current == path, func() {
					s.selectRecent(path, selected)
				})
			}
		}
		menu.Separator()
		if !slices.Contains(s.prefs.RecentProjects, s.prefs.DefaultProject) {
			basenova.MenuAction(menu, "使用默认工作区", homeIcon, false, func() {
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
		basenova.MenuAction(menu, "选择工作区目录…", folderIcon, false, func() { s.selectProject(s.choose, selected) })
		if current != "" {
			menu.Separator()
			basenova.MenuAction(menu, "复制工作区路径", basenova.IconCopy, false, func() {
				basenova.CopyText(s.window, current)
				closeScope()
			})
			basenova.MenuAction(menu, "在文件管理器中打开", folderOpenIcon, false, func() {
				closeScope()
				s.openDirectory(current)
			})
		}
	}
	tooltip := func() string {
		if path := s.project.Get(); path != "" {
			return path
		}
		if expanded() && !compactHeader {
			return ""
		}
		return title()
	}

	if compactHeader {
		ui.ButtonBase().Label(func() string { return "作用范围 · " + compactLabel() }).
			Tooltip(tooltip).Disabled(s.busy).
			BaseStyle(basenova.ButtonStyle(basenova.SizeSM, basenova.VariantOutline)).
			Style(style.MaxWidth(176), style.MinWidth(0)).
			PopoverMenuButton(buildMenu, basenova.PopoverMenuOptions()).Children(func() {
			ui.Show(s.busy, func() {
				ui.Spinner().AccessHidden(true).Style(style.Width(13), style.Height(13), style.NoShrink(true))
			}, func() {
				ui.Icon(s.scopeIcon).AccessHidden(true).Style(style.Width(13), style.Height(13), style.NoShrink(true))
			})
			ui.Text(compactLabel).Style(style.SingleLine(true), style.MinWidth(0), style.Shrink(1))
			ui.Icon(basenova.IconChevronsUpDown).AccessHidden(true).Style(style.Width(13), style.Height(13), style.NoShrink(true), style.TextColor(style.Palette.TextMuted))
		})
		return
	}

	basenova.SidebarSwitcher(basenova.SidebarSwitcherConfig{
		Label:        func() string { return "作用范围 · " + compactLabel() },
		Tooltip:      tooltip,
		Title:        title,
		Subtitle:     subtitle,
		Expanded:     expanded,
		Disabled:     s.busy.Get,
		Busy:         s.busy.Get,
		Icon:         s.scopeIcon,
		IconBoxStyle: style.Of(style.Background(basenova.SidebarPrimary), style.TextColor(basenova.SidebarPrimaryText)),
		SpinnerColor: basenova.SidebarPrimaryText,
		BuildMenu:    buildMenu,
	})
}
