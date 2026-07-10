package dialog

import (
	"github.com/rivo/tview"
)

func BuildQueryDialog() *tview.Grid {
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
