package dialog

import (
	"github.com/rivo/tview"
)

type Page struct {
	View *tview.Grid
}

func BuildQueryDialog() *Page {
	var form = tview.NewForm()
	form.AddInputField("Keyboard", "", 0, nil, nil).
		SetBorder(true).
		SetTitle("Filter by keyword")
	var dialogLayout = tview.NewGrid().
		SetColumns(0, 50, 0).
		SetRows(0, 7, 0).
		AddItem(form, 1, 1, 1, 1, 0, 0, true)
	var page = Page{dialogLayout}
	return &page
}
