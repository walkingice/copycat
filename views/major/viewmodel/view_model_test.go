package viewmodel

import (
	. "copycat/utils/tests"
	. "copycat/views/major/events"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewViewModel(t *testing.T) {
	var vm = NewViewModel()
	assert.NotNil(t, vm)
	assert.NotNil(t, vm.Session)
}

func TestSubscribe(t *testing.T) {
	var vm = NewViewModel()
	var flow = vm.Subscribe()
	assert.NotNil(t, flow)
	assert.Equal(t, flow, vm.flow)
}

func TestViewModelInitWithEmptyInput(t *testing.T) {
	var vm = NewViewModel()
	var flow = vm.Subscribe()
	vm.Init([]string{})

	assert.Equal(t, []string{}, vm.Session.Input)
	WaitEvent(t, flow, func(event Event) {
		assert.Equal(t, event, EndEvent{Result: ""})
	})
}

func TestViewModelInitWithSingleLineInput(t *testing.T) {
	var vm = NewViewModel()
	var flow = vm.Subscribe()
	vm.Init([]string{"single line"})

	assert.Equal(t, []string{"single line"}, vm.Session.Input)
	WaitEvent(t, flow, func(event Event) {
		assert.Equal(t, event, EndEvent{Result: "single line"})
	})
}

func TestViewModelInitWithMultiLinesInput(t *testing.T) {
	var vm = NewViewModel()
	var flow = vm.Subscribe()
	vm.Init([]string{"line 1", "line 2"})

	assert.Equal(t, []string{"line 1", "line 2"}, vm.Session.Input)
	WaitEvent(t, flow, func(event Event) {
		assert.Equal(t, event, ShowListEvent{})
		assert.Equal(t, []string{"line 1", "line 2"}, vm.Session.Candidates)
	})
}

func TestViewModelSelectedLine(t *testing.T) {
	var vm = NewViewModel()
	var flow = vm.Subscribe()
	vm.Init([]string{"line 1", "line 2", "line 3"})
	// skip first event
	assert.NotNil(t, <-flow)

	vm.Select(1)

	WaitEvent(t, flow, func(event Event) {
		assert.Equal(t, event, EndEvent{Result: "line 2"})
	})
}

func TestViewModelSelectedLineOutOfBounds(t *testing.T) {
	var vm = NewViewModel()
	var flow = vm.Subscribe()
	vm.Init([]string{"line 1", "line 2", "line 3"})
	// skip first event
	assert.NotNil(t, <-flow)

	vm.Select(-1)

	WaitEvent(t, flow, func(event Event) {
		assert.Equal(t, event, EndEvent{Result: ""})
	})
}

func TestViewModelShowList(t *testing.T) {
	var vm = NewViewModel()
	var flow = vm.Subscribe()

	vm.ShowList("")

	WaitEvent(t, flow, func(event Event) {
		assert.Equal(t, event, ShowListEvent{})
	})
}

func TestViewModelShowQuery(t *testing.T) {
	var vm = NewViewModel()
	var flow = vm.Subscribe()

	vm.ShowQueryDialog()

	WaitEvent(t, flow, func(event Event) {
		assert.Equal(t, event, ShowQueryEvent{})
	})
}

func TestViewModelUpdateFilterStrings(t *testing.T) {
	var vm = NewViewModel()
	var flow = vm.Subscribe()

	assert.Equal(t, []string{}, vm.Session.Filter)

	vm.ShowList("")
	assert.Equal(t, []string{}, vm.Session.Filter)
	assert.NotNil(t, <-flow)

	vm.ShowList("foo")
	assert.Equal(t, []string{"foo"}, vm.Session.Filter)
	assert.NotNil(t, <-flow)

	vm.ShowList("Foo")
	assert.Equal(t, []string{"foo"}, vm.Session.Filter)
	assert.NotNil(t, <-flow)

	vm.ShowList("foo Bar")
	assert.Equal(t, []string{"foo", "bar"}, vm.Session.Filter)
	assert.NotNil(t, <-flow)
}

func TestViewModelUpdateCandidates(t *testing.T) {
	var vm = NewViewModel()
	var flow = vm.Subscribe()
	vm.Init([]string{
		"line 1 Foo",
		"line 2 Bar",
		"line 3 Bar foo",
		"line 4",
	})
	// skip first event
	assert.NotNil(t, <-flow)

	vm.ShowList("")
	assert.Equal(t, []string{
		"line 1 Foo",
		"line 2 Bar",
		"line 3 Bar foo",
		"line 4",
	}, vm.Session.Candidates)
	assert.NotNil(t, <-flow)

	vm.ShowList("foo")
	assert.Equal(t, []string{
		"line 1 Foo",
		"line 3 Bar foo",
	}, vm.Session.Candidates)
	assert.NotNil(t, <-flow)

	vm.ShowList("baR")
	assert.Equal(t, []string{
		"line 2 Bar",
		"line 3 Bar foo",
	}, vm.Session.Candidates)
	assert.NotNil(t, <-flow)

	vm.ShowList("foo bar")
	assert.Equal(t, []string{
		"line 3 Bar foo",
	}, vm.Session.Candidates)
	assert.NotNil(t, <-flow)

	vm.ShowList("oops")
	assert.Equal(t, []string{}, vm.Session.Candidates)
	assert.NotNil(t, <-flow)

}
