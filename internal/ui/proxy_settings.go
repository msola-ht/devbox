package desktop

import (
	"context"
	"strings"

	"devbox/internal/proxy"
	"devbox/internal/ui/basenova"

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
				toastError(p.ctx, "代理设置写入失败："+err.Error())
				return
			}
			p.readError.Set("")
			p.saved.Set(&saved)
			if applied != nil {
				applied(saved)
			}
			p.ctx.AddToast(ui.Toast{Title: success, Type: "success"})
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

func (p *proxySettings) switcher(expanded func() bool, closeDrawer, openSettings func()) {
	title := func() string {
		if p.busy.Get() && p.saved.Get() == nil {
			return "代理设置"
		}
		if saved := p.saved.Get(); saved != nil {
			return proxyLabel(saved.Mode)
		}
		return "代理异常"
	}
	subtitle := func() string {
		if p.busy.Get() {
			return "正在同步…"
		}
		if saved := p.saved.Get(); saved != nil {
			switch saved.Mode {
			case proxy.ModeSystem:
				return "跟随系统代理"
			case proxy.ModeManual:
				return saved.Manual.Address
			case proxy.ModeDirect:
				return "不使用代理"
			}
		}
		if p.readError.Get() != "" {
			return "读取失败"
		}
		return "配置无效"
	}
	hasIssue := func() bool { return !p.busy.Get() && p.saved.Get() == nil }
	modeIcon := func() *ui.SVG {
		if hasIssue() {
			return basenova.IconAlertCircle
		}
		if saved := p.saved.Get(); saved != nil && saved.Mode == proxy.ModeDirect {
			return unplugIcon
		}
		return networkIcon
	}
	ui.Column().Style(style.Padding(8), style.Align(style.Stretch)).Children(func() {
		basenova.SidebarSwitcher(basenova.SidebarSwitcherConfig{
			Label:    func() string { return "网络代理 · " + title() },
			Tooltip:  func() string { return title() + " · " + subtitle() },
			Title:    title,
			Subtitle: subtitle,
			Expanded: expanded,
			Disabled: p.busy.Get,
			Busy:     p.busy.Get,
			Icon:     modeIcon,
			IconBoxStyle: style.Of(
				style.BorderWidth(1),
				style.Dynamic(func() style.Attr {
					if hasIssue() {
						return style.Of(
							style.Background(basenova.DestructiveSurface), style.BorderColor(style.Palette.Danger),
							style.TextColor(style.Palette.Danger),
						)
					}
					return style.Of(
						style.Background(basenova.SidebarBackground), style.BorderColor(style.Palette.Border),
						style.TextColor(style.Palette.Text),
					)
				}),
			),
			BuildMenu: func(menu *ui.Menu) {
				menu.MaxWidth(288)
				saved := p.saved.Peek()
				hasItems := false
				if saved != nil {
					hasItems = true
					switch saved.Mode {
					case proxy.ModeSystem:
						menu.Item("系统代理状态").Disabled(true).Content(func(ui.MenuItemContent) {
							systemProxyMenuStatus(p.service)
						})
						menu.Separator()
					case proxy.ModeManual:
						menu.Item(saved.Manual.Address).Disabled(true).Content(func(ui.MenuItemContent) {
							ui.Text(saved.Manual.Address).Style(basenova.SmallMonoStyle, style.TextColor(style.Palette.TextMuted), style.BreakAll(true))
						})
						menu.Separator()
					}
					basenova.MenuSectionLabel(menu, "代理模式")
					modeIcons := []*ui.SVG{globeIcon, networkIcon, unplugIcon}
					for i, mode := range proxyModes {
						menu.Item(proxyLabels[i]).Icon(basenova.MenuIcon(modeIcons[i])).Radio(saved.Mode == mode).OnClick(func() {
							if p.busy.Peek() || saved.Mode == mode {
								return
							}
							if closeDrawer != nil {
								closeDrawer()
							}
							p.write(func() (proxy.Settings, error) { return proxy.SetMode(p.service, mode) }, "已切换为"+proxyLabel(mode), nil)
						})
					}
				} else if p.readError.Peek() != "" {
					hasItems = true
					menu.Item("重试读取").Icon(basenova.MenuIcon(basenova.IconRefresh)).OnClick(p.load)
				}
				if openSettings != nil {
					if hasItems {
						menu.Separator()
					}
					menu.Item("代理设置").Icon(basenova.MenuIcon(settingsIcon)).OnClick(openSettings)
				}
			},
		})
	})
}

func (p *proxySettings) panel(contentWidth func() float32) {
	basenova.Card(func() {
		basenova.CardBody(func() {
			basenova.CardHeader("网络代理", "适用于应用内下载与受管工具安装，不修改系统或包管理器全局配置", nil)
			ui.Show(func() bool { return p.saved.Get() == nil }, func() {
				ui.Show(func() bool { return p.readError.Get() != "" }, func() {
					basenova.Alert(basenova.AlertDestructive, p.readError.Get, "重试", p.load)
				}, func() {
					ui.Show(p.busy, func() {
						ui.Column().Role(ui.RoleStatus).Label("正在读取代理设置").Style(style.Gap(10), style.Align(style.Stretch)).Children(func() {
							basenova.Skeleton(88, 16, 6)
							ui.Row().Style(style.Gap(8)).Children(func() {
								basenova.Skeleton(84, 32, 8)
								basenova.Skeleton(84, 32, 8)
								basenova.Skeleton(84, 32, 8)
							})
						})
					}, func() {
						basenova.AlertWithTitle(
							basenova.AlertDestructive,
							func() string { return "代理配置无效" },
							func() string { return "代理配置文件无效或版本不兼容，可恢复默认设置。" },
							"", nil,
						)
					})
				})
			})
		})
		ui.Show(func() bool { return p.saved.Get() == nil && !p.busy.Get() && p.readError.Get() == "" }, func() {
			basenova.CardFooter(func() {
				ui.Row().Style(style.Wrap(true), style.Gap(8), style.Align(style.Center)).Children(func() {
					basenova.Button("重试", basenova.SizeMD, basenova.VariantOutline).OnClick(p.load)
					basenova.Button("恢复默认设置", basenova.SizeMD, basenova.VariantDestructive).OnClick(func() {
						p.write(p.service.Reset, "已恢复默认设置", nil)
					})
				})
			})
		})
		ui.Show(func() bool { return p.saved.Get() != nil }, func() {
			p.form(contentWidth)
		})
	})
}

func (p *proxySettings) form(contentWidth func() float32) {
	mode := ui.NewSignal(0)
	address := ui.NewSignal("")
	lifetime, cancel := context.WithCancel(p.lifetime)
	ui.OnCleanup(cancel)
	checking := ui.NewSignal(false)
	checkResult := ui.NewSignal("")
	checkFailed := ui.NewSignal(false)
	addressError := ui.NewSignal("")
	var cancelCheck context.CancelFunc
	clearCheck := func() {
		if cancelCheck != nil {
			cancelCheck()
			cancelCheck = nil
		}
		checking.Set(false)
		checkResult.Set("")
		checkFailed.Set(false)
	}
	clearInputFeedback := func() {
		addressError.Set("")
		clearCheck()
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
	isDirty := func() bool {
		saved := p.saved.Get()
		if saved == nil {
			return false
		}
		next := draft()
		return saved.Mode != next.Mode || (next.Mode == proxy.ModeManual && saved.Manual != next.Manual)
	}
	setDraft(*p.saved.Peek())
	ui.Watch(p.saved.Get, func(saved, previous *proxy.Settings) {
		if saved == nil || previous == nil {
			return
		}
		clearInputFeedback()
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
			addressError.Set("")
			setDraft(saved)
		}
	}

	ui.Column().Style(style.Padding(0, 16, 16, 16), style.Gap(16), style.Align(style.Stretch)).Children(func() {
		ui.Column().Style(style.Gap(8)).Children(func() {
			ui.Text("代理模式").Style(basenova.SectionTitleStyle)
			basenova.Segmented(mode, "代理模式", proxyLabels, p.busy.Get, clearInputFeedback)
		})
		ui.Show(func() bool { return proxyModes[mode.Get()] == proxy.ModeManual }, func() {
			ui.Column().Style(style.Gap(10), style.Align(style.Stretch)).Children(func() {
				ui.Column().Style(style.Gap(6)).Children(func() {
					ui.Text("常用地址").Style(basenova.FieldLabelStyle)
					ui.Row().Style(style.Wrap(true), style.Gap(8)).Children(func() {
						for _, preset := range []string{"127.0.0.1:7890", "127.0.0.1:7897"} {
							ui.ButtonBase().Label(preset).
								Checked(func() bool { return strings.TrimSpace(address.Get()) == preset }).
								Disabled(p.busy).
								BaseStyle(basenova.ChoiceStyle(basenova.SizeSM)).
								Style(basenova.MonoStyle).
								OnClick(func() {
									address.Set(preset)
									clearInputFeedback()
								}).Children(func() {
								ui.Text(preset).Style(style.SingleLine(true))
							})
						}
					})
				})
				basenova.Field("代理地址", "HTTP 与 SOCKS5 使用同一代理地址，暂不支持认证信息", addressError.Get, func() {
					basenova.TextInput(address).Placeholder("127.0.0.1:7890").Label("代理地址").OnChange(clearInputFeedback).
						Invalid(func() bool { return addressError.Get() != "" }).
						Disabled(p.busy).Style(basenova.MonoStyle, style.Width(style.Fill), style.MaxWidth(360))
				})
			})
		})
		ui.Show(func() bool { return proxyModes[mode.Get()] == proxy.ModeSystem }, func() {
			systemProxyStatus(p.service, contentWidth)
		})
	})

	basenova.CardFooter(func() {
		ui.Row().Style(style.Gap(8), style.Wrap(true), style.Align(style.Center)).Children(func() {
			basenova.Button("保存设置", basenova.SizeMD, basenova.VariantPrimary).Disabled(func() bool {
				return p.busy.Get() || !isDirty()
			}).OnClick(func() {
				clearCheck()
				next := draft()
				if next.Mode == proxy.ModeManual {
					if err := proxy.ValidateManualAddress(next.Manual.Address); err != nil {
						addressError.Set(err.Error())
						return
					}
				}
				addressError.Set("")
				p.write(func() (proxy.Settings, error) { return p.service.Save(next) }, "设置已保存", apply)
			})
			ui.Show(checking, func() {
				basenova.Button("取消检查", basenova.SizeMD, basenova.VariantOutline).OnClick(clearCheck)
			}, func() {
				basenova.Button("检查连接", basenova.SizeMD, basenova.VariantOutline).Disabled(p.busy).OnClick(func() {
					clearCheck()
					next := draft()
					if next.Mode == proxy.ModeManual {
						if err := proxy.ValidateManualAddress(next.Manual.Address); err != nil {
							addressError.Set(err.Error())
							return
						}
					}
					addressError.Set("")
					ctx, stop := context.WithCancel(lifetime)
					cancelCheck = stop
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
								checkFailed.Set(true)
								checkResult.Set(err.Error())
							} else {
								checkFailed.Set(false)
								checkResult.Set("连接检查通过。")
							}
						})
					}()
				})
			})
			basenova.Button("恢复默认设置", basenova.SizeMD, basenova.VariantGhost).Disabled(p.busy).OnClick(func() {
				clearInputFeedback()
				p.write(p.service.Reset, "已恢复默认设置", apply)
			})
			ui.Show(isDirty, func() {
				ui.Text("修改尚未保存").Style(basenova.CaptionStyle)
			})
		})
		ui.Show(func() bool { return checkResult.Get() != "" }, func() {
			ui.Show(checkFailed, func() {
				basenova.AlertWithTitle(basenova.AlertDestructive, func() string { return "连接检查失败" }, checkResult.Get, "", nil)
			}, func() {
				basenova.Alert(basenova.AlertSuccess, checkResult.Get, "", nil)
			})
		})
	})
}
