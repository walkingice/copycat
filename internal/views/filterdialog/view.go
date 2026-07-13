package filterdialog

import (
	. "copycat/internal/utils/keys"
	Major "copycat/internal/views/majorscreen/viewmodel"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const inputLabel = "Keywords:"

type View struct {
	grid   *tview.Grid
	form   *tview.Form
	mainVM *Major.ViewModel
}

func New(mainVM *Major.ViewModel) *View {
	var dialogLayout, form = initView()
	var view = new(View{grid: dialogLayout, form: form, mainVM: mainVM})
	dialogLayout.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		return view.HandleKey(event)
	})
	return view
}

func (view *View) GetView() tview.Primitive {
	return view.grid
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

func (view *View) HandleKey(event *tcell.EventKey) *tcell.EventKey {
	if IsEsc(event) {
		var input = view.getInputField()
		if len(input.GetText()) >= 1 {
			input.SetText("")
		} else {
			view.mainVM.ShowList("")
		}
		return nil
	} else if IsEnter(event) {
		var input = view.getInputField()
		view.mainVM.ShowList(input.GetText())
		return nil
	}
	return event
}

func (view *View) ClearInput() {
	var input = view.getInputField()
	input.SetText("")
}

func (view *View) getInputField() *tview.InputField {
	var form = view.form.GetFormItemByLabel(inputLabel)
	return form.(*tview.InputField)
}
