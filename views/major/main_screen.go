package major

import (
	OS "copycat/utils/os"
	"copycat/views/dialog"
	PageDialog "copycat/views/dialog"
	"copycat/views/list"
	PageList "copycat/views/list"
	"copycat/views/major/events"
	. "copycat/views/major/viewmodel"

	"github.com/rivo/tview"
)

const listKey = "list"
const dialogKey = "query_dialog"

type MainScreen struct {
	viewModel  *ViewModel
	eventFlow  chan events.Event
	pageList   *PageList.Page
	pageDialog *PageDialog.Page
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
	var list = list.BuildList(main.viewModel)
	var dialog = dialog.BuildQueryDialog(main.viewModel)

	var pages = tview.NewPages()
	pages.AddPage(listKey, list.GetView(), true, true)
	pages.AddPage(dialogKey, dialog.Grid, true, false)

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
