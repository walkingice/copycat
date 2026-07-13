package selectionlist

import (
	Major "copycat/internal/views/mainscreen/viewmodel"
	"fmt"
	"regexp"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type View struct {
	list      *tview.List
	majorVM   *Major.ViewModel
	vm        *ViewModel
	eventFlow chan Event
}

func New(majorVM *Major.ViewModel) *View {
	var list = initView()
	var view = new(View{
		list:    list,
		majorVM: majorVM,
		vm:      NewViewModel(majorVM.AppState),
	})
	view.renderList()

	list.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		return view.vm.HandleKey(event)
	})

	view.eventFlow = view.vm.Subscribe()

	go view.SubscribeEvents()

	return view
}

func initView() *tview.List {
	var list = tview.NewList().ShowSecondaryText(false)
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
			view.majorVM.ShowList("")
		case ShowQueryDialogEvent:
			view.renderTitle()
			view.majorVM.ShowQueryDialog()
		case ApplyResultEvent:
			view.majorVM.ApplyResult("")
		case SelectCurrentRowEvent:
			var index = view.list.GetCurrentItem()
			view.majorVM.Select(index)
		case UpdateCursorEvent:
			view.renderTitle()
			view.moveCursor()
		}
	}
}

func (view *View) renderTitle() {
	var current = view.majorVM.AppState.CursorMover
	if current == -1 {
		view.list.SetTitle("")
	} else {
		view.list.SetTitle(fmt.Sprintf(" [red][%d][-] ", current))
	}
}

func (view *View) renderList() {
	var lines = view.majorVM.AppState.Candidates
	for i, line := range lines {
		for _, word := range view.majorVM.AppState.Filter {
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
	var current = view.majorVM.AppState.CursorMover
	if current != -1 {
		view.list.SetCurrentItem(current)
	}
}
