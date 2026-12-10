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

package update

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func InstallUpdate(installPath string) error {
	newPath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("get executable path: %w", err)
	}

	newPath, err = filepath.EvalSymlinks(newPath)
	if err != nil {
		return fmt.Errorf("resolve executable path: %w", err)
	}

	fmt.Printf("hello im the new executable and im at %s, and installing to %s", newPath, installPath)

	src, err := os.Open(newPath)
	if err != nil {
		return fmt.Errorf("open new executable: %w", err)
	}
	defer src.Close()

	installDir := filepath.Dir(installPath)

	tmp, err := os.CreateTemp(installDir, ".odamaster-update-*")
	if err != nil {
		return fmt.Errorf("create temporary executable: %w", err)
	}

	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)

	if _, err := io.Copy(tmp, src); err != nil {
		tmp.Close()
		return fmt.Errorf("copy new executable: %w", err)
	}

	info, err := os.Stat(installPath)
	if err != nil {
		return fmt.Errorf("stat installed executable: %w", err)
	}

	if err := tmp.Chmod(info.Mode().Perm()); err != nil {
		tmp.Close()
		return fmt.Errorf("set executable permissions: %w", err)
	}

	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("sync new executable: %w", err)
	}

	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close new executable: %w", err)
	}

	if err := os.Rename(tmpPath, installPath); err != nil {
		return fmt.Errorf("install new executable: %w", err)
	}

	return nil
}
