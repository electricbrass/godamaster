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

	return nil
}
