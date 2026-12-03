package main

import (
	"sync/atomic"

	"github.com/egoist/mygo"
)

type quitBlocker struct {
	canCloseWindow func() bool
	canQuit        func() bool
	onQuitCanceled func()
	title          string
	message        string
}

type quitGuard struct {
	blockers      []quitBlocker
	sessionEnding atomic.Bool
	noticeOpen    atomic.Bool
}

func newQuitGuard(blockers ...quitBlocker) *quitGuard {
	return &quitGuard{blockers: blockers}
}

func (g *quitGuard) beforeQuit(event *mygo.QuitEvent) {
	g.sessionEnding.Store(event.SessionEnding)
	g.guardClose(event.SessionEnding, event.PreventDefault, nil, true)
}

func (g *quitGuard) windowClose(window *mygo.Window, event *mygo.CloseEvent) {
	g.guardClose(g.sessionEnding.Load(), event.PreventDefault, window, false)
}

func (g *quitGuard) quitCanceled() {
	g.sessionEnding.Store(false)
	for _, blocker := range g.blockers {
		if blocker.onQuitCanceled != nil {
			blocker.onQuitCanceled()
		}
	}
}

func (g *quitGuard) guardClose(sessionEnding bool, preventClose func(), parent *mygo.Window, isAppQuit bool) {
	if sessionEnding {
		return
	}
	for i, blocker := range g.blockers {
		check := blocker.canQuit
		if !isAppQuit && blocker.canCloseWindow != nil {
			check = blocker.canCloseWindow
		}
		if check != nil && !check() {
			preventClose()
			if isAppQuit {
				for j := i - 1; j >= 0; j-- {
					if g.blockers[j].onQuitCanceled != nil {
						g.blockers[j].onQuitCanceled()
					}
				}
			}
			g.showNotice(parent, blocker.title, blocker.message)
			return
		}
	}
}

func (g *quitGuard) showNotice(parent *mygo.Window, title, message string) {
	if !g.noticeOpen.CompareAndSwap(false, true) {
		return
	}
	go func() {
		defer g.noticeOpen.Store(false)
		_, _ = mygo.Dialog.Message(mygo.MessageOptions{
			Parent:  parent,
			Title:   title,
			Message: message,
		})
	}()
}
