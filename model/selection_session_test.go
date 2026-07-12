package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInitSession(t *testing.T) {
	var session = NewSession()
	assert.Equal(t, []string{}, session.Input)
}
