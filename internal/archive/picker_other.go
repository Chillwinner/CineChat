//go:build !windows

package archive

import (
	"bytes"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
)

// PickDirectory opens a native folder picker on macOS (osascript) or Linux (zenity/kdialog).
func PickDirectory(title string, initialDir string) (string, error) {
	if strings.TrimSpace(title) == "" {
		title = "Select Folder"
	}
	if runtime.GOOS == "darwin" {
		script := fmt.Sprintf(`POSIX path of (choose folder with prompt %q)`, title)
		cmd := exec.Command("osascript", "-e", script)
		var out bytes.Buffer
		cmd.Stdout = &out
		if err := cmd.Run(); err != nil {
			return "", nil // user cancelled
		}
		return strings.TrimSpace(out.String()), nil
	}
	if _, err := exec.LookPath("zenity"); err == nil {
		args := []string{"--file-selection", "--directory", "--title=" + title}
		if strings.TrimSpace(initialDir) != "" {
			args = append(args, "--filename="+strings.TrimRight(initialDir, "/")+"/")
		}
		cmd := exec.Command("zenity", args...)
		var out bytes.Buffer
		cmd.Stdout = &out
		if err := cmd.Run(); err != nil {
			return "", nil
		}
		return strings.TrimSpace(out.String()), nil
	}
	return "", fmt.Errorf("当前系统无图形化文件夹选择器，请直接在高级配置或挂载目录中指定路径")
}
