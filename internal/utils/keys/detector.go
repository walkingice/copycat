package keys

import "github.com/gdamore/tcell/v2"

func IsEnter(event *tcell.EventKey) bool {
	return event.Key() == tcell.KeyEnter
}

func IsEsc(event *tcell.EventKey) bool {
	return event.Key() == tcell.KeyEsc
}

func IsBackspace(event *tcell.EventKey) bool {
	return event.Key() == tcell.KeyBackspace ||
		event.Key() == tcell.KeyBackspace2
}

func IsSlash(event *tcell.EventKey) bool {
	return event.Key() == tcell.KeyRune && event.Rune() == '/'
}

func IsNumber(event *tcell.EventKey) bool {
	return event.Key() == tcell.KeyRune &&
		event.Rune() >= '0' &&
		event.Rune() <= '9'
}
