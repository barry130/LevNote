package markdownview

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
)

func TestTypographyNativeActions(t *testing.T) {
	for _, tc := range []struct {
		label, want string
		mods        ui.Modifiers
		key         ui.Key
	}{
		{"下划线", "<u>标题🙂</u>", ui.Cmd, ui.KeyU},
		{"删除线", "~~标题🙂~~", ui.Alt | ui.Shift, ui.Key5},
		{"上标", "^标题🙂^", ui.Cmd | ui.Shift, ui.KeyEqual},
		{"下标", "~标题🙂~", ui.Cmd, ui.KeyEqual},
	} {
		t.Run(tc.label, func(t *testing.T) {
			buffer := text.New(inlineActionSource)
			v, tester, changes := inlineActionView(t, buffer)
			clickInlineButton(t, tester, tc.label)
			if buffer.String() != strings.Replace(inlineActionSource, "标题🙂", tc.want, 1) || *changes != 1 {
				t.Fatalf("action: %q, changes=%d, err=%v", buffer.String(), *changes, v.inlineActionError)
			}
			tester.Key(tc.mods, tc.key)
			if buffer.String() != inlineActionSource || *changes != 2 {
				t.Fatalf("toggle: %q, %v", buffer.String(), v.inlineActionError)
			}
			tester.Key(ui.Cmd, ui.KeyZ)
			if !strings.Contains(buffer.String(), tc.want) {
				t.Fatal("undo", buffer.String())
			}
		})
	}
}

func TestTypographyNativeBaseline(t *testing.T) {
	const source = "H~2~O m^2^ <u>重点</u> <kbd>Ctrl</kbd>"
	block := markdown.Parse(source).Blocks[0]
	parts := spans(source, 0, block.Inline, &ui.Theme{}, "mono")
	if len(parts) != 8 || parts[1].Text != "2" || parts[1].BaselineShift >= 0 || parts[1].Size <= 0 ||
		parts[3].BaselineShift <= 0 || parts[3].Size <= 0 || !parts[5].Underline || parts[7].Font != "mono" {
		t.Fatal(parts)
	}
}
