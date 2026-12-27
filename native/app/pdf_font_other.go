//go:build !windows

package app

import "errors"

var errPDFWindowsFonts = errors.New("PDF 字体嵌入需要 Windows 系统字体和 FontSub")

func pdfFontDirectory() (string, error)              { return "", errPDFWindowsFonts }
func pdfFontSubset([]byte, []uint16) ([]byte, error) { return nil, errPDFWindowsFonts }
