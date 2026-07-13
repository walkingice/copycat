package main

import (
	"copycat/internal/input"
	OS "copycat/internal/utils/os"
	"copycat/internal/views/majorscreen"
	"fmt"
	"os"

	"github.com/rivo/tview"
)

func main() {
	var lines, err = input.ReadLines(os.Stdin)
	if err != nil {
		fmt.Println(err)
		return
	}

	if len(lines) == 0 {
		return
	} else if len(lines) == 1 {
		var err = OS.CopyToClipboard(lines[0])
		if err != nil {
			panic(err)
		}
		return
	}

	var app = tview.NewApplication()
	majorscreen.InitMainScreen(app, lines)
	app.Run()
}
