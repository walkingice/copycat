package list

import (
	"copycat/views/list/events"
	Mine "copycat/views/list/viewmodel"
	Major "copycat/views/major/viewmodel"
	"fmt"
	"regexp"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type Page struct {
	view      *tview.List
	majorVM   *Major.ViewModel
	vm        *Mine.ViewModel
	eventFlow chan events.Event
}

func BuildList(mainVM *Major.ViewModel) *Page {
	var list = initView()
	var page = new(Page{
		view:    list,
		majorVM: mainVM,
		vm:      Mine.NewViewModel(mainVM.Session),
	})
	page.renderList()

	list.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		return page.vm.HandleKey(event)
	})

	page.eventFlow = page.vm.Subscribe()

	go page.SubscribeEvents()

	return page
}

func initView() *tview.List {
	var list = tview.NewList().ShowSecondaryText(false)
	list.SetWrapAround(false)
	list.SetBorder(true)

	return list
}

func (page *Page) GetView() tview.Primitive {
	return page.view
}

func (page *Page) RefreshList() {
	page.view.Clear()
	page.renderList()
}

func (page *Page) SubscribeEvents() {
	for current := range page.eventFlow {
		switch current.(type) {
		case events.ShowListEvent:
			page.renderTitle()
			page.majorVM.ShowList("")
		case events.ShowQueryDialogEvent:
			page.renderTitle()
			page.majorVM.ShowQueryDialog()
		case events.ApplyResultEvent:
			page.majorVM.ApplyResult("")
		case events.SelectCurrentRowEvent:
			var index = page.view.GetCurrentItem()
			page.majorVM.Select(index)
		case events.UpdateCursorEvent:
			page.renderTitle()
			page.moveCursor()
		}
	}
}

func (page *Page) renderTitle() {
	var current = page.majorVM.Session.CursorMover
	if current == -1 {
		page.view.SetTitle("")
	} else {
		page.view.SetTitle(fmt.Sprintf(" [red][%d][-] ", current))
	}
}

func (page *Page) renderList() {
	var lines = page.majorVM.Session.Candidates
	for i, line := range lines {
		for _, word := range page.majorVM.Session.Filter {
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
		page.view.AddItem(formattedLine, "", 0, nil)
	}

}

func (page *Page) moveCursor() {
	var current = page.majorVM.Session.CursorMover
	if current != -1 {
		page.view.SetCurrentItem(current)
	}
}
