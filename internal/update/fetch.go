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

// TODO: introduce some sort of release ordering so that mitm can't downgrade

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
)

var (
	manifestURL = "https://github.com/electricbrass/godamaster/releases/latest/download/release.json"
	publicKey   = `-----BEGIN PUBLIC KEY-----
MCowBQYDK2VwAyEApdj2DYUo3LKnRtCdiuIicEMMTUitysiu+bR0fR4WIFM=
-----END PUBLIC KEY-----`
)

const maxManifestSize = 1 << 20 // 1 MiB

var httpClient = &http.Client{
	Timeout: 30 * time.Second,
}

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

func get(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		url,
		nil,
	)

	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected HTTP status: %s", resp.Status)
	}

	data, err := io.ReadAll(
		io.LimitReader(resp.Body, maxManifestSize+1),
	)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if len(data) > maxManifestSize {
		return nil, fmt.Errorf("response exceeds maximum size")
	}

	return data, nil
}

func downloadRelease(ctx context.Context) ([]byte, []byte, error) {
	manifest, err := get(ctx, manifestURL)
	if err != nil {
		return nil, nil, fmt.Errorf("download manifest: %w", err)
	}

	signatureURL := strings.TrimSuffix(manifestURL, ".json") + ".sig"

	signature, err := get(ctx, signatureURL)
	if err != nil {
		return nil, nil, fmt.Errorf("download signature: %w", err)
	}

	return manifest, signature, nil
}

func downloadAsset(ctx context.Context, asset Asset) (string, error) {
	url := strings.TrimSuffix(manifestURL, "release.json") + asset.File

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", fmt.Errorf("create download request: %w", err)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("download asset: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected HTTP status: %s", resp.Status)
	}

	file, err := os.CreateTemp("", "godamaster-update-*.zip")
	if err != nil {
		return "", fmt.Errorf("create temporary file: %w", err)
	}

	path := file.Name()
	success := false

	defer func() {
		file.Close()
		if !success {
			os.Remove(path)
		}
	}()

	hash := sha256.New()

	size, err := io.Copy(
		io.MultiWriter(file, hash),
		io.LimitReader(resp.Body, asset.Size+1),
	)
	if err != nil {
		return "", fmt.Errorf("write downloaded asset: %w", err)
	}

	if size != asset.Size {
		return "", fmt.Errorf(
			"asset size mismatch: expected %d bytes, got %d",
			asset.Size, size,
		)
	}

	actualHash := hex.EncodeToString(hash.Sum(nil))
	if !strings.EqualFold(actualHash, asset.SHA256) {
		return "", errors.New("asset SHA-256 verification failed")
	}

	if err := file.Sync(); err != nil {
		return "", fmt.Errorf("sync downloaded asset: %w", err)
	}

	if err := file.Close(); err != nil {
		return "", fmt.Errorf("close downloaded asset: %w", err)
	}

	success = true
	return path, nil
}

func validSHA256(s string) bool {
	decoded, err := hex.DecodeString(s)
	return err == nil && len(decoded) == sha256.Size
}

func launchInstaller(stagingDir string) error {
	binary := filepath.Join(stagingDir, "odamaster")
	thisExe, err := os.Executable()
	if err != nil {
		return err
	}
	thisExe, err = filepath.EvalSymlinks(thisExe)
	if err != nil {
		return err
	}

	return syscall.Exec(
		binary,
		[]string{binary, "install-update", thisExe},
		os.Environ(),
	)
}

func FetchUpdate() (bool, error) {
	ctx := context.Background()

	manifest, signature, err := downloadRelease(ctx)
	if err != nil {
		return false, err
	}

	fmt.Printf("Manifest:\n%s\n", manifest)
	fmt.Printf("Signature:\n%s\n", signature)

	if err := verifySignature(manifest, signature); err != nil {
		return false, fmt.Errorf("verify manifest: %w", err)
	}

	fmt.Println("Verification succeeded")

	var release Manifest
	if err := json.Unmarshal(manifest, &release); err != nil {
		return false, fmt.Errorf("parse manifest: %w", err)
	}

	const schemaVersion = 1

	if release.SchemaVersion != schemaVersion {
		// TODO: tell users to manually update instead
		return false, fmt.Errorf(
			"unsupported manifest schema version: %d",
			release.SchemaVersion,
		)
	}

	fmt.Printf("%#v\n", release)

	assetKey := fmt.Sprintf("%s-%s", runtime.GOOS, runtime.GOARCH)

	asset, ok := release.Assets[assetKey]
	if !ok {
		return false, fmt.Errorf("no release available for platform %s", assetKey)
	}

	fmt.Printf("%#v\n", asset)

	if asset.File == "" {
		return false, fmt.Errorf("missing release file for platform %s", assetKey)
	}

	if asset.Size <= 0 {
		return false, errors.New("invalid asset size")
	}

	if !validSHA256(asset.SHA256) {
		return false, errors.New("invalid checksum")
	}

	path, err := downloadAsset(ctx, asset)
	if err != nil {
		return false, err
	}

	fmt.Printf("update downloaded to %s\n", path)

	exe, err := extractUpdate(path)
	if err != nil {
		return false, err
	}
	fmt.Printf("new executable at %s\n", exe)

	return true, launchInstaller(exe)
}

func extractUpdate(archivePath string) (string, error) {
	reader, err := zip.OpenReader(archivePath)
	if err != nil {
		return "", fmt.Errorf("open update archive: %w", err)
	}
	defer reader.Close()

	dir := strings.TrimSuffix(archivePath, ".zip")

	if err := os.Mkdir(dir, 0700); err != nil {
		return "", fmt.Errorf("create staging directory: %w", err)
	}

	success := false
	defer func() {
		if !success {
			os.RemoveAll(dir)
		}
	}()

	foundBinary := false

	for _, file := range reader.File {
		if file.Name != "odamaster" {
			continue
		}

		if foundBinary {
			return "", errors.New("duplicate executable in archive")
		}

		foundBinary = true

		if file.Mode()&os.ModeType != 0 {
			return "", errors.New("archive executable is not a regular file")
		}

		src, err := file.Open()
		if err != nil {
			return "", fmt.Errorf("open archive entry: %w", err)
		}

		dstPath := filepath.Join(dir, "odamaster")
		dst, err := os.OpenFile(
			dstPath,
			os.O_WRONLY|os.O_CREATE|os.O_EXCL,
			0755,
		)
		if err != nil {
			src.Close()
			return "", fmt.Errorf("create staged executable: %w", err)
		}

		_, copyErr := io.Copy(dst, src)
		srcErr := src.Close()
		dstErr := dst.Close()

		if copyErr != nil {
			return "", fmt.Errorf("extract executable: %w", copyErr)
		}
		if srcErr != nil {
			return "", fmt.Errorf("close archive entry: %w", srcErr)
		}
		if dstErr != nil {
			return "", fmt.Errorf("close staged executable: %w", dstErr)
		}

		foundBinary = true
	}

	if !foundBinary {
		return "", errors.New("archive does not contain an executable")
	}

	success = true
	return dir, nil
}
