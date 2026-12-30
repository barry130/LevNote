package text

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestUTF16RangeAcrossPieces(t *testing.T) {
	b := New(strings.Repeat("中文🙂a", 2100))
	if err := b.ReplaceUTF16(15, 80, "新增\r\n🙌"); err != nil {
		t.Fatal(err)
	}
	source := b.String()
	for _, at := range []int{0, 1, 9, 23, 27, 28, 57, 59, 4094, 4096, 4097, 8192, len(source) - 4, len(source) - 1, len(source)} {
		got, err := b.UTF16Range(at, len(source))
		if at < len(source) && !utf8.RuneStart(source[at]) {
			if err != ErrUTF8 {
				t.Fatal("accepted a partial rune", at)
			}
			if _, err := b.UTF16Range(0, at); err != ErrUTF8 {
				t.Fatal("accepted a partial final rune", at)
			}
			continue
		}
		if err != nil || got != (Range{UTF16Len(source[:at]), UTF16Len(source)}) {
			t.Fatalf("offset %d: %v %v", at, got, err)
		}
		start, end, err := b.ByteRange(got.Anchor, got.Head)
		if err != nil || start != at || end != len(source) {
			t.Fatal("failed inverse range", at, start, end, err)
		}
	}
	for _, r := range []Range{{1, 0}, {-1, 0}, {0, b.LenBytes() + 1}} {
		if _, err := b.UTF16Range(r.Anchor, r.Head); err != ErrRange {
			t.Fatal("accepted invalid bounds", r, err)
		}
	}
}

func TestFollowFieldHistory(t *testing.T) {
	const prefix, suffix = "头🙂\r\n", "\r\n尾"
	field, host := New("甲"), New(prefix+"甲"+suffix)
	start := UTF16Len(prefix)
	write := func(old, value string) {
		t.Helper()
		if err := field.ReplaceUTF16(0, field.LenUTF16(), value); err != nil {
			t.Fatal(err)
		}
		if err := host.ReplaceUTF16(start, start+UTF16Len(old), value); err != nil {
			t.Fatal(err)
		}
	}
	write("甲", "乙🙂")
	write("乙🙂", "丙")
	replay := func(redo bool, old, want string) {
		t.Helper()
		since := field.ChangeStamp()
		if redo && !field.Redo() || !redo && !field.Undo() {
			t.Fatal("missing local history")
		}
		span := Range{Anchor: start, Head: start + UTF16Len(old)}
		if !host.FollowFieldHistory(field, since, span, field.String()) || host.String() != prefix+want+suffix ||
			host.History().UndoDepth != field.History().UndoDepth || host.History().RedoDepth != field.History().RedoDepth {
			t.Fatalf("replay %t: host=%q field=%q", redo, host.String(), field.String())
		}
		if host.FollowFieldHistory(field, field.ChangeStamp(), span, want) {
			t.Fatal("a settled replay was counted twice")
		}
	}
	replay(false, "丙", "乙🙂")
	replay(false, "乙🙂", "甲")
	replay(true, "甲", "乙🙂")
	replay(true, "乙🙂", "丙")
	replay(false, "丙", "乙🙂")
	write("乙🙂", "新稿")
	if field.CanRedo() || host.CanRedo() {
		t.Fatal("editing after undo kept an obsolete redo")
	}
}

func TestFollowFieldHistoryRequiresExactTransaction(t *testing.T) {
	for _, scenario := range []string{"ordinary edit", "old field", "other field", "position", "span", "value", "group", "active", "reset", "intervening"} {
		t.Run(scenario, func(t *testing.T) {
			host, field := New("X原文Y"), New("原文")
			if scenario == "group" {
				if err := host.BeginGroup(); err != nil {
					t.Fatal(err)
				}
				if err := host.ReplaceUTF16(0, 1, "Z"); err != nil {
					t.Fatal(err)
				}
			}
			if err := host.ReplaceUTF16(1, 3, "新🙂"); err != nil {
				t.Fatal(err)
			}
			if scenario == "group" {
				host.EndGroup()
			}
			initial := field.ChangeStamp()
			if err := field.ReplaceUTF16(0, 2, "新🙂"); err != nil {
				t.Fatal(err)
			}
			stamp := field.ChangeStamp()
			span, value := Range{1, 4}, "原文"
			if scenario == "ordinary edit" {
				if err := field.ReplaceUTF16(0, 3, value); err != nil {
					t.Fatal(err)
				}
			} else if !field.Undo() {
				t.Fatal("missing field undo")
			}
			switch scenario {
			case "old field":
				stamp = initial
			case "other field":
				stamp = New("新🙂").ChangeStamp()
			case "position":
				span = Range{0, 3}
			case "span":
				span = Range{1, 2}
			case "value":
				value = "别处"
			case "active":
				if err := field.BeginGroup(); err != nil {
					t.Fatal(err)
				}
			case "reset":
				field.ResetHistory()
			case "intervening":
				if err := host.ReplaceUTF16(0, 1, "Z"); err != nil {
					t.Fatal(err)
				}
			}
			version, history, selection := host.Version(), host.History(), host.Selection()
			if host.FollowFieldHistory(field, stamp, span, value) || host.Version() != version ||
				host.History() != history || host.Selection() != selection {
				t.Fatal("unrelated or incomplete transaction moved host history")
			}
		})
	}
}
