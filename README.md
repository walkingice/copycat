## Introduction

A command-line tool that reads strings from `STDIN` and displays an interactive list. Once you select an item, it automatically copies the chosen line to your system clipboard using native commands.

![Screenshot](docs/imgs/screenshot.png)

## Demo

The demo below showcases the following workflow:

1. Listing filenames with `find` and piping the output into `copycat`.
2. Pressing `/` to filter lines containing "view".
3. Typing `15` to jump directly to line 15.
4. Pressing `Enter` to copy the selection, then pasting it back into the terminal.

![Demo](docs/imgs/demo.gif)

## Usage

```bash
# Build the binary
$ make build

$ cp ./copycat /path/to/your/local/bin/c
$ cat SOMEFILE | c
```

### Version

```bash
$ c --version
```

The version is defined in the `VERSION` file. Edit that file and rebuild to change it.

### Keybindings

* `/`: Filter/search lines
* `<ESC>`: Clear filter or exit
* `h`, `j`, `k`, `l` or `<C-f>`, `<C-b>`, `<C-u>`, `<C-d>`: Move cursor

