package main

import (
	"copycat/input"
	"copycat/views/container"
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

	var app = tview.NewApplication()
	container.InitMainScreen(app, lines)
	app.Run()
}
