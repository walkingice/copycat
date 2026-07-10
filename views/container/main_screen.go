package container

import (
	"copycat/logic"
	"copycat/logic/events"
	"fmt"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const listKey = "list"
const dialogKey = "query_dialog"

type MainScreen struct {
	viewModel *logic.ViewModel
	eventFlow chan events.Event
	page      *tview.Pages
}

func InitMainScreen(app *tview.Application, input []string) *MainScreen {
	var screen = MainScreen{}

	screen.viewModel = logic.NewViewModel()
	screen.eventFlow = screen.viewModel.Subscribe()

	screen.viewModel.Init(input)
	screen.InitViews(app)

	go screen.SubscribeEvents(app)

	return &screen
}

func (main *MainScreen) InitViews(app *tview.Application) {
	var list = main.buildList()
	var dialog = main.buildQueryDialog()

	var pages = tview.NewPages()
	pages.AddPage(listKey, list, true, true)
	pages.AddPage(dialogKey, dialog, true, false)

	pages.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		return main.viewModel.HandleKey(event)
	})

	main.page = pages
	app.SetRoot(pages, true)
}

func (main *MainScreen) SubscribeEvents(app *tview.Application) {
	for ev := range main.eventFlow {
		switch ev.(type) {
		case events.ShowListEvent:
			main.page.HidePage(dialogKey)
			// TODO: regenerate lines from Candidates
			main.page.ShowPage(listKey)
		case events.ShowQueryEvent:
			main.page.HidePage(listKey)
			main.page.ShowPage(dialogKey)
		case events.EndEvent:
			app.Stop()
		}
	}
}

func (main *MainScreen) buildList() tview.Primitive {
	var list = tview.NewList().ShowSecondaryText(false)
	list.SetWrapAround(false)
	for i, line := range main.viewModel.Session.Candidates {
		var formattedLine = fmt.Sprintf("[red][%d][-] %s", i, line)
		list.AddItem(formattedLine, "", 0, nil)
	}

	return list
}

func (main *MainScreen) buildQueryDialog() *tview.Grid {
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
