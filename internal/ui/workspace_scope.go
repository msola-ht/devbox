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

func newWorkspaceScope(window *ui.Context, lifetime context.Context, prefs *Preferences) *workspaceScope {
	scope := &workspaceScope{
		window: window, lifetime: lifetime, project: ui.NewSignal(""),
		lastProject:    ui.NewSignal(prefs.Project),
		defaultProject: ui.NewSignal(prefs.DefaultProject),
		busy:           ui.NewSignal(prefs.Project != ""), restoring: ui.NewSignal(prefs.Project != ""),
		prefs: prefs, cancelOpen: func() {},
	}
	ui.Watch(scope.project.Get, func(next, _ string) {
		scope.cancelOpen()
		if next != "" {
			scope.lastProject.Set(next)
		}
	})
	if prefs.Project != "" {
		scope.runRecent(prefs.Project, func(string, error) { scope.restoring.Set(false) })
	}
	return scope
}

func (s *workspaceScope) itemDisplay(path string, defaultPath string) (string, *ui.SVG) {
	if path != "" && path == defaultPath {
		return "默认工作区", homeIcon
	}
	return filepath.Base(path), folderIcon
}

func (s *workspaceScope) label(path string) string {
	label, _ := s.itemDisplay(path, s.defaultProject.Get())
	return label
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
	s.runSelectProject(resolve, finish)
}

func (s *workspaceScope) runSelectProject(resolve func() (string, error), finish func(string, error)) {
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
	if s.busy.Peek() {
		return
	}
	s.busy.Set(true)
	s.runRecent(path, finish)
}

func (s *workspaceScope) runRecent(path string, finish func(string, error)) {
	s.runSelectProject(func() (string, error) {
		return path, s.directory.ValidateDirectory(s.lifetime, path)
	}, func(path string, err error) {
		if err != nil {
			s.removeRecent(path)
			if s.lastProject.Peek() == path {
				s.lastProject.Set("")
			}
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
	_, icon := s.itemDisplay(path, s.defaultProject.Get())
	return icon
}

func (s *workspaceScope) switcher(expanded func() bool, progress *ui.Animated, compactHeader bool, closeDrawer func()) {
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
		defaultPath := s.defaultProject.Peek()
		pinned := current
		if pinned == "" {
			pinned = s.lastProject.Peek()
		}
		selected := func(path string, err error) {
			if err == nil && path != "" {
				closeScope()
			}
		}
		basenova.MenuSectionLabel(menu, "作用范围")
		basenova.MenuChoice(menu, "全局环境", "本机系统环境", globeIcon, current == "", func() {
			if current != "" {
				s.lastProject.Set(current)
				s.prefs.Project = ""
				s.project.Set("")
				s.prefs.save()
			}
			closeScope()
		})
		if pinned != "" {
			itemLabel, itemIcon := s.itemDisplay(pinned, defaultPath)
			basenova.MenuPathChoice(menu, itemLabel, pinned, itemIcon, current == pinned, func() {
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
				itemLabel, itemIcon := s.itemDisplay(path, defaultPath)
				basenova.MenuPathChoice(menu, itemLabel, path, itemIcon, current == path, func() {
					s.selectRecent(path, selected)
				})
			}
		}
		menu.Separator()
		if defaultPath == "" || !slices.Contains(s.prefs.RecentProjects, defaultPath) {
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
		if (expanded == nil || expanded()) && !compactHeader {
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
				ui.Icon(s.scopeIcon).AccessHidden(true).ContentTransition(ui.ContentTransition{}).Style(style.Width(13), style.Height(13), style.NoShrink(true))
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
		Progress:     progress,
		Disabled:     s.busy.Get,
		Busy:         s.busy.Get,
		Icon:         s.scopeIcon,
		IconBoxStyle: style.Of(style.Background(basenova.SidebarPrimary), style.TextColor(basenova.SidebarPrimaryText)),
		SpinnerColor: basenova.SidebarPrimaryText,
		BuildMenu:    buildMenu,
	})
}
