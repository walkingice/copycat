package input

import (
	"bufio"
	"io"
	"strings"
)

func ReadLines(reader io.Reader) ([]string, error) {
	var lines []string
	var scanner = bufio.NewScanner(reader)
	for scanner.Scan() {
		var text = scanner.Text()
		if strings.TrimSpace(text) != "" {
			lines = append(lines, text)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return lines, nil
}
