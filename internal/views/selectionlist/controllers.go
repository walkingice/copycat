package selectionlist

type ExternalController interface {
	ShowList(query string)
	ShowQueryDialog()
	ApplyResult(result string)
	Select(index int)
}
