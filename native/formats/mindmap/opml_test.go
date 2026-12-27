package mindmap

import (
	"bytes"
	"encoding/xml"
	"errors"
	"strings"
	"testing"
)

func opmlFixture(head, body string) []byte {
	return []byte(`<opml version="2.0"><head>` + head + `</head><body>` + body + `</body></opml>`)
}

func importedOPML(t *testing.T, data []byte) (*Node, []string) {
	t.Helper()
	result, err := ImportOPML(data, "文件名")
	if err != nil {
		t.Fatal(err)
	}
	doc, _, err := Parse(result.Data, ParseOptions{})
	if err != nil || doc.Layout != LayoutBoth || doc.Version != Version {
		t.Fatalf("draft is not a native map: %v", err)
	}
	return doc.Root, result.Warnings
}

func TestOPMLMultiRootUsesOrderedVisibleExpansion(t *testing.T) {
	// Expanding row 2 first makes B.1 row 3. Expanding row 1 last then
	// shifts both. Treating these as preorder indexes would expand A.1.
	const body = `<outline text="A"><outline text="A.1"><outline text="A.1.1"/></outline></outline>
		<outline text="B"><outline text="B.1"><outline text="B.1.1"/></outline></outline>`
	source := opmlFixture(`<title>分组 &amp; 备注</title><expansionState>2, 3, 1</expansionState>`, body)
	root, warnings := importedOPML(t, append([]byte{0xef, 0xbb, 0xbf}, source...))
	if root.Topic != "分组 & 备注" || len(root.Children) != 2 || len(warnings) != 0 {
		t.Fatalf("unexpected parent or warnings: %+v %v", root, warnings)
	}
	a, b := root.Children[0], root.Children[1]
	if a.Topic != "A" || a.Collapsed != nil || b.Topic != "B" || b.Collapsed != nil ||
		a.Children[0].Collapsed == nil || !*a.Children[0].Collapsed || b.Children[0].Collapsed != nil ||
		a.Children[0].Children[0].Topic != "A.1.1" {
		t.Fatalf("lost or wrongly folded branches: %+v %+v", a, b)
	}
	root, warnings = importedOPML(t, opmlFixture(`<expansionState>1,99</expansionState>`, body))
	if root.Topic != "文件名" || len(warnings) == 0 || root.Children[1].Collapsed != nil {
		t.Fatalf("invalid expansion partially applied: %+v %v", root, warnings)
	}
	root, warnings = importedOPML(t, opmlFixture("<expansionState>1</expansionState>",
		`<outline text="A" collapsed="true"><outline text="B"/></outline>`))
	if root.Collapsed == nil || *root.Collapsed || len(warnings) != 1 || !strings.Contains(warnings[0], "冲突") {
		t.Fatalf("stale extension overrode visible expansion: %+v %v", root, warnings)
	}
}

func TestOPMLRoundTripRetainsLiteralTextNotesAndHiddenChildren(t *testing.T) {
	const source = `{"format":"levnote.mindmap","version":1,"layout":"orgChart","future":5,
		"root":{"id":"r","topic":" <>&\"'🙂\t\r\n ","note":"第一行\r\n第二行\t ","children":[
			{"id":"a","topic":"折叠","collapsed":true,"children":[
				{"id":"a.1","topic":"","note":"","collapsed":false,"children":[{"id":"a.2","topic":"隐藏"}]}]},
			{"id":"b","topic":"展开","icons":["+"],"hyperLink":"private.md","extra":"secret",
			 "children":[{"id":"b.1","topic":"末尾"}]}]}}`
	result, err := ExportOPML([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	var external struct {
		Version   string `xml:"version,attr"`
		Expansion string `xml:"head>expansionState"`
		Outlines  []struct {
			Text string `xml:"text,attr"`
			Note string `xml:"urn:levnote:opml:1 note,attr"`
		} `xml:"body>outline"`
	}
	if err := xml.Unmarshal(result.Data, &external); err != nil {
		t.Fatal(err)
	}
	if external.Version != "2.0" || external.Expansion != "1,3" || len(external.Outlines) != 1 ||
		external.Outlines[0].Text != " <>&\"'🙂\t\r\n " || external.Outlines[0].Note != "第一行\r\n第二行\t " ||
		bytes.Contains(result.Data, []byte("private.md")) || bytes.Contains(result.Data, []byte("secret")) || len(result.Warnings) != 3 {
		t.Fatalf("wrong OPML or disclosure: %s %v", result.Data, result.Warnings)
	}
	root, warnings := importedOPML(t, result.Data)
	if root.Topic != external.Outlines[0].Text || root.Note == nil || *root.Note != external.Outlines[0].Note ||
		len(root.Children) != 2 || len(warnings) != 0 {
		t.Fatalf("bad root: %+v %v", root, warnings)
	}
	a, b := root.Children[0], root.Children[1]
	hidden := a.Children[0]
	if a.Collapsed == nil || !*a.Collapsed || hidden.Collapsed == nil || *hidden.Collapsed ||
		hidden.Topic != "" || hidden.Note == nil || *hidden.Note != "" || hidden.Children[0].Topic != "隐藏" ||
		b.Children[0].Topic != "末尾" || b.Collapsed != nil {
		t.Fatalf("lost fold or note presence: %+v %+v", hidden, b)
	}
}

func TestOPMLExternalOutlinesKeepNotesWithoutFollowingIncludes(t *testing.T) {
	const body = `<outline text="&lt;b&gt;正文&lt;/b&gt;" _note="备注 &amp; &quot;实体&quot;" type="include" url="https://example.org/remote.opml">
		<x:data xmlns:x="urn:unsupported"><outline text="extension"/></x:data>
		<outline text="本地" note=""/></outline>`
	for _, version := range []string{"1.0", "1.1", "2.0"} {
		data := bytes.Replace(opmlFixture(`<ownerName>作者</ownerName><expansionState/>`, body), []byte("2.0"), []byte(version), 1)
		root, warnings := importedOPML(t, data)
		if len(warnings) == 0 || root.Topic != "<b>正文</b>" || root.Note == nil || *root.Note != `备注 & "实体"` ||
			root.Collapsed == nil || !*root.Collapsed || len(root.Children) != 1 || root.Children[0].Topic != "本地" ||
			root.Children[0].Note == nil || *root.Children[0].Note != "" || root.HyperLink != nil {
			t.Fatalf("unsupported extensions imported as content or silently lost: %+v %v", root, warnings)
		}
	}
}

func TestOPMLMalformedInputNeverProducesPartialData(t *testing.T) {
	good := string(opmlFixture("", `<outline text="ok"/>`))
	for name, source := range map[string]string{
		"two documents":  good + good,
		"wrong root":     `<rss/>`,
		"version":        strings.Replace(good, "2.0", "3.0", 1),
		"head":           strings.Replace(good, "<head></head>", "", 1),
		"truncated":      good[:len(good)-1],
		"doctype":        `<!DOCTYPE opml SYSTEM "file:///bad">` + good,
		"directive":      `<?xml-stylesheet href="file:///bad"?>` + good,
		"missing text":   string(opmlFixture("", `<outline text="ok"/><outline title="no text"/>`)),
		"duplicate text": string(opmlFixture("", `<outline text="a" text="b"/>`)),
		"conflict":       string(opmlFixture("", `<outline text="a" note="x" _note="y"/>`)),
		"invalid bool":   string(opmlFixture("", `<outline text="a" collapsed="maybe"/>`)),
		"wrong nesting":  string(opmlFixture("", `<data><outline text="a"/></data>`)),
		"literal text":   string(opmlFixture("", `<outline text="a">text</outline>`)),
		"empty body":     string(opmlFixture("", "")),
		"invalid utf8":   string(opmlFixture("", "\xff")),
	} {
		t.Run(name, func(t *testing.T) {
			out, err := ImportOPML([]byte(source), "")
			if err == nil || out.Data != nil {
				t.Fatalf("accepted malformed input: %v %s", err, out.Data)
			}
		})
	}
	for _, source := range []string{`{}`, `{"format":"levnote.mindmap","version":1,"root":{"id":"r","topic":"\u0001"}}`} {
		if out, err := ExportOPML([]byte(source)); err == nil || out.Data != nil {
			t.Fatalf("invalid JSON map or XML control character accepted: %v", err)
		}
	}
}

func TestOPMLBoundsCoverInputOutputAndSynthesizedRoot(t *testing.T) {
	const leaf = `<outline text="x"/>`
	deep := strings.Repeat(`<outline text="x">`, opmlMaxDepth) + strings.Repeat(`</outline>`, opmlMaxDepth)
	for _, tree := range []string{deep, strings.Repeat(leaf, opmlMaxNodes-1)} {
		data := opmlFixture("", tree)
		draft, err := ImportOPML(data, "标题")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := ExportOPML(draft.Data); err != nil {
			t.Fatal(err)
		}
	}
	for _, data := range [][]byte{
		bytes.Repeat([]byte{' '}, OPMLMaxBytes+1),
		opmlFixture("", deep+leaf),
		opmlFixture("", `<outline text="root">`+deep+`</outline>`),
		opmlFixture("", strings.Repeat(leaf, opmlMaxNodes)),
		opmlFixture("", strings.Repeat(leaf, opmlMaxNodes+1)),
		opmlFixture("", `<outline text="`+strings.Repeat("x", OPMLMaxBytes-100)+`"/>`),
	} {
		if out, err := ImportOPML(data, ""); !errors.Is(err, ErrLimitExceeded) || out.Data != nil {
			t.Fatalf("import limit missing for %d bytes: %v", len(data), err)
		}
	}
	// JSON fits, but XML escaping plus the duplicated title would overflow.
	largeMap := `{"format":"levnote.mindmap","version":1,"root":{"id":"r","topic":"` + strings.Repeat("&", 500000) + `"}}`
	if out, err := ExportOPML([]byte(largeMap)); !errors.Is(err, ErrLimitExceeded) || out.Data != nil {
		t.Fatalf("expanded XML exceeded the byte budget: %v", err)
	}
}
