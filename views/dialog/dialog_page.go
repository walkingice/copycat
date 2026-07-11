package dialog

import (
	Main "copycat/views/container/viewmodel"
	Mine "copycat/views/dialog/viewmodel"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type Page struct {
	View      *tview.Grid
	ViewModel *Mine.ViewModel
}

func BuildQueryDialog(mainVM *Main.ViewModel) *Page {
	var mineVM = Mine.NewViewModel(mainVM.Flow)
	var form = tview.NewForm()
	form.AddInputField("Keyboard", "", 0, nil, nil).
		SetBorder(true).
		SetTitle("Filter by keyword")
	var dialogLayout = tview.NewGrid().
		SetColumns(0, 50, 0).
		SetRows(0, 7, 0).
		AddItem(form, 1, 1, 1, 1, 0, 0, true)
	dialogLayout.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		return mineVM.HandleKey(event)
	})
	var page = new(Page{View: dialogLayout, ViewModel: mineVM})
	return page
}
