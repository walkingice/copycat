package viewmodel

import (
	. "copycat/model"
	. "copycat/views/major/events"
	"strings"
)

type ViewModel struct {
	Session *SelectSession
	flow    chan Event
}

func NewViewModel() *ViewModel {
	var session = new(SelectSession{
		Input:          []string{},
		Filter:         []string{},
		Candidates:     []string{},
		SelectedResult: "",
	})
	return new(ViewModel{Session: session})
}

func (vm *ViewModel) Subscribe() chan Event {
	// only 1 flow is sufficient for our scenario
	vm.flow = make(chan Event, 1)
	return vm.flow
}

func (vm *ViewModel) Init(input []string) {
	vm.Session.Input = make([]string, len(input))
	copy(vm.Session.Input, input)

	if len(input) == 0 {
		vm.flow <- EndEvent{Result: ""}
	} else if len(input) == 1 {
		vm.flow <- EndEvent{Result: input[0]}
	} else {
		vm.Session.Candidates = make([]string, len(input))
		copy(vm.Session.Candidates, input)
		vm.flow <- ShowListEvent{}
	}
}

func (vm *ViewModel) Select(index int) {
	if index < 0 || index >= len(vm.Session.Candidates) {
		vm.flow <- EndEvent{Result: ""}
		return
	}
	var line = vm.Session.Candidates[index]
	vm.ApplyResult(line)
}

func (vm *ViewModel) ShowQueryDialog() {
	vm.flow <- ShowQueryEvent{}
}

func (vm *ViewModel) ShowList(query string) {
	lowerQuery := strings.ToLower(query)
	vm.Session.Filter = strings.Fields(lowerQuery)
	vm.Session.Candidates = filterStrings(vm.Session.Input, vm.Session.Filter)

	vm.flow <- ShowListEvent{}
}

func (vm *ViewModel) ApplyResult(result string) {
	vm.flow <- EndEvent{Result: result}
}

func filterStrings(input []string, lowerFilters []string) []string {
	var result = make([]string, 0)

	for _, item := range input {
		itemLower := strings.ToLower(item)
		matchAll := true

		for _, f := range lowerFilters {
			if !strings.Contains(itemLower, f) {
				matchAll = false
				break // this line is not qualified if one missed
			}
		}

		if matchAll {
			result = append(result, item)
		}
	}

	return result
}
