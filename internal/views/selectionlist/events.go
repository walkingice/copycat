package selectionlist

type Event interface {
	isListEvent()
}

type ShowListEvent struct{}

func (ShowListEvent) isListEvent() {}

type ShowQueryDialogEvent struct{}

func (ShowQueryDialogEvent) isListEvent() {}

type SelectCurrentRowEvent struct{}

func (SelectCurrentRowEvent) isListEvent() {}

type UpdateCursorEvent struct{}

func (UpdateCursorEvent) isListEvent() {}

type ApplyResultEvent struct{}

func (ApplyResultEvent) isListEvent() {}
