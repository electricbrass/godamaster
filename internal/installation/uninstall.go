// Copyright (C) 2026 Mia McMahill
//
// This program is free software; you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation; either version 2 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.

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
