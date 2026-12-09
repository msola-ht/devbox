package basenova

import (
	"strings"
	"unicode"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TabVariant selects the visual presentation of Tabs.
type TabVariant uint8

const (
	TabVariantPill TabVariant = iota
	TabVariantUnderline
)

// TabItem describes a single tab trigger and optional panel content.
type TabItem struct {
	Label    string
	Icon     *ui.SVG
	Disabled bool
	Panel    func()
}

type tabMatchKey struct{ id *byte }
type segmentedMatchKey struct{ id *byte }

// Tabs renders a Base Nova tab bar (and optional TabPanels when any item sets Panel),
// with a matched-geometry sliding indicator that respects ReduceMotion.
func Tabs(selected *ui.Signal[int], items []TabItem, variant TabVariant) ui.Element {
	listStyle := tabsListPillStyle
	itemStyle := tabPillStyle
	if variant == TabVariantUnderline {
		listStyle = tabsListUnderlineStyle
		itemStyle = tabUnderlineStyle
	}
	matchTransition := &ui.Transition{
		Animation: indicatorMotion,
		Match:     tabMatchKey{id: new(byte)},
	}
	buildList := func(extraStyle ...style.Attr) ui.Element {
		parts := ui.TabsBase(selected)
		list := parts.List.BaseStyle(listStyle)
		if len(extraStyle) > 0 {
			list.Style(extraStyle...)
		}
		return list.Children(func() {
			for i, item := range items {
				idx := i
				isSelected := func() bool { return selected.Get() == idx }
				tab := parts.Tab().Label(item.Label).BaseStyle(itemStyle)
				if item.Disabled {
					tab.Disabled(true)
				}
				tab.Children(func() {
					if variant == TabVariantPill {
						ui.Show(isSelected, func() {
							ui.Box().AccessHidden(true).Style(segmentedPillBgStyle, ui.Animate(matchTransition))
						})
					} else {
						ui.Show(isSelected, func() {
							ui.Box().AccessHidden(true).Style(
								style.Position(style.Absolute), style.Bottom(-1), style.Left(4), style.Right(4),
								style.Height(2), style.Radius(999), style.Background(style.Palette.Accent),
								ui.Animate(matchTransition),
							)
						})
					}
					if item.Icon != nil {
						ui.Icon(item.Icon).AccessHidden(true).Style(
							style.Width(scaled(14)), style.Height(scaled(14)), style.NoShrink(true),
						)
					}
					ui.Text(item.Label).Style(tabTextStyle(), style.SingleLine(true))
				})
			}
		})
	}

	hasPanels := false
	for _, item := range items {
		if item.Panel != nil {
			hasPanels = true
			break
		}
	}
	if !hasPanels {
		return buildList()
	}
	panels := make([]func(), len(items))
	for i, item := range items {
		fn := item.Panel
		if fn == nil {
			fn = func() {}
		}
		panels[i] = fn
	}
	listAlign := style.AlignSelf(style.Start)
	if variant == TabVariantUnderline {
		listAlign = style.AlignSelf(style.Stretch)
	}
	return ui.Column().Style(style.Gap(scaled(12)), style.Align(style.Stretch)).Children(func() {
		buildList(listAlign)
		ui.TabPanels(selected, panels...)
	})
}

// Segmented renders a compact Base Nova segmented control backed by ui.SegmentedBase,
// with a matched-geometry sliding thumb background that respects ReduceMotion.
func Segmented(selected *ui.Signal[int], labels ...string) ui.Element {
	parts := ui.SegmentedBase(selected)
	matchTransition := &ui.Transition{
		Animation: indicatorMotion,
		Match:     segmentedMatchKey{id: new(byte)},
	}
	return parts.Group.BaseStyle(tabsListPillStyle).Children(func() {
		for i, label := range labels {
			idx := i
			isSelected := func() bool { return selected.Get() == idx }
			parts.Segment().Label(label).BaseStyle(tabPillStyle).Children(func() {
				ui.Show(isSelected, func() {
					ui.Box().AccessHidden(true).Style(segmentedPillBgStyle, ui.Animate(matchTransition))
				})
				ui.Text(label).Style(tabTextStyle(), style.SingleLine(true))
			})
		}
	})
}

// Collapsible renders a Base Nova disclosure section with rotating chevron and smooth
// native Collapse + Opacity expand/collapse transitions.
func Collapsible(title string, open *ui.Signal[bool], content func()) ui.Element {
	return ui.Column().Style(style.Align(style.Stretch)).Children(func() {
		parts := ui.CollapsibleBase(open)
		parts.Trigger.Label(title).BaseStyle(collapsibleTriggerStyle).Children(func() {
			ui.Text(title).Style(SmallBodyStyle, style.FontWeight(style.Medium), style.SingleLine(true), style.Grow(1), style.MinWidth(0))
			ui.Icon(IconChevronDown).AccessHidden(true).Style(
				style.Width(scaled(15)), style.Height(scaled(15)), style.NoShrink(true),
				style.TextColor(style.Palette.TextMuted),
				ui.Animate(chevronRotateTransition),
				style.Rotate(func() float32 {
					if open.Get() {
						return 180
					}
					return 0
				}),
			)
		})
		parts.Panel(func(panel ui.Element) {
			panel.Style(
				style.Align(style.Stretch),
				ui.Animate(collapseTransition),
				style.Enter(style.Collapse(true), style.Opacity(0)),
				style.Exit(style.Collapse(true), style.Opacity(0)),
			)
			if content != nil {
				ui.Column().Style(scaledPad(4, 10, 10, 10), style.Gap(scaled(8)), style.Align(style.Stretch)).Children(content)
			}
		})
	})
}

// AccordionItemConfig describes one collapsible item in an Accordion.
type AccordionItemConfig struct {
	Title    string
	Open     *ui.Signal[bool]
	Disabled bool
	Content  func()
}

// Accordion renders a keyboard-navigable stack of collapsible sections backed by ui.AccordionBase.
// When single is true, opening any item automatically closes the other items.
func Accordion(items []AccordionItemConfig, single bool) ui.Element {
	opens := make([]*ui.Signal[bool], len(items))
	for i, item := range items {
		if item.Open != nil {
			opens[i] = item.Open
		} else {
			opens[i] = ui.NewSignal(false)
		}
	}
	if single {
		for i, open := range opens {
			idx := i
			ui.Watch(open.Get, func(next, prev bool) {
				if next && !prev {
					for j, other := range opens {
						if j != idx && other.Peek() {
							other.Set(false)
						}
					}
				}
			})
		}
	}
	acc := ui.AccordionBase()
	return acc.Root.Style(style.Align(style.Stretch)).Children(func() {
		for i, item := range items {
			open := opens[i]
			borderWidth := style.BorderWidth(0, 0, 1, 0)
			if i == len(items)-1 {
				borderWidth = style.BorderWidth(0)
			}
			ui.Column().Style(style.Align(style.Stretch), borderWidth, style.BorderColor(style.Palette.Border)).Children(func() {
				parts := acc.Item(open)
				trigger := parts.Trigger.Label(item.Title).BaseStyle(accordionTriggerStyle)
				if item.Disabled {
					trigger.Disabled(true)
				}
				trigger.Children(func() {
					ui.Text(item.Title).Style(SmallBodyStyle, style.FontWeight(style.Medium), style.SingleLine(true), style.Grow(1), style.MinWidth(0))
					ui.Icon(IconChevronDown).AccessHidden(true).Style(
						style.Width(scaled(15)), style.Height(scaled(15)), style.NoShrink(true),
						style.TextColor(style.Palette.TextMuted),
						ui.Animate(chevronRotateTransition),
						style.Rotate(func() float32 {
							if open.Get() {
								return 180
							}
							return 0
						}),
					)
				})
				parts.Panel(func(panel ui.Element) {
					panel.Style(
						style.Align(style.Stretch),
						ui.Animate(collapseTransition),
						style.Enter(style.Collapse(true), style.Opacity(0)),
						style.Exit(style.Collapse(true), style.Opacity(0)),
					)
					if item.Content != nil {
						ui.Column().Style(scaledPad(0, 6, 12, 6), style.Gap(scaled(8)), style.Align(style.Stretch)).Children(item.Content)
					}
				})
			})
		}
	})
}

// BreadcrumbItem describes one segment in Breadcrumbs.
type BreadcrumbItem struct {
	Label   string
	OnClick func()
}

// Breadcrumbs renders a Base Nova navigation breadcrumb trail with chevron separators.
// Preceding items act as links while the final item renders as the current page.
func Breadcrumbs(items []BreadcrumbItem) ui.Element {
	return ui.Row().Role(ui.RoleNavigation).Label("面包屑导航").
		Style(style.Align(style.Center), style.Wrap(true), style.Gap(scaled(4))).Children(func() {
		for i, item := range items {
			if i > 0 {
				ui.Icon(IconChevronRight).AccessHidden(true).Style(
					style.Width(scaled(13)), style.Height(scaled(13)), style.NoShrink(true),
					style.TextColor(style.Palette.TextMuted),
				)
			}
			isLast := i == len(items)-1
			if isLast || item.OnClick == nil {
				if isLast {
					ui.Text(item.Label).Current(ui.CurrentPage).Style(SmallBodyStyle, style.FontWeight(style.Medium), style.SingleLine(true))
				} else {
					ui.Text(item.Label).Style(SmallBodyStyle, style.SingleLine(true), style.TextColor(style.Palette.TextMuted))
				}
				continue
			}
			ui.ButtonBase().Role(ui.RoleLink).Label(item.Label).
				BaseStyle(
					buttonBaseLayout, style.Padding(2, 4), style.Radius(5),
					style.Background(style.Transparent), style.BorderWidth(0),
					style.Cursor(style.CursorPointer),
					style.TextColor(style.Palette.TextMuted),
					style.Hover(style.TextColor(style.Palette.Text)),
				).OnClick(item.OnClick).Children(func() {
				ui.Text(item.Label).Style(SmallBodyStyle, style.SingleLine(true))
			})
		}
	})
}

// Avatar renders a circular Base Nova avatar showing image when provided, or initials fallback.
func Avatar(name string, image *ui.Bitmap, size ButtonSize) ui.Element {
	dim := float32(36)
	textStyle := SmallBodyStyle
	switch size {
	case SizeSM:
		dim = 28
		textStyle = CaptionStyle
	case SizeXS:
		dim = 24
		textStyle = CaptionStyle
	}
	return ui.Box().Role(ui.RoleImage).Label(name).Style(
		style.Width(scaled(dim)), style.Height(scaled(dim)), style.Radius(999),
		style.Overflow(style.Clip), style.NoShrink(true),
		style.Align(style.Center), style.Justify(style.Center),
		style.Background(mutedSurface), style.BorderWidth(1), style.BorderColor(style.Palette.Border),
	).Children(func() {
		if image != nil {
			ui.Image(image).Fit(ui.Cover).Style(style.Width(style.Fill), style.Height(style.Fill))
			return
		}
		ui.Text(avatarInitials(name)).AccessHidden(true).Style(
			textStyle, style.FontWeight(style.Medium), style.TextColor(style.Palette.Text), style.SingleLine(true),
		)
	})
}

func avatarInitials(name string) string {
	fields := strings.Fields(name)
	if len(fields) == 0 {
		return "?"
	}
	first := firstRune(fields[0])
	if len(fields) == 1 {
		return string(unicode.ToUpper(first))
	}
	last := firstRune(fields[len(fields)-1])
	return string([]rune{unicode.ToUpper(first), unicode.ToUpper(last)})
}

func firstRune(s string) rune {
	for _, r := range s {
		return r
	}
	return '?'
}

// Link renders a Base Nova interactive text link backed by ui.Link.
// Pass an empty url and attach OnClick for in-app actions.
func Link[L ui.StringValue](label L, url string) ui.Element {
	return ui.Link(label, url).BaseStyle(linkBaseStyle)
}

// Meter renders a Base Nova semantic meter bar backed by ui.Meter.
func Meter[V ui.FloatValue](value V, lo, hi float64, levels *ui.MeterLevels) ui.Element {
	return ui.Meter(value, lo, hi, levels).Style(meterBaseStyle)
}

// Separator renders a 1px Base Nova separator adapting to horizontal or vertical parent flow.
func Separator() ui.Element {
	return ui.Divider().Style(style.MinHeight(1), style.MinWidth(1))
}

// Table renders a virtualized Base Nova data table backed by ui.Table, pre-styled with
// Base Nova frame, rounded rows, and neutral selection colors while preserving full TableElement APIs.
func Table[T any, K comparable, V ui.ListValue[T]](items V, key func(T) K, columns []ui.TableColumn, cell func(item T, col int)) *ui.TableElement[T, K] {
	tb := ui.Table(items, key, columns, cell).RoundRows().Style(tableFrameStyle)
	tb.Rows.SelectionColor(style.Palette.SurfaceHover).SelectionTextColor(style.Palette.Text)
	ui.Watch(func() float32 {
		return normalizedTextScale(textScaleSignal.Get())
	}, func(next, prev float32) {
		if next != prev {
			tb.RowHeight(defaultTableRowHeight * next)
		}
	})
	return tb
}

const defaultTableRowHeight = 34

// List renders a virtualized Base Nova list backed by ui.List, pre-styled with
// Base Nova neutral selection colors and row padding while preserving full ListElement APIs.
func List[T any, K comparable, V ui.ListValue[T]](items V, key func(T) K, row func(item T, r ui.ListRow)) *ui.ListElement[T, K] {
	list := ui.List(items, key, row).
		SelectionColor(style.Palette.SurfaceHover).
		SelectionTextColor(style.Palette.Text).
		RowStyle(style.Of(style.Radius(6), style.Padding(6, 8)))
	ui.Watch(func() float32 {
		return normalizedTextScale(textScaleSignal.Get())
	}, func(next, prev float32) {
		if next != prev {
			list.RowHeight(defaultTableRowHeight * next)
		}
	})
	return list
}
