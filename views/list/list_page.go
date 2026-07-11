package list

import (
	. "copycat/views/container/viewmodel"
	"fmt"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type Page struct {
	View *tview.List
}

func BuildList(viewModel *ViewModel) *Page {
	var list = tview.NewList().ShowSecondaryText(false)
	list.SetWrapAround(false)
	for i, line := range viewModel.Session.Candidates {
		var formattedLine = fmt.Sprintf("[red][%d][-] %s", i, line)
		list.AddItem(formattedLine, "", 0, nil)
	}

	list.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEnter:
			var index = list.GetCurrentItem()
			viewModel.Select(index)
			return nil
		}
		return event
	})

	var page = new(Page{View: list})

	return page
}
