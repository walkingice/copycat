package appstate

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInitAppState(t *testing.T) {
	var appState = NewAppState()
	assert.Equal(t, []string{}, appState.Input)
}
