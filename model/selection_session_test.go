package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInitSession(t *testing.T) {
	var session = NewSession([]string{"line1", "line2"})
	assert.Equal(t, []string{"line1", "line2"}, session.Input)
}
