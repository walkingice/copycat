package majorscreen

import (
	OS "copycat/internal/utils/os"
	FilterDialog "copycat/internal/views/filterdialog"
	"copycat/internal/views/majorscreen/events"
	. "copycat/internal/views/majorscreen/viewmodel"
	SelectionList "copycat/internal/views/selectionlist"

	"github.com/rivo/tview"
)

const listKey = "selectionlist"
const dialogKey = "query_dialog"

type MainScreen struct {
	viewModel  *ViewModel
	eventFlow  chan events.Event
	pageList   *SelectionList.View
	pageDialog *FilterDialog.View
	pages      *tview.Pages
}

func InitMainScreen(app *tview.Application, input []string) *MainScreen {
	var screen = MainScreen{}

	screen.viewModel = NewViewModel()
	screen.eventFlow = screen.viewModel.Subscribe()

	screen.viewModel.Init(input)
	screen.InitViews(app)

	go screen.SubscribeEvents(app)

	return &screen
}

func (main *MainScreen) InitViews(app *tview.Application) {
	var list = SelectionList.New(main.viewModel, main.viewModel.AppState)
	var dialog = FilterDialog.New(main.viewModel)

	var pages = tview.NewPages()
	pages.AddPage(listKey, list.GetView(), true, true)
	pages.AddPage(dialogKey, dialog.GetView(), true, false)

	main.pages = pages
	main.pageList = list
	main.pageDialog = dialog
	app.SetRoot(pages, true)
}

func (main *MainScreen) SubscribeEvents(app *tview.Application) {
	for current := range main.eventFlow {
		switch ev := current.(type) {
		case events.ShowListEvent:
			main.pageList.RefreshList()
			main.pages.HidePage(dialogKey)
			var _, item = main.pages.GetFrontPage()
			app.SetFocus(item)
		case events.ShowQueryEvent:
			main.pageDialog.ClearInput()
			main.pages.ShowPage(dialogKey)
			var _, item = main.pages.GetFrontPage()
			app.SetFocus(item)
		case events.EndEvent:
			if len(ev.Result) > 0 {
				var err = OS.CopyToClipboard(ev.Result)
				if err != nil {
					panic(err)
				}
			}
			app.Stop()
		}
	}
}
