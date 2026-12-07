package installation

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func disableService(name string) error {
	cmd := exec.Command("systemctl", "disable", "--now", name)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to disable %s: %s", name, output)
	}

	return nil
}

func Uninstall(deleteAll bool) error {
	if os.Geteuid() != 0 {
		return fmt.Errorf("this command must be run as root")
	}

	units := []string{
		"odamaster.service",
		"odamaster-update.timer",
		"odamaster-update.service",
	}

	for _, unit := range units {
		fmt.Printf("Disabling %s...\n", unit)
		if err := disableService(unit); err != nil {
			return err
		}
	}

	for _, unit := range units {
		path := filepath.Join("/etc/systemd/system", unit)

		fmt.Printf("Removing %s...\n", path)
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("failed to remove %s: %w", path, err)
		}
	}

	cmd := exec.Command("systemctl", "daemon-reload")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to reload systemd: %w", err)
	}

	if deleteAll {
		configDir := "/etc/odamaster"
		fmt.Printf("Removing %s...\n", configDir)
		if err := os.RemoveAll(configDir); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("failed to remove configuration: %w", err)
		}
	}

	exe := "/usr/local/bin/odamaster"
	fmt.Printf("Removing %s...\n", exe)
	if err := os.Remove(exe); err != nil {
		return fmt.Errorf("failed to remove executable: %w", err)
	}

	fmt.Println("Odamex Master Server uninstalled successfully.")

	return nil
}
