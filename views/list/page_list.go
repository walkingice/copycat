package list

import (
	. "copycat/utils/keys"
	. "copycat/views/major/events"
	Major "copycat/views/major/viewmodel"
	"fmt"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type Page struct {
	View      *tview.List
	ViewModel *Major.ViewModel
}

func BuildList(mainVM *Major.ViewModel) *Page {
	var list = initView()
	var page = new(Page{View: list, ViewModel: mainVM})
	page.renderList()

	list.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		return page.HandleKey(event)
	})

	return page
}

func initView() *tview.List {
	var list = tview.NewList().ShowSecondaryText(false)
	list.SetWrapAround(false)

	return list
}

func (page *Page) RefreshList() {
	page.View.Clear()
	page.renderList()
}

func (page *Page) renderList() {
	var lines = page.ViewModel.Session.Candidates
	for i, line := range lines {
		var formattedLine = fmt.Sprintf("[red][%d][-] %s", i, line)
		page.View.AddItem(formattedLine, "", 0, nil)
	}

}

func (page *Page) HandleKey(event *tcell.EventKey) *tcell.EventKey {
	if IsEsc(event) {
		if len(page.ViewModel.Session.Filter) != 0 {
			page.ViewModel.ShowList("")
		} else {
			page.ViewModel.Flow <- EndEvent{Result: ""}
		}
		return nil
	} else if IsSlash(event) {
		page.ViewModel.Flow <- ShowQueryEvent{}
		return nil
	} else if IsEnter(event) {
		var index = page.View.GetCurrentItem()
		page.ViewModel.Select(index)
		return nil
	}
	return event
}
