//go:build ignore

// The checked-in COFF resource keeps ordinary builds offline and CGO-free.
// Regenerate with MinGW windres on PATH, from the repository root:
//
//	./native/scripts/go.ps1 run ./cmd/levnote/icon_generate.go app/levnote.svg ../.localtools/icon_windows_amd64.syso
//	Copy-Item .localtools/icon_windows_amd64.syso native/cmd/levnote/
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image/png"
	"log"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/egoist/mygo/ui"
)

func main() {
	if len(os.Args) != 3 {
		log.Fatal("usage: icon_generate input.svg output.syso")
	}
	if err := generate(os.Args[1], os.Args[2]); err != nil {
		log.Fatal(err)
	}
}

func generate(input, output string) error {
	source, err := os.ReadFile(input)
	if err != nil {
		return err
	}
	mark := ui.MustParseSVG(source)
	sizes := []int{16, 20, 24, 32, 40, 48, 64, 96, 128, 256}
	// ICONDIR followed by one ICONDIRENTRY per PNG. A zero dimension
	// in the one-byte width and height fields denotes 256 pixels.
	const header, entry = 6, 16
	ico := make([]byte, header+entry*len(sizes))
	binary.LittleEndian.PutUint16(ico[2:], 1)
	binary.LittleEndian.PutUint16(ico[4:], uint16(len(sizes)))
	for i, size := range sizes {
		var data bytes.Buffer
		if err := png.Encode(&data, mark.Image(size, size, nil)); err != nil {
			return err
		}
		item := ico[header+i*entry:]
		item[0], item[1] = byte(size), byte(size)
		binary.LittleEndian.PutUint16(item[4:], 1)
		binary.LittleEndian.PutUint16(item[6:], 32)
		binary.LittleEndian.PutUint32(item[8:], uint32(data.Len()))
		binary.LittleEndian.PutUint32(item[12:], uint32(len(ico)))
		ico = append(ico, data.Bytes()...)
	}
	dir, err := os.MkdirTemp("", "levnote-icon-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if err := os.WriteFile(filepath.Join(dir, "levnote.ico"), ico, 0600); err != nil {
		return err
	}
	// MyGo loads resource 1 when registering its Windows window classes.
	outputPath, err := filepath.Abs(output)
	if err != nil {
		return err
	}
	cmd := exec.Command("windres", "-F", "pe-x86-64", "-J", "rc", "-O", "coff", "-o", outputPath)
	cmd.Dir = dir
	cmd.Stdin = bytes.NewBufferString("1 ICON \"levnote.ico\"\n")
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("windres: %w: %s", err, output)
	}
	return nil
}
