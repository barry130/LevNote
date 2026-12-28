package main

import (
	"bytes"
	"debug/pe"
	"image/png"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
)

// Test the linked Windows resource. A runtime SetIcon alone would leave
// Explorer and shortcuts with the default executable icon.
func TestWindowsIconMatchesWorkbench(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	file, err := pe.Open(executable)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	section := file.Section(".rsrc")
	if section == nil {
		t.Fatal("missing Windows resources")
	}
	resources, err := section.Data()
	if err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile("../../app/levnote.svg")
	if err != nil {
		t.Fatal(err)
	}
	mark := ui.MustParseSVG(source)
	for _, size := range []int{16, 20, 24, 32, 40, 48, 64, 96, 128, 256} {
		var data bytes.Buffer
		if err := png.Encode(&data, mark.Image(size, size, nil)); err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(resources, data.Bytes()) {
			t.Errorf("%dpx icon missing or outdated, regenerate with icon_generate.go", size)
		}
	}
}
