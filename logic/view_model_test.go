package logic

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewViewModel(t *testing.T) {
	var vm = NewViewModel()
	assert.NotNil(t, vm)
	assert.NotNil(t, vm.session)
}
