package os

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"
)

func CopyToClipboard(text string) error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "darwin": // Mac
		cmd = exec.Command("pbcopy")
	case "windows": // Windows
		cmd = exec.Command("clip")
	case "linux": // Linux, needs xclip
		cmd = exec.Command("xclip", "-selection", "clipboard")
	default:
		return fmt.Errorf("not supported platform: %s", runtime.GOOS)
	}

	// Send string to command via STDIN
	cmd.Stdin = strings.NewReader(text)
	return cmd.Run()
}
