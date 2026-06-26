package input

import (
	"bufio"
	"io"
)

func ReadLines(reader io.Reader) ([]string, error) {
	var lines []string
	var scanner = bufio.NewScanner(reader)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return lines, nil
}
