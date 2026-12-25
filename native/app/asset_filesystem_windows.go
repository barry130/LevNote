//go:build windows

package app

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"
)

const (
	assetDeleteAccess         = 0x00010000
	assetAddFileAccess        = 0x00000002
	assetRenameInfoClassEx    = 65
	assetRenameInfoClass      = 10
	assetDispositionInfoClass = 4
	assetAlreadyExists        = syscall.Errno(183)
)

var (
	assetNtSetFileInformation = syscall.NewLazyDLL("ntdll.dll").NewProc("NtSetInformationFile")
	assetNtStatusToDosError   = syscall.NewLazyDLL("ntdll.dll").NewProc("RtlNtStatusToDosErrorNoTeb")
	assetSetFileInformation   = syscall.NewLazyDLL("kernel32.dll").NewProc("SetFileInformationByHandle")
)

type assetFileRenameInfo struct {
	flags          uint32
	rootDirectory  syscall.Handle
	fileNameLength uint32
	fileName       [syscall.MAX_PATH]uint16
}

type assetIOStatusBlock struct {
	status      uint32
	information uintptr
}

func platformAssetIO() assetIO {
	return assetIO{
		now: func() (time.Time, error) {
			return time.Now(), nil
		},
		salt: func() ([16]byte, error) {
			var salt [16]byte
			_, err := rand.Read(salt[:])
			return salt, err
		},
		mkdirAll: os.MkdirAll,
		lstat:    os.Lstat,
		createTmp: func(directory string) (assetFile, error) {
			return createWindowsAssetTemp(directory)
		},
		readFile: readAssetFile,
		syncDir: func(string) error {
			return errAssetDirectorySyncUnsupported
		},
		sameFile: os.SameFile,
		claim:    claimWindowsAsset,
		link: func(string, string) error {
			return errors.New("Windows 图片资源使用句柄原子改名发布")
		},
	}
}

func readAssetFile(path string) ([]byte, error) {
	pathPointer, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	handle, err := syscall.CreateFile(pathPointer, syscall.GENERIC_READ,
		syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE,
		nil, syscall.OPEN_EXISTING, syscall.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return nil, err
	}
	file := os.NewFile(uintptr(handle), path)
	if file == nil {
		_ = syscall.CloseHandle(handle)
		return nil, errors.New("无法读取图片资源文件")
	}
	info, statErr := file.Stat()
	if statErr != nil {
		return nil, errors.Join(statErr, file.Close())
	}
	if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
		return nil, errors.Join(errors.New("图片资源不是普通文件"), file.Close())
	}
	payload, readErr := io.ReadAll(file)
	return payload, errors.Join(readErr, file.Close())
}

func openAssetTestPin(path string) (*os.File, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return nil, errors.New("图片资源路径指向重解析点")
	}
	pathPointer, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	access := uint32(syscall.GENERIC_READ | assetDeleteAccess)
	share := uint32(syscall.FILE_SHARE_READ | syscall.FILE_SHARE_WRITE | syscall.FILE_SHARE_DELETE)
	flags := uint32(syscall.FILE_FLAG_OPEN_REPARSE_POINT)
	if info.IsDir() {
		access = syscall.GENERIC_READ | assetAddFileAccess
		share = syscall.FILE_SHARE_READ | syscall.FILE_SHARE_WRITE | syscall.FILE_SHARE_DELETE
		flags = 0
	}
	handle, err := syscall.CreateFile(pathPointer, access, share,
		nil, syscall.OPEN_EXISTING, syscall.FILE_FLAG_BACKUP_SEMANTICS|flags, 0)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(handle), path), nil
}

func createWindowsAssetTemp(directory string) (*os.File, error) {
	for attempt := 0; attempt < 32; attempt++ {
		var salt [16]byte
		if _, err := rand.Read(salt[:]); err != nil {
			return nil, err
		}
		name := ".levnote-a9-stage-" + hex.EncodeToString(salt[:])
		path := filepath.Join(directory, name)
		pathPointer, err := syscall.UTF16PtrFromString(path)
		if err != nil {
			return nil, err
		}
		handle, err := syscall.CreateFile(pathPointer,
			syscall.GENERIC_READ|syscall.GENERIC_WRITE|assetDeleteAccess,
			syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE,
			nil, syscall.CREATE_NEW, syscall.FILE_ATTRIBUTE_NORMAL|syscall.FILE_FLAG_OPEN_REPARSE_POINT, 0)
		if errors.Is(err, fs.ErrExist) || errors.Is(err, assetAlreadyExists) {
			continue
		}
		if err != nil {
			return nil, err
		}
		return os.NewFile(uintptr(handle), path), nil
	}
	return nil, fs.ErrExist
}

func createAssetTestTemp(directory string) (*os.File, error) {
	return createWindowsAssetTemp(directory)
}

func claimWindowsAsset(path string, expectedFile os.FileInfo, directory string, expectedDirectory os.FileInfo) (*assetOwnedFile, error) {
	file, err := openAssetTestPin(path)
	if err != nil {
		return nil, err
	}
	parent, err := openAssetTestPin(directory)
	if err != nil {
		_ = file.Close()
		return nil, err
	}
	fileInfo, fileErr := file.Stat()
	parentInfo, parentErr := parent.Stat()
	if fileErr != nil || parentErr != nil || expectedFile == nil || expectedDirectory == nil ||
		!os.SameFile(fileInfo, expectedFile) || !os.SameFile(parentInfo, expectedDirectory) ||
		fileInfo.Mode()&os.ModeSymlink != 0 || parentInfo.Mode()&os.ModeSymlink != 0 {
		_ = file.Close()
		_ = parent.Close()
		return nil, errors.Join(errors.New("图片资源身份已变化"), fileErr, parentErr)
	}
	currentPath := path
	current := func() bool {
		liveFile, fileStatErr := os.Lstat(currentPath)
		liveParent, parentStatErr := os.Lstat(directory)
		return fileStatErr == nil && parentStatErr == nil &&
			liveFile.Mode()&os.ModeSymlink == 0 && liveParent.Mode()&os.ModeSymlink == 0 &&
			os.SameFile(fileInfo, liveFile) && os.SameFile(parentInfo, liveParent)
	}
	owner := &assetOwnedFile{}
	owner.close = func() error {
		return errors.Join(file.Close(), parent.Close())
	}
	owner.remove = func() (assetRemoval, error) {
		var disposition = [1]byte{1}
		if err := assetSetHandleInformation(file, assetDispositionInfoClass, unsafe.Pointer(&disposition[0]), uint32(len(disposition))); err != nil {
			return assetRemoval{Path: currentPath}, err
		}
		return assetRemoval{Removed: true, Path: currentPath}, nil
	}
	owner.publish = func(destination string, authorized func() bool) (assetPublishEvidence, error) {
		evidence := assetPublishEvidence{Publication: "not-published", Path: destination}
		if authorized == nil || !authorized() || !current() || filepath.Dir(destination) != directory {
			return evidence, errAssetMutationStale
		}
		wideName, err := syscall.UTF16FromString(filepath.Base(destination))
		if err != nil {
			return evidence, err
		}
		if len(wideName) > syscall.MAX_PATH {
			return evidence, syscall.EINVAL
		}
		information := assetFileRenameInfo{
			rootDirectory:  syscall.Handle(parent.Fd()),
			fileNameLength: uint32((len(wideName) - 1) * 2),
		}
		copy(information.fileName[:], wideName)
		err = assetRenameWindowsFile(file, unsafe.Pointer(&information), uint32(unsafe.Sizeof(information)))
		if err != nil {
			return evidence, err
		}
		evidence.Publication = "published"
		evidence.Owner = owner
		evidence.StageConsumed = true
		currentPath = destination
		return evidence, nil
	}
	return owner, nil
}

func assetRenameWindowsFile(file *os.File, information unsafe.Pointer, size uint32) error {
	var status assetIOStatusBlock
	result, _, _ := assetNtSetFileInformation.Call(
		file.Fd(), uintptr(unsafe.Pointer(&status)), uintptr(information), uintptr(size), assetRenameInfoClassEx)
	if int32(result) >= 0 {
		return nil
	}
	var fallback assetIOStatusBlock
	result, _, _ = assetNtSetFileInformation.Call(
		file.Fd(), uintptr(unsafe.Pointer(&fallback)), uintptr(information), uintptr(size), assetRenameInfoClass)
	if int32(result) >= 0 {
		return nil
	}
	code, _, _ := assetNtStatusToDosError.Call(result)
	if code == 0 {
		return syscall.EINVAL
	}
	return syscall.Errno(code)
}

func assetSetHandleInformation(file *os.File, class uint32, information unsafe.Pointer, size uint32) error {
	result, _, callErr := assetSetFileInformation.Call(file.Fd(), uintptr(class), uintptr(information), uintptr(size))
	if result != 0 {
		return nil
	}
	if callErr != syscall.Errno(0) {
		return callErr
	}
	return syscall.EINVAL
}
