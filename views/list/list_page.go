package list

import (
	Mine "copycat/views/list/viewmodel"
	Major "copycat/views/major/viewmodel"
	"fmt"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type Page struct {
	View      *tview.List
	ViewModel *Mine.ViewModel
}

func BuildList(mainVM *Major.ViewModel) *Page {
	var mineVM = Mine.NewViewModel(mainVM.Flow)
	var list = tview.NewList().ShowSecondaryText(false)
	list.SetWrapAround(false)
	for i, line := range mainVM.Session.Candidates {
		var formattedLine = fmt.Sprintf("[red][%d][-] %s", i, line)
		list.AddItem(formattedLine, "", 0, nil)
	}

	list.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		// TODO: move this to ViewModel
		switch event.Key() {
		case tcell.KeyEnter:
			var index = list.GetCurrentItem()
			mainVM.Select(index)
			return nil
		}
		return mineVM.HandleKey(event)
	})

	var page = new(Page{View: list, ViewModel: mineVM})

	return page
}
