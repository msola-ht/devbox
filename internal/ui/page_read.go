package desktop

import (
	"context"

	"devbox/internal/ui/basenova"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type readResult[T any] struct {
	value T
	err   error
}

type readRequest struct {
	sequence int
	force    bool
}

// pageRead keeps the last successful display value while MyGo owns the request.
func pageRead[T any](read func(context.Context, bool) (T, error)) (
	value *ui.Signal[*T], failure *ui.Signal[string], busy func() bool, reload func(bool),
) {
	request := ui.NewSignal(readRequest{})
	result := ui.NewAsync(request.Get, func(ctx context.Context, next readRequest) (*readResult[T], error) {
		value, err := read(ctx, next.force)
		return &readResult[T]{value: value, err: err}, nil
	})
	value = ui.NewSignal[*T](nil)
	failure = ui.NewSignal("")
	finished := ui.NewSignal(false)
	ui.Watch(result.Get, func(next, _ *readResult[T]) {
		if next.err == nil {
			value.Set(&next.value)
			failure.Set("")
		} else {
			failure.Set(next.err.Error())
		}
		finished.Set(true)
	})
	busy = func() bool { return !finished.Get() || ui.IsPending(func() { result.Get() }) }
	reload = func(force bool) {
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

func readFeedback(title string, failure *ui.Signal[string], busy, hasValue func() bool, retry func()) {
	ui.Show(func() bool { return busy() && !hasValue() }, func() {
		ui.Column().Role(ui.RoleStatus).Label("正在读取" + title).Style(style.Gap(8), style.Align(style.Stretch)).Children(func() {
			basenova.Skeleton(140, 14, 5)
			basenova.Skeleton(0, 14, 5)
		})
	})
	ui.Show(func() bool { return failure.Get() != "" }, func() {
		basenova.Alert(basenova.AlertDestructive, func() string {
			if hasValue() {
				return failure.Get() + " 当前显示上次读取结果。"
			}
			return failure.Get()
		}, "重试", func() {
			if !busy() && retry != nil {
				retry()
			}
		})
	})
}

func toastError(window *ui.Context, title string) {
	window.AddToast(ui.Toast{Title: title, Type: "error"})
}
