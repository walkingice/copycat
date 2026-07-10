package main

import (
	"copycat/input"
	"fmt"
	"os"
)

func main() {
	var lines, err = input.ReadLines(os.Stdin)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("CopyCat:")
	for i, line := range lines {
		fmt.Printf("[%d] %s\n", i, line)
	}
}
