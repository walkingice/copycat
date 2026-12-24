package main

import (
	"copycat/internal/input"
	OS "copycat/internal/utils/os"
	"copycat/internal/views/majorscreen"
	_ "embed"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/rivo/tview"
)

// version is the content of the VERSION file, the only place to change it.
//
//go:embed VERSION
var version string

func main() {
	var showVersion bool
	flag.BoolVar(&showVersion, "version", false, "print version and exit")
	flag.BoolVar(&showVersion, "v", false, "print version and exit (shorthand)")
	flag.Parse()

	if showVersion {
		fmt.Println("copycat", strings.TrimSpace(version))
		return
	}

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
