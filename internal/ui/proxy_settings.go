package desktop

import (
	"context"
	"strings"

	"devbox/internal/proxy"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var proxyModes = []proxy.Mode{proxy.ModeSystem, proxy.ModeManual, proxy.ModeDirect}
var proxyLabels = []string{"系统代理", "手动代理", "直连"}

type proxySettings struct {
	ctx       *ui.Context
	lifetime  context.Context
	service   *proxy.Service
	saved     *ui.Signal[*proxy.Settings]
	busy      *ui.Signal[bool]
	readError *ui.Signal[string]
}

func newProxySettings(ctx *ui.Context, service *proxy.Service) *proxySettings {
	lifetime, cancel := context.WithCancel(context.Background())
	ui.OnCleanup(cancel)
	settings := &proxySettings{
		ctx: ctx, lifetime: lifetime, service: service,
		saved: ui.NewSignal[*proxy.Settings](nil), busy: ui.NewSignal(false), readError: ui.NewSignal(""),
	}
	settings.load()
	return settings
}

func (p *proxySettings) load() {
	p.busy.Set(true)
	p.readError.Set("")
	go func() {
		saved, err := p.service.Get(p.lifetime)
		if p.lifetime.Err() != nil {
			return
		}
		p.ctx.Post(func() {
			if p.lifetime.Err() != nil {
				return
			}
			p.busy.Set(false)
			if err != nil {
				p.readError.Set(err.Error())
				return
			}
			p.saved.Set(saved)
		})
	}()
}

func (p *proxySettings) write(action func() (proxy.Settings, error), success string, applied func(proxy.Settings)) {
	if p.busy.Peek() {
		return
	}
	p.busy.Set(true)
	go func() {
		saved, err := action()
		if p.lifetime.Err() != nil {
			return
		}
		p.ctx.Post(func() {
			if p.lifetime.Err() != nil {
				return
			}
			p.busy.Set(false)
			if err != nil {
				p.ctx.Toast("代理设置写入失败：" + err.Error())
				return
			}
			p.readError.Set("")
			p.saved.Set(&saved)
			if applied != nil {
				applied(saved)
			}
			p.ctx.Toast(success)
		})
	}()
}

func proxyLabel(mode proxy.Mode) string {
	for i, value := range proxyModes {
		if value == mode {
			return proxyLabels[i]
		}
	}
	return "代理模式"
}

func (p *proxySettings) switcher(expanded func() bool, closeDrawer func()) {
	label := func() string {
		if saved := p.saved.Get(); saved != nil {
			return proxyLabel(saved.Mode)
		}
		return "代理模式"
	}
	ui.Column().Style(style.Padding(8), style.Align(style.Stretch)).Children(func() {
		ui.Button("").Label(label).Tooltip(label).Disabled(func() bool {
			return p.busy.Get() || p.saved.Get() == nil
		}).Style(style.MinHeight(32), style.PaddingX(8), style.Radius(8), style.Justify(style.Start)).
			PopoverMenuButton(func(menu *ui.Menu) {
				menu.MaxWidth(288)
				saved := p.saved.Peek()
				if saved != nil {
					switch saved.Mode {
					case proxy.ModeSystem:
						menu.Item("系统代理状态").Disabled(true).Content(func(ui.MenuItemContent) {
							systemProxyMenuStatus(p.service)
						})
						menu.Separator()
					case proxy.ModeManual:
						menu.Item(saved.Manual.Address).Disabled(true)
						menu.Separator()
					}
				}
				for i, mode := range proxyModes {
					menu.Item(proxyLabels[i]).Checked(saved != nil && saved.Mode == mode).OnClick(func() {
						if p.busy.Peek() || saved == nil || saved.Mode == mode {
							return
						}
						if closeDrawer != nil {
							closeDrawer()
						}
						p.write(func() (proxy.Settings, error) { return proxy.SetMode(p.service, mode) }, "已切换为"+proxyLabel(mode), nil)
					})
				}
			}).Children(func() {
			ui.Icon(proxyIcon).AccessHidden(true).Style(style.Width(16), style.Height(16), style.NoShrink(true))
			ui.Show(expanded, func() { ui.Text(label).Style(style.SingleLine(true)) })
		})
	})
}

func (p *proxySettings) panel() {
	ui.Column().Style(infoPanelStyle).
		Children(func() {
			ui.Text("代理设置").Style(style.FontSize(16), style.FontWeight(style.Semibold))
			ui.Show(func() bool { return p.saved.Get() != nil }, p.form, func() {
				ui.Show(func() bool { return p.readError.Get() != "" }, func() {
					ui.Text(p.readError).Style(style.TextColor(style.Palette.Danger))
					ui.Button("重试").OnClick(p.load)
				}, func() {
					ui.Show(p.busy, func() {
						ui.Text("正在读取代理设置…")
					}, func() {
						ui.Text("代理配置无效。")
						ui.Button("恢复默认设置").OnClick(func() { p.write(p.service.Reset, "已恢复默认设置", nil) })
					})
				})
			})
		})
}

func (p *proxySettings) form() {
	mode := ui.NewSignal(0)
	address := ui.NewSignal("")
	lifetime, cancel := context.WithCancel(p.lifetime)
	ui.OnCleanup(cancel)
	checking := ui.NewSignal(false)
	checkResult := ui.NewSignal("")
	var cancelCheck context.CancelFunc
	clearCheck := func() {
		if cancelCheck != nil {
			cancelCheck()
			cancelCheck = nil
		}
		checking.Set(false)
		checkResult.Set("")
	}
	setDraft := func(saved proxy.Settings) {
		for i, value := range proxyModes {
			if value == saved.Mode {
				mode.Set(i)
				break
			}
		}
		address.Set(saved.Manual.Address)
	}
	draft := func() proxy.Settings {
		return proxy.Settings{Mode: proxyModes[mode.Get()], Manual: proxy.ManualConfig{Address: strings.TrimSpace(address.Get())}}
	}
	setDraft(*p.saved.Peek())
	ui.Watch(p.saved.Get, func(saved, previous *proxy.Settings) {
		if saved == nil || previous == nil {
			return
		}
		clearCheck()
		current := draft()
		merged := *saved
		editedAddress := current.Manual != previous.Manual
		if editedAddress || previous.Manual == saved.Manual {
			merged.Manual.Address = address.Peek()
		}
		if current.Mode != previous.Mode || (current.Mode == proxy.ModeManual && editedAddress) {
			merged.Mode = current.Mode
		}
		setDraft(merged)
	})
	apply := func(saved proxy.Settings) {
		if lifetime.Err() == nil {
			setDraft(saved)
		}
	}
	ui.Text("代理模式").Style(style.FontWeight(style.Medium))
	ui.Segmented(mode, proxyLabels...).Label("代理模式").Disabled(p.busy).OnChange(clearCheck)
	ui.Show(func() bool { return proxyModes[mode.Get()] == proxy.ModeManual }, func() {
		ui.Text("代理地址")
		ui.Row().Style(style.Wrap(true), style.Gap(8)).Children(func() {
			for _, preset := range []string{"127.0.0.1:7890", "127.0.0.1:7897"} {
				ui.Button(preset).Disabled(p.busy).OnClick(func() {
					address.Set(preset)
					clearCheck()
				})
			}
		})
		ui.TextInput(address).Placeholder("127.0.0.1:7890").OnChange(clearCheck).
			Label("代理地址").Disabled(p.busy)
	})
	ui.Show(func() bool { return proxyModes[mode.Get()] == proxy.ModeSystem }, func() {
		systemProxyStatus(p.service)
	})
	ui.Row().Style(style.Gap(8), style.Wrap(true), style.Align(style.Center)).Children(func() {
		ui.PrimaryButton("保存").Disabled(func() bool {
			saved, next := p.saved.Get(), draft()
			return p.busy.Get() || (saved.Mode == next.Mode && (next.Mode != proxy.ModeManual || saved.Manual == next.Manual))
		}).OnClick(func() {
			clearCheck()
			next := draft()
			p.write(func() (proxy.Settings, error) { return p.service.Save(next) }, "设置已保存", apply)
		})
		ui.Button("恢复默认设置").Disabled(p.busy).OnClick(func() {
			clearCheck()
			p.write(p.service.Reset, "已恢复默认设置", apply)
		})
		ui.Show(checking, func() {
			ui.Button("取消检查").OnClick(clearCheck)
		}, func() {
			ui.Button("检查连接").Disabled(p.busy).OnClick(func() {
				clearCheck()
				ctx, stop := context.WithCancel(lifetime)
				cancelCheck = stop
				next := draft()
				checking.Set(true)
				go func() {
					err := p.service.Check(ctx, next)
					if ctx.Err() != nil {
						return
					}
					p.ctx.Post(func() {
						if ctx.Err() != nil {
							return
						}
						clearCheck()
						if err != nil {
							checkResult.Set(err.Error())
						} else {
							checkResult.Set("连接检查通过。")
						}
					})
				}()
			})
		})
	})
	ui.Show(func() bool { return checkResult.Get() != "" }, func() { ui.Text(checkResult) })
}
