//go:build !windows

package session

import (
	"errors"
	"os"
)

func validateDraftDirectoryPermissions(info os.FileInfo) error {
	if info.Mode().Perm()&0077 != 0 {
		return errors.New("recovery draft store permissions are too broad")
	}
	return nil
}

func verifyDraftFilePermissions(info os.FileInfo) error {
	if info.Mode().Perm() != 0600 {
		return errors.New("recovery draft file permissions are not private")
	}
	return nil
}

func syncDraftDirectory(path string) error {
	directory, err := os.Open(path)
	if err != nil {
		return err
	}
	defer directory.Close()
	return directory.Sync()
}
