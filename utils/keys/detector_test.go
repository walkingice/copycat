package keys

import (
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/stretchr/testify/assert"
)

func TestIsBack(t *testing.T) {
	assert.True(t, IsBackspace(tcell.NewEventKey(tcell.KeyBackspace, 0, tcell.ModNone)))
	assert.True(t, IsBackspace(tcell.NewEventKey(tcell.KeyBackspace2, 0, tcell.ModNone)))
}

func TestIsNum(t *testing.T) {
	var nums = []rune{'0', '1', '2', '3', '4', '5', '6', '7', '8', '9'}
	for _, num := range nums {
		var keyEvent = tcell.NewEventKey(tcell.KeyRune, num, tcell.ModNone)
		assert.True(t, IsNumber(keyEvent))
	}

	var nonNums = []rune{'a', 'b', 'c', '?', '!', ' '}
	for _, c := range nonNums {
		var keyEvent = tcell.NewEventKey(tcell.KeyRune, c, tcell.ModNone)
		assert.False(t, IsNumber(keyEvent))
	}
}
