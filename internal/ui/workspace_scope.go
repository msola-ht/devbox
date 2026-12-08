package desktop

import (
	"context"
	"path/filepath"
	"slices"

	"devbox/internal/projectdir"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type workspaceScope struct {
	window         *ui.Context
	lifetime       context.Context
	directory      projectdir.Service
	project        *ui.Signal[string]
	busy           *ui.Signal[bool]
	recent         []string
	defaultProject *ui.Signal[string]
	cancelOpen     context.CancelFunc
}

func newWorkspaceScope(window *ui.Context) *workspaceScope {
	lifetime, cancel := context.WithCancel(context.Background())
	ui.OnCleanup(cancel)
	scope := &workspaceScope{
		window: window, lifetime: lifetime, project: ui.NewSignal(""),
		busy: ui.NewSignal(false), defaultProject: ui.NewSignal(""), cancelOpen: func() {},
	}
	ui.Watch(scope.project.Get, func(string, string) { scope.cancelOpen() })
	return scope
}

func (s *workspaceScope) label(path string) string {
	if path == s.defaultProject.Get() {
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
				s.recent = slices.DeleteFunc(s.recent, func(item string) bool { return item == path })
				s.recent = append([]string{path}, s.recent...)
				s.recent = s.recent[:min(5, len(s.recent))]
				s.project.Set(path)
			} else if err != nil {
				s.window.Toast("无法使用工作区：" + err.Error())
			}
			finish(path, err)
		})
	}()
}

func (s *workspaceScope) switcher(expanded func() bool, closeDrawer func()) {
	label := func() string {
		if s.busy.Get() {
			return "正在处理工作区…"
		}
		if project := s.project.Get(); project != "" {
			return s.label(project)
		}
		return "全局环境"
	}
	closeScope := func() {
		if closeDrawer != nil {
			closeDrawer()
		}
	}
	ui.Button("").Label(func() string { return "作用范围 · " + label() }).
		Tooltip(func() string {
			if path := s.project.Get(); path != "" {
				return path
			}
			return label()
		}).Disabled(s.busy).
		Style(style.MinHeight(32), style.MinWidth(32), style.PaddingX(8), style.Radius(8), style.Justify(style.Start)).
		PopoverMenuButton(func(menu *ui.Menu) {
			menu.MaxWidth(288)
			current := s.project.Peek()
			selected := func(path string, err error) {
				if err == nil && path != "" {
					closeScope()
				}
			}
			menu.Item("全局环境").Radio(current == "").OnClick(func() {
				s.project.Set("")
				closeScope()
			})
			for _, path := range s.recent {
				menu.Item(s.label(path)).Subtitle(path).Radio(current == path).OnClick(func() {
					s.selectProject(func() (string, error) {
						return path, s.directory.ValidateDirectory(s.lifetime, path)
					}, func(path string, err error) {
						if err != nil {
							s.recent = slices.DeleteFunc(s.recent, func(item string) bool { return item == path })
							if s.project.Peek() == path {
								s.project.Set("")
							}
						}
						selected(path, err)
					})
				})
			}
			menu.Separator()
			if !slices.Contains(s.recent, s.defaultProject.Peek()) {
				menu.Item("使用默认工作区").OnClick(func() {
					s.selectProject(func() (string, error) {
						return s.directory.EnsureDefaultDirectory(s.lifetime)
					}, func(path string, err error) {
						if err == nil {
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
		}).Children(func() {
		ui.Icon(func() *ui.SVG {
			if s.project.Get() != "" {
				return folderIcon
			}
			return proxyIcon
		}).AccessHidden(true).Style(style.Width(16), style.Height(16), style.NoShrink(true))
		ui.Show(expanded, func() { ui.Text(label).Style(style.SingleLine(true)) })
	})
}
