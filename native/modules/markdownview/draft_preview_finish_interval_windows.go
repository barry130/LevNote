//go:build windows

package markdownview

import (
	"syscall"
	"time"
)

var user32DoubleClickTime = syscall.NewLazyDLL("user32.dll").NewProc("GetDoubleClickTime")

func draftPreviewDoubleClickInterval() time.Duration {
	ms, _, _ := user32DoubleClickTime.Call()
	return time.Duration(ms) * time.Millisecond
}
