package dialog

import (
	. "copycat/utils/keys"
	Major "copycat/views/major/viewmodel"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const inputLabel = "Keywords:"

type Page struct {
	Grid      *tview.Grid
	Form      *tview.Form
	ViewModel *Major.ViewModel
}

func BuildQueryDialog(mainVM *Major.ViewModel) *Page {
	var dialogLayout, form = initView()
	var page = new(Page{Grid: dialogLayout, Form: form, ViewModel: mainVM})
	dialogLayout.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		return page.HandleKey(event)
	})
	return page
}

func initView() (*tview.Grid, *tview.Form) {
	var form = tview.NewForm()
	form.AddInputField(inputLabel, "", 0, nil, nil).
		SetBorder(true).
		SetTitle("Filter by keyword")
	var dialogLayout = tview.NewGrid().
		SetColumns(0, 50, 0).
		SetRows(0, 7, 0).
		AddItem(form, 1, 1, 1, 1, 0, 0, true)
	return dialogLayout, form
}

func (page *Page) HandleKey(event *tcell.EventKey) *tcell.EventKey {
	if IsEsc(event) {
		var input = page.getInputField()
		if len(input.GetText()) >= 1 {
			input.SetText("")
		} else {
			page.ViewModel.ShowList("")
		}
		return nil
	} else if IsEnter(event) {
		var input = page.getInputField()
		page.ViewModel.ShowList(input.GetText())
		return nil
	}
	return event
}

func (page *Page) ClearInput() {
	var input = page.getInputField()
	input.SetText("")
}

func (page *Page) getInputField() *tview.InputField {
	var form = page.Form.GetFormItemByLabel(inputLabel)
	return form.(*tview.InputField)
}
