package dialog

import (
	. "copycat/utils/keys"
	. "copycat/views/major/events"
	Major "copycat/views/major/viewmodel"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type Page struct {
	View      *tview.Grid
	ViewModel *Major.ViewModel
}

func BuildQueryDialog(mainVM *Major.ViewModel) *Page {
	var dialogLayout = initView()
	var page = new(Page{View: dialogLayout, ViewModel: mainVM})
	dialogLayout.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		return page.HandleKey(event)
	})
	return page
}

func initView() *tview.Grid {
	var form = tview.NewForm()
	form.AddInputField("Keyboard", "", 0, nil, nil).
		SetBorder(true).
		SetTitle("Filter by keyword")
	var dialogLayout = tview.NewGrid().
		SetColumns(0, 50, 0).
		SetRows(0, 7, 0).
		AddItem(form, 1, 1, 1, 1, 0, 0, true)
	return dialogLayout
}

func (page *Page) HandleKey(event *tcell.EventKey) *tcell.EventKey {
	if IsEsc(event) {
		page.ViewModel.Flow <- ShowListEvent{}
		return nil
	}
	return event
}
