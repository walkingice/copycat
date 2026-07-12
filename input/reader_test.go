package input

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestReadLines(t *testing.T) {
	var inputData = "line1\nline2\nline3"
	var reader = strings.NewReader(inputData)
	var result, err = ReadLines(reader)
	assert.Nil(t, err)
	assert.Equal(t, 3, len(result))
	assert.Equal(t, "line1", result[0])
	assert.Equal(t, "line2", result[1])
	assert.Equal(t, "line3", result[2])
}

func TestReadLinesSkipEmptyLine(t *testing.T) {
	var inputData = "line1\nline2\n\nline3"
	var reader = strings.NewReader(inputData)
	var result, err = ReadLines(reader)
	assert.Nil(t, err)
	assert.Equal(t, 3, len(result))
	assert.Equal(t, "line1", result[0])
	assert.Equal(t, "line2", result[1])
	assert.Equal(t, "line3", result[2])
}

func TestReadLinesEmoji(t *testing.T) {
	var inputData = "Buy\n🧋\nin\nTaiwan"
	var reader = strings.NewReader(inputData)
	var result, err = ReadLines(reader)
	assert.Nil(t, err)
	assert.Equal(t, 4, len(result))
	assert.Equal(t, "Buy", result[0])
	assert.Equal(t, "🧋", result[1])
	assert.Equal(t, "in", result[2])
	assert.Equal(t, "Taiwan", result[3])
}

func TestReadLinesOnWin(t *testing.T) {
	var inputData = "line1\r\nline2\r\nline3"
	var reader = strings.NewReader(inputData)
	var result, err = ReadLines(reader)
	assert.Nil(t, err)
	assert.Equal(t, 3, len(result))
	assert.Equal(t, "line1", result[0])
	assert.Equal(t, "line2", result[1])
	assert.Equal(t, "line3", result[2])
}
