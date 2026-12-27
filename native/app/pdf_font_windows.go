package app

import (
	"bytes"
	"errors"
	"fmt"
	"path/filepath"
	"syscall"
	"unsafe"
)

// Resolve both the font directory and the system DLLs through Windows. Neither
// the document directory nor a user-supplied path participates in discovery.
func pdfWindowsDirectory(api string) (string, error) {
	proc := syscall.NewLazyDLL("kernel32.dll").NewProc(api)
	if err := proc.Find(); err != nil {
		return "", err
	}
	var path [syscall.MAX_PATH]uint16
	n, _, err := proc.Call(uintptr(unsafe.Pointer(&path[0])), uintptr(len(path)))
	if n == 0 || n >= uintptr(len(path)) {
		return "", fmt.Errorf("读取 Windows 系统目录失败：%w", err)
	}
	return syscall.UTF16ToString(path[:n]), nil
}

func pdfFontDirectory() (string, error) {
	root, err := pdfWindowsDirectory("GetSystemWindowsDirectoryW")
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "Fonts"), nil
}

// CreateFontPackage's three callbacks have exactly the C allocation ABI. Keep
// all temporary memory in the CRT and copy the returned standalone TTF once.
func pdfFontSubset(data []byte, glyphs []uint16) ([]byte, error) {
	if len(data) < 12 || len(data) > pdfMaxFontBytes || len(glyphs) == 0 || len(glyphs) > 65535 {
		return nil, errors.New("PDF 字体数据或字形数量超出限制")
	}
	system, err := pdfWindowsDirectory("GetSystemDirectoryW")
	if err != nil {
		return nil, err
	}
	fontsub, err := syscall.LoadDLL(filepath.Join(system, "fontsub.dll"))
	if err != nil {
		return nil, err
	}
	defer fontsub.Release()
	create, err := fontsub.FindProc("CreateFontPackage")
	if err != nil {
		return nil, err
	}
	crt, err := syscall.LoadDLL(filepath.Join(system, "msvcrt.dll"))
	if err != nil {
		return nil, err
	}
	defer crt.Release()
	malloc, err := crt.FindProc("malloc")
	if err != nil {
		return nil, err
	}
	realloc, err := crt.FindProc("realloc")
	if err != nil {
		return nil, err
	}
	free, err := crt.FindProc("free")
	if err != nil {
		return nil, err
	}
	const (
		subset     = 0x0001
		collection = 0x0004
		glyphList  = 0x0008
	)
	flags := uintptr(subset | glyphList)
	if string(data[:4]) == "ttcf" {
		flags |= collection
	}
	var result *byte
	var allocated, written uint32
	status, _, _ := create.Call(
		uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)), uintptr(unsafe.Pointer(&result)),
		uintptr(unsafe.Pointer(&allocated)), uintptr(unsafe.Pointer(&written)),
		flags, 0, 0, 0, 3, 1, // first face, standalone TTFCFP_SUBSET, all languages
		uintptr(unsafe.Pointer(&glyphs[0])), uintptr(len(glyphs)),
		malloc.Addr(), realloc.Addr(), free.Addr(), 0)
	if status != 0 {
		return nil, fmt.Errorf("Windows FontSub 返回错误 %d", status)
	}
	if result == nil {
		return nil, errors.New("Windows FontSub 未返回字体")
	}
	defer free.Call(uintptr(unsafe.Pointer(result)))
	if written == 0 || written > allocated || written > pdfMaxFontBytes {
		return nil, errors.New("Windows FontSub 返回的字体长度无效")
	}
	return bytes.Clone(unsafe.Slice(result, written)), nil
}
