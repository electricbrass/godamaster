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

var (
	updateManifestURL = "https://github.com/electricbrass/godamaster/releases/latest/download/release.json"
	publicKey         = `-----BEGIN PUBLIC KEY-----
MCowBQYDK2VwAyEApdj2DYUo3LKnRtCdiuIicEMMTUitysiu+bR0fR4WIFM=
-----END PUBLIC KEY-----`
)

type Manifest struct {
	SchemaVersion int              `json:"schema_version"`
	Version       string           `json:"version"`
	Commit        string           `json:"commit"`
	CreatedAt     string           `json:"created_at"`
	Assets        map[string]Asset `json:"assets"`
}

type Asset struct {
	File   string `json:"file"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

func FetchUpdate() error   { return nil }
func InstallUpdate() error { return nil }
