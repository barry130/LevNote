//go:build !windows

package app

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"time"
)

func platformAssetIO() assetIO {
	return assetIO{
		now: func() (time.Time, error) { return time.Now(), nil },
		salt: func() ([16]byte, error) {
			var salt [16]byte
			_, err := rand.Read(salt[:])
			return salt, err
		},
		mkdirAll:  os.MkdirAll,
		lstat:     os.Lstat,
		createTmp: createOtherAssetTemp,
		link:      os.Link,
		readFile:  readAssetFile,
		syncDir: func(directory string) error {
			dir, err := os.Open(directory)
			if err != nil {
				return err
			}
			return errors.Join(dir.Sync(), dir.Close())
		},
		sameFile: os.SameFile,
		claim:    claimOtherAsset,
	}
}

func readAssetFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}

func openAssetTestPin(path string) (*os.File, error) {
	return os.Open(path)
}

func createOtherAssetTemp(directory string) (assetFile, error) {
	for attempt := 0; attempt < 32; attempt++ {
		var salt [16]byte
		if _, err := rand.Read(salt[:]); err != nil {
			return nil, err
		}
		file, err := os.OpenFile(filepath.Join(directory, ".levnote-a9-stage-"+hex.EncodeToString(salt[:])),
			os.O_RDWR|os.O_CREATE|os.O_EXCL, 0600)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		return file, err
	}
	return nil, os.ErrExist
}

func createAssetTestTemp(directory string) (*os.File, error) {
	file, err := createOtherAssetTemp(directory)
	if err != nil {
		return nil, err
	}
	return file.(*os.File), nil
}

func claimOtherAsset(path string, expectedFile os.FileInfo, directory string, expectedDirectory os.FileInfo) (*assetOwnedFile, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	parent, err := os.Open(directory)
	if err != nil {
		_ = file.Close()
		return nil, err
	}
	fileInfo, fileErr := file.Stat()
	parentInfo, parentErr := parent.Stat()
	if fileErr != nil || parentErr != nil || expectedFile == nil || expectedDirectory == nil ||
		!os.SameFile(fileInfo, expectedFile) || !os.SameFile(parentInfo, expectedDirectory) {
		_ = file.Close()
		_ = parent.Close()
		return nil, errors.Join(errors.New("图片资源身份已变化"), fileErr, parentErr)
	}
	current := func(path string) bool {
		live, statErr := os.Lstat(path)
		return statErr == nil && live.Mode()&os.ModeSymlink == 0 && os.SameFile(fileInfo, live)
	}
	owner := &assetOwnedFile{
		close: func() error { return errors.Join(file.Close(), parent.Close()) },
		remove: func() (assetRemoval, error) {
			if !current(path) {
				return assetRemoval{Path: path}, errors.New("图片资源身份已变化")
			}
			err := os.Remove(path)
			return assetRemoval{Removed: err == nil, Path: path}, err
		},
		publish: func(destination string, authorized func() bool) (assetPublishEvidence, error) {
			evidence := assetPublishEvidence{Publication: "not-published", Path: destination}
			liveParent, parentStatErr := os.Lstat(directory)
			if authorized == nil || !authorized() || !current(path) || parentStatErr != nil ||
				liveParent.Mode()&os.ModeSymlink != 0 || !os.SameFile(parentInfo, liveParent) {
				return evidence, errAssetMutationStale
			}
			liveParent, parentStatErr := os.Lstat(directory)
			if filepath.Dir(destination) != directory || parentStatErr != nil ||
				liveParent.Mode()&os.ModeSymlink != 0 || !os.SameFile(parentInfo, liveParent) {
				return evidence, errors.New("图片资源必须发布到其暂存目录")
			}
			if err := os.Link(path, destination); err != nil {
				return evidence, err
			}
			published, err := os.Open(destination)
			if err != nil {
				evidence.Publication = "unknown"
				return evidence, err
			}
			evidence.Publication = "published"
			evidence.Owner = &assetOwnedFile{
				close: func() error { return published.Close() },
				remove: func() (assetRemoval, error) {
					if !current(destination) {
						return assetRemoval{Path: destination}, errors.New("图片资源身份已变化")
					}
					err := os.Remove(destination)
					return assetRemoval{Removed: err == nil, Path: destination}, err
				},
			}
			return evidence, nil
		},
	}
	return owner, nil
}
