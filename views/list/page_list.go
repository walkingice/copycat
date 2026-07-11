package list

import (
	Major "copycat/views/major/viewmodel"
	"fmt"

	. "copycat/utils/keys"
	. "copycat/views/major/events"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type Page struct {
	View      *tview.List
	ViewModel *Major.ViewModel
}

func BuildList(mainVM *Major.ViewModel) *Page {
	var list = initView(mainVM.Session.Candidates)

	var page = new(Page{View: list, ViewModel: mainVM})

	list.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		return page.HandleKey(event)
	})

	return page
}

func initView(lines []string) *tview.List {
	var list = tview.NewList().ShowSecondaryText(false)
	list.SetWrapAround(false)
	for i, line := range lines {
		var formattedLine = fmt.Sprintf("[red][%d][-] %s", i, line)
		list.AddItem(formattedLine, "", 0, nil)
	}

	return list
}

func (page *Page) HandleKey(event *tcell.EventKey) *tcell.EventKey {
	if IsEsc(event) {
		page.ViewModel.Flow <- EndEvent{Result: ""}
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
