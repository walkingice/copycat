package custom

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type List struct {
	*tview.List
	emptyText string
}

func NewList(emptyText string) *List {
	return &List{
		List:      tview.NewList(),
		emptyText: emptyText,
	}
}

func (e *List) Draw(screen tcell.Screen) {
	e.List.Draw(screen)

	if e.List.GetItemCount() == 0 {
		x, y, width, height := e.GetInnerRect()
		textY := y + height/2
		tview.Print(screen, e.emptyText, x, textY, width,
			tview.AlignCenter, tcell.ColorGray)
	}
}
