package document

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVersionDraftRestoresOriginalBytes(t *testing.T) {
	for _, test := range []struct {
		encoding Encoding
		bom      bool
		value    string
	}{
		{UTF8, false, ""},
		{UTF8, true, "空行\r\n\r\n🙂\r末尾"},
		{UTF16LE, true, "正文🙂\r\n第二段\n"},
		{UTF16BE, true, "中文\n换行\r\n"},
		{GBK, false, "费用\r\n本金\n利息"},
		{GB18030, false, "本金🙂\n费用\r\n"},
	} {
		t.Run(fmt.Sprintf("%s-BOM-%t", test.encoding, test.bom), func(t *testing.T) {
			config, dir := t.TempDir(), t.TempDir()
			original := filepath.Join(dir, "草稿.txt")
			raw, err := encode(test.value, test.encoding, test.bom)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(original, raw, 0600); err != nil {
				t.Fatal(err)
			}
			doc, err := OpenWithEncoding(original, test.encoding)
			if err != nil || doc.BeforeSaveVersion(config) != nil {
				t.Fatal("clean file produced a checkpoint", err)
			}
			if err := doc.Buffer.ReplaceUTF16(0, doc.Buffer.LenUTF16(), "已改"); err != nil {
				t.Fatal(err)
			}
			doc.Encoding, doc.BOM = UTF8, false
			archive := doc.BeforeSaveVersion(config)
			if archive == nil {
				t.Fatal("missing save checkpoint")
			}
			if err := doc.Save(); err != nil {
				t.Fatal(err)
			}
			if err := archive(); err != nil {
				t.Fatal(err)
			}
			history, err := LoadVersions(config, doc.Path)
			if err != nil || len(history) != 1 || history[0].Manual {
				t.Fatal("save record", len(history), err)
			}
			draft := history[0].Draft()
			if !draft.IsNew || draft.Path != "" || !draft.Dirty() || draft.Buffer.String() != test.value || draft.BOM != test.bom || draft.Encoding != test.encoding {
				t.Fatalf("incorrect draft: %+v", draft)
			}
			if err := draft.SaveAs(original); !errors.Is(err, ErrExists) {
				t.Fatal("existing file not protected", err)
			}
			copyPath := filepath.Join(dir, "副本.txt")
			if err := draft.SaveAs(copyPath); err != nil {
				t.Fatal(err)
			}
			if data, err := os.ReadFile(copyPath); err != nil || !bytes.Equal(data, raw) {
				t.Fatalf("historical bytes %x, expected %x (%v)", data, raw, err)
			}
			if data, err := os.ReadFile(original); err != nil || string(data) != "已改" {
				t.Fatalf("original changed: %x (%v)", data, err)
			}
		})
	}
}

func openVersionFixture(t *testing.T) (*Document, string, string) {
	t.Helper()
	config := t.TempDir()
	doc := New("正文")
	if err := doc.SaveAs(filepath.Join(t.TempDir(), "历史.md")); err != nil {
		t.Fatal(err)
	}
	archive, err := versionPath(config, doc.Path)
	if err != nil {
		t.Fatal(err)
	}
	return doc, config, archive
}

func TestVersionRotationAndDuplicates(t *testing.T) {
	doc, config, archive := openVersionFixture(t)
	create := func(body string) {
		t.Helper()
		if err := doc.Buffer.ReplaceUTF16(0, doc.Buffer.LenUTF16(), body); err != nil {
			t.Fatal(err)
		}
		if err := doc.CreateVersion(config); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < versionLimit+2; i++ {
		create(fmt.Sprint(i))
	}
	history, err := LoadVersions(config, doc.Path)
	if err != nil || len(history) != versionLimit || string(history[0].Content) != "13" || string(history[versionLimit-1].Content) != "2" {
		t.Fatal("record count rotation", len(history), err)
	}
	before, err := os.Stat(archive)
	if err != nil {
		t.Fatal(err)
	}
	create("13")
	after, err := os.Stat(archive)
	if err != nil || !os.SameFile(before, after) {
		t.Fatal("identical snapshot was republished", err)
	}
	doc.BOM = true
	create("13")
	history, err = LoadVersions(config, doc.Path)
	if err != nil || !history[0].BOM || history[1].BOM || string(history[1].Content) != "13" {
		t.Fatal("different encodings incorrectly merged", err)
	}
	for _, letter := range []string{"a", "b", "c"} {
		create(strings.Repeat(letter, versionSize))
	}
	if err := doc.Buffer.ReplaceUTF16(0, 0, "a"); err != nil {
		t.Fatal(err)
	}
	if err := doc.CreateVersion(config); err == nil {
		t.Fatal("oversize snapshot accepted")
	}
	history, err = LoadVersions(config, doc.Path)
	if err != nil || len(history) != versionTotal/versionSize || history[0].Content[0] != 'c' || history[2].Content[0] != 'a' {
		t.Fatal("aggregate size rotation", len(history), err)
	}
	if extra, err := os.ReadDir(filepath.Dir(archive)); err != nil || len(extra) != 1 {
		t.Fatal("leftover private state", extra, err)
	}
}

func TestVersionRefusesDamageWithoutReplacement(t *testing.T) {
	doc, config, archive := openVersionFixture(t)
	if err := doc.CreateVersion(config); err != nil {
		t.Fatal(err)
	}
	history, err := LoadVersions(config, doc.Path)
	if err != nil || len(history) != 1 || !history[0].Manual {
		t.Fatal("manual snapshot", err)
	}
	encodeArchive := func(path string, versions []Version) []byte {
		t.Helper()
		data, err := json.Marshal(versionArchive{path, versions})
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	original := encodeArchive(doc.Path, history)
	mismatch := encodeArchive(doc.Path+".other", history)
	history[0].Content[0] = 'x'
	for _, data := range [][]byte{
		[]byte("{}"), append(original, '1'), mismatch, encodeArchive(doc.Path, history),
		encodeArchive(doc.Path, make([]Version, versionLimit+1)),
		bytes.Replace(original, []byte("\"At\":"), []byte("\"Next\":1,\"At\":"), 1),
	} {
		if err := os.WriteFile(archive, data, 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadVersions(config, doc.Path); err == nil {
			t.Fatal("accepted damaged history")
		}
		if err := doc.CreateVersion(config); err == nil {
			t.Fatal("replaced damaged history")
		}
		if kept, err := os.ReadFile(archive); err != nil || !bytes.Equal(kept, data) {
			t.Fatal("lost original history", err)
		}
	}
}
