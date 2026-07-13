package selectionlist

import (
	"copycat/internal/appstate"
	"copycat/internal/custom"
	"fmt"
	"regexp"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const emptyListText = "Filtered list is empty, press <ESC>"

type View struct {
	list      *custom.List
	ext       ExternalController
	appState  *appstate.AppState
	vm        *ViewModel
	eventFlow chan Event
}

func New(ext ExternalController, state *appstate.AppState) *View {
	var list = initView()
	var view = new(View{
		list:     list,
		ext:      ext,
		appState: state,
		vm:       NewViewModel(state),
	})
	view.renderList()

	list.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		return view.vm.HandleKey(event)
	})

	view.eventFlow = view.vm.Subscribe()

	go view.SubscribeEvents()

	return view
}

func initView() *custom.List {
	var list = custom.NewList(emptyListText)
	list.ShowSecondaryText(false)
	list.SetWrapAround(false)
	list.SetBorder(true)

	return list
}

func (view *View) GetView() tview.Primitive {
	return view.list
}

func (view *View) RefreshList() {
	view.list.Clear()
	view.renderList()
}

func (view *View) SubscribeEvents() {
	for current := range view.eventFlow {
		switch current.(type) {
		case ShowListEvent:
			view.renderTitle()
			view.ext.ShowList("")
		case ShowQueryDialogEvent:
			view.renderTitle()
			view.ext.ShowQueryDialog()
		case ApplyResultEvent:
			view.ext.ApplyResult("")
		case SelectCurrentRowEvent:
			var index = view.list.GetCurrentItem()
			view.ext.Select(index)
		case UpdateCursorEvent:
			view.renderTitle()
			view.moveCursor()
		}
	}
}

func (view *View) renderTitle() {
	var current = view.appState.CursorMover
	if current == -1 {
		view.list.SetTitle("")
	} else {
		view.list.SetTitle(fmt.Sprintf(" [red][%d][-] ", current))
	}
}

func (view *View) renderList() {
	var lines = view.appState.Candidates
	for i, line := range lines {
		for _, word := range view.appState.Filter {
			if word == "" {
				continue
			}
			re, err := regexp.Compile("(?i)" + regexp.QuoteMeta(word))
			if err != nil {
				continue
			}

			line = re.ReplaceAllString(line, "[green]$0[-]")
		}
		var formattedLine = fmt.Sprintf("[blue:black][%d][-:-] %s", i, line)
		view.list.AddItem(formattedLine, "", 0, nil)
	}

}

func (view *View) moveCursor() {
	var current = view.appState.CursorMover
	if current != -1 {
		view.list.SetCurrentItem(current)
	}
}
