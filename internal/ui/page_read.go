package desktop

import (
	"context"

	"heforge-mygoui-shadcn/basenova"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type readResult[T any] struct {
	sequence int
	value    T
	err      error
}

type readRequest struct {
	sequence int
	force    bool
}

// pageRead keeps the last successful display value while MyGo owns the request.
func pageRead[T any](read func(context.Context, bool) (T, error), equal ...func(a, b *T) bool) (
	value *ui.Signal[*T], failure *ui.Signal[string], busy func() bool, reload func(bool),
) {
	request := ui.NewSignal(readRequest{})
	result := ui.NewAsync(request.Get, func(ctx context.Context, next readRequest) (*readResult[T], error) {
		value, err := read(ctx, next.force)
		return &readResult[T]{sequence: next.sequence, value: value, err: err}, nil
	})
	if len(equal) > 0 && equal[0] != nil {
		value = ui.NewSignalFunc[*T](nil, equal[0])
	} else {
		value = ui.NewSignal[*T](nil)
	}
	failure = ui.NewSignal("")
	pending := ui.NewSignal(true)
	ui.Watch(result.Get, func(next, _ *readResult[T]) {
		if next.err == nil {
			value.Set(&next.value)
			failure.Set("")
		} else {
			failure.Set(next.err.Error())
		}
		if next.sequence == request.Peek().sequence {
			pending.Set(false)
		}
	})
	busy = pending.Get
	reload = func(force bool) {
		pending.Set(true)
		request.Set(readRequest{sequence: request.Peek().sequence + 1, force: force})
	}
	return
}

func refreshOnFocus(refresh func()) {
	first := true
	ui.Watch(ui.Current().WindowActive().Get, func(active, _ bool) {
		if first {
			first = false
			return
		}
		if active {
			refresh()
		}
	})
}

func readFeedback(title string, failure *ui.Signal[string], busy, hasValue func() bool, retry func(), customSkeleton ...func()) {
	ui.Show(func() bool { return busy() && !hasValue() }, func() {
		ui.Column().Role(ui.RoleStatus).Label("正在读取" + title).Style(style.Gap(8), style.Align(style.Stretch)).Children(func() {
			if len(customSkeleton) > 0 && customSkeleton[0] != nil {
				customSkeleton[0]()
				return
			}
			basenova.Skeleton(140, 14, 5)
			basenova.Skeleton(0, 14, 5)
		})
	})
	ui.Show(func() bool { return failure.Get() != "" && (hasValue() || !busy()) }, func() {
		basenova.Alert(basenova.AlertConfig{
			Kind: basenova.AlertDestructive,
			Message: func() string {
				if hasValue() {
					return failure.Get() + " 当前显示上次读取结果。"
				}
				return failure.Get()
			},
			ActionLabel:    "重试",
			ActionDisabled: busy,
			OnAction:       retry,
		})
	})
}

func toastError(window *ui.Context, title string) {
	window.AddToast(ui.Toast{Title: title, Type: "error"})
}
