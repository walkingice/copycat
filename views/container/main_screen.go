package container

import (
	"copycat/views/container/events"
	. "copycat/views/container/viewmodel"
	"fmt"

	"copycat/views/dialog"
	"copycat/views/list"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const listKey = "list"
const dialogKey = "query_dialog"

type MainScreen struct {
	viewModel *ViewModel
	eventFlow chan events.Event
	page      *tview.Pages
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
	var dialog = dialog.BuildQueryDialog()

	var pages = tview.NewPages()
	pages.AddPage(listKey, list.View, true, true)
	pages.AddPage(dialogKey, dialog.View, true, false)

	pages.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		return main.viewModel.HandleKey(event)
	})

	main.page = pages
	app.SetRoot(pages, true)
}

func (main *MainScreen) SubscribeEvents(app *tview.Application) {
	for current := range main.eventFlow {
		switch ev := current.(type) {
		case events.ShowListEvent:
			main.page.HidePage(dialogKey)
			// TODO: regenerate lines from Candidates
			main.page.ShowPage(listKey)
		case events.ShowQueryEvent:
			main.page.HidePage(listKey)
			main.page.ShowPage(dialogKey)
		case events.EndEvent:
			app.Stop()
			fmt.Println(ev.Result)
		}
	}
}
