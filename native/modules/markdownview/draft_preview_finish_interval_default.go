//go:build !windows

package markdownview

import "time"

func draftPreviewDoubleClickInterval() time.Duration {
	return 500 * time.Millisecond
}
