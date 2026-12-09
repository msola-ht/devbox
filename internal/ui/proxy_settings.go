package desktop

import (
	"context"
	"strings"

	"devbox/internal/proxy"
	"heforge-mygoui-shadcn/basenova"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type proxyModeSpec struct {
	mode         proxy.Mode
	label        string
	subtitle     string
	menuIcon     *ui.SVG
	switcherIcon *ui.SVG
}

var proxyModeSpecs = []proxyModeSpec{
	{mode: proxy.ModeSystem, label: "系统代理", subtitle: "跟随系统代理", menuIcon: globeIcon, switcherIcon: networkIcon},
	{mode: proxy.ModeManual, label: "手动代理", subtitle: "", menuIcon: networkIcon, switcherIcon: networkIcon},
	{mode: proxy.ModeDirect, label: "直连", subtitle: "不使用代理", menuIcon: unplugIcon, switcherIcon: unplugIcon},
}

func proxyModeSpecFor(mode proxy.Mode) (proxyModeSpec, bool) {
	for _, spec := range proxyModeSpecs {
		if spec.mode == mode {
			return spec, true
		}
	}
	return proxyModeSpec{mode: mode, label: "代理模式", menuIcon: networkIcon, switcherIcon: networkIcon}, false
}

func proxyLabel(mode proxy.Mode) string {
	spec, _ := proxyModeSpecFor(mode)
	return spec.label
}

type proxySettings struct {
	ctx       *ui.Context
	lifetime  context.Context
	service   *proxy.Service
	saved     *ui.Signal[*proxy.Settings]
	busy      *ui.Signal[bool]
	readError *ui.Signal[string]
}

func newProxySettings(ctx *ui.Context, lifetime context.Context, service *proxy.Service) *proxySettings {
	settings := &proxySettings{
		ctx: ctx, lifetime: lifetime, service: service,
		saved: ui.NewSignal[*proxy.Settings](nil), busy: ui.NewSignal(true), readError: ui.NewSignal(""),
	}
	settings.fetch()
	return settings
}

func (p *proxySettings) load() {
	if p.busy.Peek() {
		return
	}
	p.busy.Set(true)
	p.readError.Set("")
	p.fetch()
}

func (p *proxySettings) fetch() {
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

func (p *proxySettings) switcher(expanded func() bool, progress *ui.Animated, onSettings func() bool, closeDrawer, openSettings func()) {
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
			if saved.Mode == proxy.ModeManual {
				return saved.Manual.Address
			}
			spec, _ := proxyModeSpecFor(saved.Mode)
			return spec.subtitle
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
		if saved := p.saved.Get(); saved != nil {
			spec, _ := proxyModeSpecFor(saved.Mode)
			return spec.switcherIcon
		}
		return networkIcon
	}
	ui.Column().Style(style.Padding(sidebarOuterPadding), style.Align(style.Stretch)).Children(func() {
		basenova.SidebarSwitcher(basenova.SidebarSwitcherConfig{
			Label: func() string { return "网络代理 · " + title() },
			Tooltip: func() string {
				if expanded == nil || expanded() {
					if saved := p.saved.Get(); saved != nil && saved.Mode == proxy.ModeManual && saved.Manual.Address != "" {
						return title() + " · " + saved.Manual.Address
					}
					return ""
				}
				return title() + " · " + subtitle()
			},
			Title:    title,
			Subtitle: subtitle,
			Expanded: expanded,
			Progress: progress,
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
			Placement: ui.Placement{Side: ui.SideTop, Align: style.Start, Offset: 4, EdgeMargin: 8},
			BuildMenu: func(menu *ui.Menu) {
				menuW := popoverMenuBaseWidth(p.ctx, 240, 360)
				menu.MaxWidth(menuW).Style(style.MinWidth(menuW))
				saved := p.saved.Peek()
				hasItems := false
				if saved != nil {
					hasItems = true
					basenova.MenuSectionLabel(menu, "代理模式")
					for _, spec := range proxyModeSpecs {
						onClick := func() {
							if p.busy.Peek() || saved.Mode == spec.mode {
								return
							}
							if closeDrawer != nil {
								closeDrawer()
							}
							msg := "已切换为" + spec.label
							if spec.mode == proxy.ModeManual && saved.Manual.Address != "" {
								msg += "（" + saved.Manual.Address + "）"
							}
							p.write(func() (proxy.Settings, error) { return proxy.SetMode(p.service, spec.mode) }, msg, nil)
						}
						switch spec.mode {
						case proxy.ModeSystem:
							basenova.MenuChoiceDynamic(menu, spec.label, func(highlighted func() bool) {
								systemProxyMenuStatus(p.service, highlighted)
							}, spec.menuIcon, saved.Mode == spec.mode, false, onClick)
						case proxy.ModeManual:
							basenova.MenuPathChoice(menu, spec.label, saved.Manual.Address, spec.menuIcon, saved.Mode == spec.mode, onClick)
						default:
							basenova.MenuChoice(menu, spec.label, "", spec.menuIcon, saved.Mode == spec.mode, onClick)
						}
					}
				} else if p.readError.Peek() != "" {
					hasItems = true
					basenova.MenuAction(menu, "重试读取", basenova.IconRefresh, false, p.load)
				} else {
					hasItems = true
					basenova.MenuSectionLabel(menu, "代理配置无效")
					basenova.MenuAction(menu, "恢复默认设置", basenova.IconRefresh, false, func() {
						if closeDrawer != nil {
							closeDrawer()
						}
						p.write(p.service.Reset, "已恢复默认设置", nil)
					})
				}
				if openSettings != nil && (onSettings == nil || !onSettings()) {
					if hasItems {
						menu.Separator()
					}
					basenova.MenuAction(menu, "代理设置", settingsIcon, false, openSettings)
				}
			},
		})
	})
}

var proxyPresets = []string{"127.0.0.1:7890", "127.0.0.1:7897"}

func isProxyPreset(address string) bool {
	trimmed := strings.TrimSpace(address)
	for _, preset := range proxyPresets {
		if trimmed == preset {
			return true
		}
	}
	return false
}

func (p *proxySettings) panel(contentWidth func() float32) {
	basenova.Card(func() {
		renderBody, renderFooter := p.prepareForm(contentWidth)
		basenova.CardBody(func() {
			basenova.CardHeader("网络代理", "适用于应用内下载与受管工具安装，不修改系统或包管理器全局配置", nil)
			ui.Show(func() bool { return p.saved.Get() == nil }, func() {
				ui.Show(func() bool { return p.readError.Get() != "" }, func() {
					basenova.Alert(basenova.AlertConfig{
						Kind:           basenova.AlertDestructive,
						Message:        p.readError.Get,
						ActionLabel:    "重试",
						ActionDisabled: p.busy.Get,
						OnAction:       p.load,
					})
				}, func() {
					ui.Show(p.busy, func() {
						ui.Column().Role(ui.RoleStatus).Label("正在读取代理设置").Style(style.Gap(10), style.Align(style.Stretch)).Children(func() {
							basenova.Skeleton(88, 16, 6)
							ui.Row().Style(style.Wrap(true), style.Gap(8)).Children(func() {
								basenova.Skeleton(84, 32, 8)
								basenova.Skeleton(84, 32, 8)
								basenova.Skeleton(84, 32, 8)
							})
						})
					}, func() {
						basenova.Alert(basenova.AlertConfig{
							Kind:    basenova.AlertDestructive,
							Title:   func() string { return "代理配置无效" },
							Message: func() string { return "代理配置文件无效或版本不兼容，可恢复默认设置。" },
						})
					})
				})
			})
			ui.Show(func() bool { return p.saved.Get() != nil }, renderBody)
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
		ui.Show(func() bool { return p.saved.Get() != nil }, renderFooter)
	})
}

func (p *proxySettings) prepareForm(contentWidth func() float32) (func(), func()) {
	const customAddressChoice = "__custom__"
	mode := ui.NewSignal(proxy.ModeSystem)
	address := ui.NewSignal("")
	presetChoice := ui.NewSignal(customAddressChoice)
	customAddress := ui.NewSignal(false)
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
	syncPresetChoice := func(addr string, isCustom bool) {
		customAddress.Set(isCustom)
		if isCustom {
			presetChoice.Set(customAddressChoice)
			return
		}
		presetChoice.Set(strings.TrimSpace(addr))
	}
	setDraft := func(saved proxy.Settings, preserveCustom bool) {
		mode.Set(saved.Mode)
		address.Set(saved.Manual.Address)
		isCustom := saved.Manual.Address != "" && !isProxyPreset(saved.Manual.Address)
		if preserveCustom && customAddress.Peek() {
			isCustom = true
		}
		syncPresetChoice(saved.Manual.Address, isCustom)
	}
	draft := func() proxy.Settings {
		return proxy.Settings{Mode: mode.Get(), Manual: proxy.ManualConfig{Address: strings.TrimSpace(address.Get())}}
	}
	isDirty := func() bool {
		saved := p.saved.Get()
		if saved == nil {
			return false
		}
		next := draft()
		return saved.Mode != next.Mode || (next.Mode == proxy.ModeManual && saved.Manual != next.Manual)
	}
	ui.Watch(p.saved.Get, func(saved, previous *proxy.Settings) {
		if saved == nil {
			return
		}
		if previous == nil {
			clearInputFeedback()
			setDraft(*saved, false)
			return
		}
		clearInputFeedback()
		current := draft()
		merged := *saved
		editedAddress := current.Manual != previous.Manual
		keepAddress := editedAddress || previous.Manual == saved.Manual
		if keepAddress {
			merged.Manual.Address = address.Peek()
		}
		if current.Mode != previous.Mode || (current.Mode == proxy.ModeManual && editedAddress) {
			merged.Mode = current.Mode
		}
		setDraft(merged, keepAddress)
	})
	apply := func(saved proxy.Settings) {
		if lifetime.Err() == nil {
			addressError.Set("")
			setDraft(saved, false)
		}
	}
	submitSave := func() {
		if p.busy.Peek() || !isDirty() {
			return
		}
		clearCheck()
		next := draft()
		if next.Mode == proxy.ModeManual {
			if err := proxy.ValidateManualAddress(next.Manual.Address); err != nil {
				syncPresetChoice(next.Manual.Address, true)
				addressError.Set(err.Error())
				return
			}
		}
		addressError.Set("")
		p.write(func() (proxy.Settings, error) { return p.service.Save(next) }, "设置已保存", apply)
	}

	modeOptions := make([]basenova.RadioOption[proxy.Mode], len(proxyModeSpecs))
	for i, spec := range proxyModeSpecs {
		modeOptions[i] = basenova.RadioOption[proxy.Mode]{Value: spec.mode, Label: spec.label}
	}

	presetOptions := make([]basenova.RadioOption[string], 0, len(proxyPresets)+1)
	for _, preset := range proxyPresets {
		presetOptions = append(presetOptions, basenova.RadioOption[string]{Value: preset, Label: preset, Mono: true})
	}
	presetOptions = append(presetOptions, basenova.RadioOption[string]{Value: customAddressChoice, Label: "自定义"})

	renderBody := func() {
		ui.Column().Style(style.Gap(16), style.Align(style.Stretch)).Children(func() {
			ui.Column().Style(style.Gap(8)).Children(func() {
				ui.Text("代理模式").Style(basenova.SectionTitleStyle)
				basenova.RadioGroup(mode, "代理模式", modeOptions, basenova.SizeMD, p.busy.Get, func(proxy.Mode) {
					clearInputFeedback()
				})
			})
			ui.Show(func() bool { return mode.Get() == proxy.ModeManual }, func() {
				ui.Column().Style(style.Gap(10), style.Align(style.Stretch)).Children(func() {
					basenova.Field("代理地址", "", nil, func() {
						basenova.RadioGroup(presetChoice, "代理地址", presetOptions, basenova.SizeSM, p.busy.Get, func(choice string) {
							if choice == customAddressChoice {
								customAddress.Set(true)
							} else {
								customAddress.Set(false)
								address.Set(choice)
							}
							clearInputFeedback()
						})
					})
					ui.Show(customAddress, func() {
						basenova.Field("", "HTTP 与 SOCKS5 使用同一代理地址，暂不支持认证信息", addressError.Get, func() {
							in := basenova.TextInput(address).Placeholder("127.0.0.1:7890").
								OnChange(clearInputFeedback).OnSubmit(submitSave)
							in.Label("代理地址").
								Invalid(func() bool { return addressError.Get() != "" }).
								Disabled(p.busy).
								Style(basenova.MonoStyle, style.Width(style.Fill), style.MaxWidth(scaled(p.ctx, 360)))
						})
					})
				})
			})
			ui.Show(func() bool { return mode.Get() == proxy.ModeSystem }, func() {
				systemProxyStatus(p.service, contentWidth)
			})
		})
	}

	renderFooter := func() {
		saveLabel := func() string {
			if p.busy.Get() {
				return "保存中…"
			}
			return "保存设置"
		}
		basenova.CardFooter(func() {
			ui.Row().Style(style.Gap(8), style.Wrap(true), style.Align(style.Center)).Children(func() {
				basenova.ActionButton(basenova.ActionButtonConfig{
					Text:    saveLabel,
					Size:    basenova.SizeMD,
					Variant: basenova.VariantPrimary,
					Loading: p.busy.Get,
				}).Disabled(func() bool {
					return p.busy.Get() || !isDirty()
				}).OnClick(submitSave)
				ui.Show(checking, func() {
					basenova.ActionButton(basenova.ActionButtonConfig{
						Text:    func() string { return "取消检查" },
						Size:    basenova.SizeMD,
						Variant: basenova.VariantOutline,
						Loading: func() bool { return true },
					}).OnClick(clearCheck)
				}, func() {
					checkLabel := func() string {
						if isDirty() {
							return "测试当前配置"
						}
						return "检查连接"
					}
					basenova.Button(checkLabel, basenova.SizeMD, basenova.VariantOutline).Disabled(p.busy).OnClick(func() {
						clearCheck()
						testingDraft := isDirty()
						next := draft()
						if next.Mode == proxy.ModeManual {
							if err := proxy.ValidateManualAddress(next.Manual.Address); err != nil {
								syncPresetChoice(next.Manual.Address, true)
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
									checkResult.Set("连接检查失败：" + err.Error())
								} else {
									checkFailed.Set(false)
									if testingDraft {
										checkResult.Set("草稿连接测试通过，保存后生效")
									} else {
										checkResult.Set("连接检查通过")
									}
								}
							})
						}()
					})
				})
				ui.Show(isDirty, func() {
					basenova.Button("放弃修改", basenova.SizeMD, basenova.VariantGhost).Disabled(p.busy).OnClick(func() {
						if saved := p.saved.Peek(); saved != nil {
							clearInputFeedback()
							setDraft(*saved, false)
						}
					})
					ui.Text(func() string {
						if saved := p.saved.Get(); saved != nil && saved.Mode != mode.Get() {
							return "当前生效：" + proxyLabel(saved.Mode) + "，修改尚未保存"
						}
						return "修改尚未保存"
					}).Style(basenova.CaptionStyle)
				})
				ui.Show(func() bool { return checkResult.Get() != "" && !checkFailed.Get() }, func() {
					iconSz := scaled(p.ctx, 14)
					ui.Row().Role(ui.RoleStatus).Style(style.Align(style.Center), style.Gap(scaled(p.ctx, 5)), style.MinWidth(0)).Children(func() {
						ui.Icon(basenova.IconCheckCircle).AccessHidden(true).Style(style.Width(iconSz), style.Height(iconSz), style.NoShrink(true), style.TextColor(style.Palette.Success))
						ui.Text(checkResult).Style(basenova.SmallBodyStyle, style.TextColor(style.Palette.Success), style.MinWidth(0), style.Shrink(1))
					})
				})
			})
			ui.Show(func() bool { return checkResult.Get() != "" && checkFailed.Get() }, func() {
				iconSz := scaled(p.ctx, 14)
				ui.Row().Role(ui.RoleAlert).Style(style.Align(style.Start), style.Gap(scaled(p.ctx, 6)), style.MinWidth(0)).Children(func() {
					ui.Icon(basenova.IconAlertCircle).AccessHidden(true).Style(style.Width(iconSz), style.Height(iconSz), style.NoShrink(true), style.MarginTop(scaled(p.ctx, 2)), style.TextColor(style.Palette.Danger))
					ui.Text(checkResult).Style(basenova.SmallBodyStyle, style.TextColor(style.Palette.Danger), style.Grow(1), style.MinWidth(0), style.BreakAll(true))
				})
			})
		})
	}
	return renderBody, renderFooter
}
