package selectionlist

import (
	. "copycat/internal/utils/keys"

	Model "copycat/internal/appstate"

	"github.com/gdamore/tcell/v2"
)

type ViewModel struct {
	appState *Model.AppState
	flow     chan Event
}

func NewViewModel(appState *Model.AppState) *ViewModel {
	return new(ViewModel{appState: appState})
}

func (vm *ViewModel) Subscribe() chan Event {
	// only 1 flow is sufficient for our scenario
	vm.flow = make(chan Event, 1)
	return vm.flow
}

func (vm *ViewModel) HandleKey(event *tcell.EventKey) *tcell.EventKey {
	if IsEsc(event) {
		if vm.appState.CursorMover >= 0 {
			vm.appState.CursorMover = -1
			vm.flow <- UpdateCursorEvent{}
		} else if len(vm.appState.Filter) != 0 {
			vm.flow <- ShowListEvent{}
		} else {
			vm.flow <- ApplyResultEvent{}
		}
		return nil
	} else if IsSlash(event) {
		vm.appState.CursorMover = -1
		vm.flow <- ShowQueryDialogEvent{}
		return nil
	} else if IsEnter(event) {
		vm.flow <- SelectCurrentRowEvent{}
		return nil
	} else if IsNumber(event) {
		var current = vm.appState.CursorMover
		var input = int(event.Rune() - '0')
		if current >= 0 {
			vm.appState.CursorMover = current*10 + input
		} else {
			vm.appState.CursorMover = input
		}
		vm.flow <- UpdateCursorEvent{}
		return nil
	} else if IsBackspace(event) {
		var current = vm.appState.CursorMover
		if current < 0 {
			// might be -1, do nothing
		} else if current < 10 {
			// all cleared
			vm.appState.CursorMover = -1
			vm.flow <- UpdateCursorEvent{}
		} else {
			vm.appState.CursorMover = current / 10
			vm.flow <- UpdateCursorEvent{}
		}
		return nil
	} else if event.Key() == tcell.KeyRune && event.Rune() == 'q' {
		vm.flow <- ApplyResultEvent{}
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
