package editor

import "context"

// ImageExportSource exposes only the direction and geometry of a ready image.
// The host owns the original bytes. A nil context means no image is ready.
// Changing direction or releasing the view cancels the returned context.
type ImageExportSource interface {
	ImageExportState() (ImageExportState, context.Context)
}

type ImageExportState struct {
	Format                    string
	SourceWidth, SourceHeight int
	Width, Height             int
	Orientation               uint8
	QuarterTurns              int
	CompressedBytes           int64
}
