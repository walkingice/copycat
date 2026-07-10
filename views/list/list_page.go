package list

import (
	"copycat/logic"
	"fmt"

	"github.com/rivo/tview"
)

func BuildList(viewModel *logic.ViewModel) tview.Primitive {
	var list = tview.NewList().ShowSecondaryText(false)
	list.SetWrapAround(false)
	for i, line := range viewModel.Session.Candidates {
		var formattedLine = fmt.Sprintf("[red][%d][-] %s", i, line)
		list.AddItem(formattedLine, "", 0, nil)
	}

	return list
}
