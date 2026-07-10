package logic

import (
	. "copycat/model"
)

type ViewModel struct {
	session *SelectSession
}

func NewViewModel() *ViewModel {
	var session = new(SelectSession)
	return new(ViewModel{session: session})
}
