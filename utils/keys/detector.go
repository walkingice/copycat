package keys

import "github.com/gdamore/tcell/v2"

func IsEnter(event *tcell.EventKey) bool {
	return event.Key() == tcell.KeyEnter
}

func IsEsc(event *tcell.EventKey) bool {
	return event.Key() == tcell.KeyEsc
}

func IsSlash(event *tcell.EventKey) bool {
	return event.Key() == tcell.KeyRune && event.Rune() == '/'
}
