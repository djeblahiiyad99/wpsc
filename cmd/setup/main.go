package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func pause() {
	fmt.Println("\nPress Enter to exit...")
	reader := bufio.NewReader(os.Stdin)
	_, _ = reader.ReadString('\n')
}

func addToUserPath(targetDir string) error {
	psScript := fmt.Sprintf(`
$target = "%s"
$current = [Environment]::GetEnvironmentVariable("Path", "User")
if ([string]::IsNullOrWhiteSpace($current)) {
    [Environment]::SetEnvironmentVariable("Path", $target, "User")
} else {
    $parts = $current -split ";" | Where-Object { $_ -ne "" }
    if ($parts -notcontains $target) {
        $newPath = ($parts + $target) -join ";"
        [Environment]::SetEnvironmentVariable("Path", $newPath, "User")
    }
}
`, strings.ReplaceAll(targetDir, `"`, `""`))

	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", psScript)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%v (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Sync()
}

func main() {
	fmt.Println("=== WPScanner (wpsc) Installer ===")

	exeDir, err := os.Executable()
	if err != nil {
		fmt.Println("Error locating installer path:", err)
		pause()
		os.Exit(1)
	}
	baseDir := filepath.Dir(exeDir)

	sourceBinary := filepath.Join(baseDir, "wpsc.exe")
	if _, err := os.Stat(sourceBinary); err != nil {
		cwd, _ := os.Getwd()
		alt := filepath.Join(cwd, "wpsc.exe")
		if _, err2 := os.Stat(alt); err2 == nil {
			sourceBinary = alt
		} else {
			fmt.Println("Error: wpsc.exe not found next to setup. Build wpsc.exe first.")
			pause()
			os.Exit(1)
		}
	}

	localAppData := os.Getenv("LOCALAPPDATA")
	if localAppData == "" {
		localAppData = filepath.Join(os.Getenv("USERPROFILE"), "AppData", "Local")
	}

	installDir := filepath.Join(localAppData, "Programs", "WPScanner")
	destBinary := filepath.Join(installDir, "wpsc.exe")

	fmt.Println("Installing to:", installDir)
	if err := copyFile(sourceBinary, destBinary); err != nil {
		fmt.Println("Failed to copy wpsc.exe:", err)
		pause()
		os.Exit(1)
	}

	fmt.Println("Adding to User PATH...")
	if err := addToUserPath(installDir); err != nil {
		fmt.Println("Failed to update PATH:", err)
		pause()
		os.Exit(1)
	}

	fmt.Println("\nInstallation complete!")
	fmt.Println("Open a NEW Command Prompt (cmd) window and run: wpsc -h")
	pause()
}