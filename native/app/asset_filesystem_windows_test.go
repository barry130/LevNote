//go:build windows

package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWindowsAssetPinsAllowDirectoryRename(t *testing.T) {
	directory := filepath.Join(t.TempDir(), "assets")
	if err := os.Mkdir(directory, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(directory, "image.png")
	if err := os.WriteFile(path, []byte("image"), 0600); err != nil {
		t.Fatal(err)
	}
	directoryPin, err := openAssetTestPin(directory)
	if err != nil {
		t.Fatal(err)
	}
	defer directoryPin.Close()
	filePin, err := openAssetTestPin(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := filePin.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(directory, directory+".moved"); err != nil {
		t.Fatal(err)
	}
}
