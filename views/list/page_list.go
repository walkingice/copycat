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
	view    *tview.List
	majorVM *Major.ViewModel
}

func BuildList(mainVM *Major.ViewModel) *Page {
	var list = initView()
	var page = new(Page{view: list, majorVM: mainVM})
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

func (page *Page) GetView() tview.Primitive {
	return page.view
}

func (page *Page) RefreshList() {
	page.view.Clear()
	page.renderList()
}

func (page *Page) renderList() {
	var lines = page.majorVM.Session.Candidates
	for i, line := range lines {
		var formattedLine = fmt.Sprintf("[red][%d][-] %s", i, line)
		page.view.AddItem(formattedLine, "", 0, nil)
	}

}

func (page *Page) HandleKey(event *tcell.EventKey) *tcell.EventKey {
	if IsEsc(event) {
		if len(page.majorVM.Session.Filter) != 0 {
			page.majorVM.ShowList("")
		} else {
			page.majorVM.Flow <- EndEvent{Result: ""}
		}
		return nil
	} else if IsSlash(event) {
		page.majorVM.Flow <- ShowQueryEvent{}
		return nil
	} else if IsEnter(event) {
		var index = page.view.GetCurrentItem()
		page.majorVM.Select(index)
		return nil
	}
	return event
}
