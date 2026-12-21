//go:build windows

package archive

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// PickDirectory opens a native Windows folder picker dialog brought to the foreground.
// Returns ("", nil) if the user cancels the dialog.
func PickDirectory(title string, initialDir string) (string, error) {
	if strings.TrimSpace(title) == "" {
		title = "请选择文件夹"
	}
	esc := func(s string) string {
		return strings.ReplaceAll(s, "'", "''")
	}

	psScript := fmt.Sprintf(`
[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)
Add-Type -AssemblyName System.Windows.Forms
$owner = New-Object System.Windows.Forms.Form
$owner.TopMost = $true
$owner.StartPosition = 'CenterScreen'
$owner.Opacity = 0
$owner.ShowInTaskbar = $false
$owner.Show()
$owner.Activate()
$dlg = New-Object System.Windows.Forms.FolderBrowserDialog
$dlg.Description = '%s'
$dlg.ShowNewFolderButton = $false
$initDir = '%s'
if ($initDir -and (Test-Path -LiteralPath $initDir)) {
  $dlg.SelectedPath = $initDir
}
$res = $dlg.ShowDialog($owner)
$owner.Close()
$owner.Dispose()
if ($res -eq [System.Windows.Forms.DialogResult]::OK) {
  Write-Output $dlg.SelectedPath
}
`, esc(title), esc(strings.TrimSpace(initialDir)))

	cmd := exec.Command("powershell.exe", "-NoProfile", "-STA", "-Command", psScript)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("打开系统文件夹选择器失败: %v (%s)", err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(stdout.String()), nil
}
