package viewmodel

import (
	. "copycat/utils/keys"
	ListEvents "copycat/views/list/events"

	"github.com/gdamore/tcell/v2"
)
import Model "copycat/model"

type ViewModel struct {
	session *Model.SelectSession
	flow    chan ListEvents.Event
}

func NewViewModel(session *Model.SelectSession) *ViewModel {
	return new(ViewModel{session: session})
}

func (vm *ViewModel) Subscribe() chan ListEvents.Event {
	// only 1 flow is sufficient for our scenario
	vm.flow = make(chan ListEvents.Event, 1)
	return vm.flow
}

func (vm *ViewModel) HandleKey(event *tcell.EventKey) *tcell.EventKey {
	if IsEsc(event) {
		if vm.session.CursorMover >= 0 {
			vm.session.CursorMover = -1
			vm.flow <- ListEvents.UpdateCursorEvent{}
		} else if len(vm.session.Filter) != 0 {
			vm.flow <- ListEvents.ShowListEvent{}
		} else {
			vm.flow <- ListEvents.ApplyResultEvent{}
		}
		return nil
	} else if IsSlash(event) {
		vm.session.CursorMover = -1
		vm.flow <- ListEvents.ShowQueryDialogEvent{}
		return nil
	} else if IsEnter(event) {
		vm.flow <- ListEvents.SelectCurrentRowEvent{}
		return nil
	} else if IsNumber(event) {
		var current = vm.session.CursorMover
		var input = int(event.Rune() - '0')
		if current >= 0 {
			vm.session.CursorMover = current*10 + input
		} else {
			vm.session.CursorMover = input
		}
		vm.flow <- ListEvents.UpdateCursorEvent{}
		return nil
	} else if IsBackspace(event) {
		var current = vm.session.CursorMover
		if current < 0 {
			// might be -1, do nothing
		} else if current < 10 {
			// all cleared
			vm.session.CursorMover = -1
			vm.flow <- ListEvents.UpdateCursorEvent{}
		} else {
			vm.session.CursorMover = current / 10
			vm.flow <- ListEvents.UpdateCursorEvent{}
		}
		return nil
	} else if event.Key() == tcell.KeyRune && event.Rune() == 'q' {
		vm.flow <- ListEvents.ApplyResultEvent{}
	}

	return applyVimHack(event)
}

// Keyboard shortcut hack for Vim user. Emacs? What is that?
func applyVimHack(ev *tcell.EventKey) *tcell.EventKey {
	var modifiedKey tcell.Key = -1
	if ev.Key() == tcell.KeyCtrlU || ev.Key() == tcell.KeyCtrlB {
		modifiedKey = tcell.KeyPgUp
	} else if ev.Key() == tcell.KeyCtrlD || ev.Key() == tcell.KeyCtrlF {
		modifiedKey = tcell.KeyPgDn
	} else if ev.Key() == tcell.KeyRune {
		switch ev.Rune() {
		case 'j':
			modifiedKey = tcell.KeyDown
		case 'k':
			modifiedKey = tcell.KeyUp
		case 'h':
			modifiedKey = tcell.KeyPgUp
		case 'l':
			modifiedKey = tcell.KeyPgDn
		}
	}

	if modifiedKey != -1 {
		ev = tcell.NewEventKey(modifiedKey, ' ', tcell.ModNone)
	}
	return ev
}
