package markdownview

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/editor"
)

func imageReferenceAccess(t *testing.T, tester *ui.Tester, alt string) ui.AccessInfo {
	t.Helper()
	info, ok := tester.AccessByRole(ui.RoleLink, imageReferenceName(alt))
	if !ok || info.Bounds.W <= 0 || info.Bounds.H <= 0 {
		t.Fatalf("image reference missing %q: %+v texts=%q", alt, info, tester.Texts())
	}
	return info
}

func clickImageReference(t *testing.T, tester *ui.Tester, alt string) {
	t.Helper()
	rect, ok := tester.Find(imageReferenceName(alt))
	if !ok {
		t.Fatalf("image reference fragment missing %q", alt)
	}
	tester.ClickAtWith(ui.Cmd, rect.X+min(4, rect.W/2), rect.Y+rect.H/2)
}

func captureImageReference(t *testing.T, v *View, ordinal int) linkTarget {
	t.Helper()
	v.refresh()
	for _, row := range v.rows {
		block := v.doc.Blocks[row.block]
		inline := block.Inline
		if row.item >= 0 {
			inline = block.Items[row.item].Inline
		}
		for _, in := range inline {
			if in.Kind != markdown.InlineImage {
				continue
			}
			if ordinal > 0 {
				ordinal--
				continue
			}
			return linkTarget{buffer: v.host.Buffer, version: v.version, rowID: row.id,
				released: v.linkReleased, enclosing: row.span, kind: row.kind, inlineKind: in.Kind,
				syntax: text.Range{Anchor: text.UTF16Len(v.doc.Raw()[:in.Range.Start]), Head: text.UTF16Len(v.doc.Raw()[:in.Range.End])},
				item:   row.item >= 0, href: strings.Clone(in.Href)}
		}
	}
	t.Fatal("fixture has no image reference")
	return linkTarget{}
}

func TestImageReferenceNativePointerKeyboardSelectionReadonly(t *testing.T) {
	for _, readonly := range []bool{false, true} {
		t.Run(fmt.Sprint(readonly), func(t *testing.T) {
			const syntax = "![图片🙂](子目录/原%20图.png)"
			raw := "# 标题\r\n\r\n前文 " + syntax + " 后文 [普通链接](note.md)\r\n"
			buffer := text.New(raw)
			_ = buffer.SetSelection(buffer.LenUTF16()-2, 2)
			selection, history, version := buffer.Selection(), buffer.History(), buffer.Version()
			var opened []string
			changes := 0
			v := Adapter().Create(editor.Host{Buffer: buffer, ReadOnly: readonly, Changed: func() { changes++ },
				OpenReference: func(s string) { opened = append(opened, s) }}).(*View)
			tester := ui.NewTester(v.Draw, 720, 480)
			info := imageReferenceAccess(t, tester, "图片🙂")
			if info.Disabled || !info.Focusable || !strings.Contains(info.Description, "图片引用（不内嵌显示）") ||
				!strings.HasSuffix(info.Description, "子目录/原%20图.png") || !tester.HasText(syntax) {
				t.Fatal("reference metadata/raw text", info, tester.Texts())
			}
			rect, _ := tester.Find(info.Name)
			x, y := rect.X+4, rect.Y+rect.H/2
			tester.Press(x, y)
			tester.Move(rect.X+rect.W-4, y)
			tester.Release(rect.X+rect.W-4, y)
			tester.Command("copy")
			if tester.Clipboard() == "" || len(opened) != 0 || v.draft != nil {
				t.Fatal("plain pointer lost raw selection", tester.Clipboard(), opened)
			}
			tester.Advance(time.Second)
			clickImageReference(t, tester, "图片🙂")
			if len(opened) != 1 || opened[0] != "子目录/原%20图.png" {
				t.Fatal("pointer changed raw target", opened)
			}
			tester.Key(0, ui.KeyTab) // ordinary link remains in the same native focus route
			if !linkAccess(t, tester, "普通链接").Focused {
				t.Fatal("mixed link focus route changed")
			}
			tester.Key(ui.Shift, ui.KeyTab)
			if !imageReferenceAccess(t, tester, "图片🙂").Focused {
				t.Fatal("ShiftTab did not return to image")
			}
			tester.Key(0, ui.KeySpace)
			tester.Key(0, ui.KeyEnter)
			tester.KeyRepeat(0, ui.KeyEnter)
			tester.KeyRepeat(0, ui.KeyEnter)
			if len(opened) != 2 || buffer.String() != raw || buffer.Version() != version ||
				buffer.Selection() != selection || buffer.History() != history || changes != 0 {
				t.Fatal("held key/Space/navigation changed authority", opened, buffer.History())
			}
			tester.Advance(time.Second)
			tester.ClickAt(x, y)
			tester.ClickAt(x, y)
			if (v.draft != nil) == readonly || len(opened) != 2 {
				t.Fatal("plain doubleclick/readonly behavior", readonly, opened)
			}
			if !readonly && !strings.Contains(v.draft.Buffer.String(), syntax) {
				t.Fatal("block edit lost raw image syntax")
			}
		})
	}
}

func TestImageReferenceNarrowWrappedEmptyAndBoundedMetadata(t *testing.T) {
	alt := "中文🙂图片引用与原始路径换行以后仍然完整可读"
	syntax := "![" + alt + "](子目录/原图.png)"
	raw := "前文 " + syntax + " 后文\n\n![](empty.jpg)\n\n- [ ] task ![列表](list.png)\n"
	var opened []string
	v := Adapter().Create(editor.Host{Buffer: text.New(raw), OpenReference: func(s string) { opened = append(opened, s) }}).(*View)
	tester := ui.NewTester(v.Draw, 265, 480)
	info := imageReferenceAccess(t, tester, alt)
	first, _ := tester.Find(info.Name)
	if info.Bounds.H < first.H*2 || info.Bounds.X < 0 || info.Bounds.X+info.Bounds.W > 265 || !tester.HasText(syntax) {
		t.Fatal("narrow reference wrapping/raw text", info, first, tester.Texts())
	}
	tester.ClickAtWith(ui.Cmd, first.X+4, first.Y+first.H/2)
	tester.Advance(time.Second)
	tester.ClickAtWith(ui.Cmd, info.Bounds.X+4, info.Bounds.Y+info.Bounds.H-first.H/2)
	tester.Advance(time.Second)
	tester.ClickAtWith(ui.Cmd, info.Bounds.X+4, first.Y+first.H/2)
	if len(opened) != 2 || v.draft != nil {
		t.Fatal("wrapped fragments/gap route", opened)
	}
	if empty := imageReferenceAccess(t, tester, ""); empty.Name != "图片引用：（无替代文字）" || empty.Disabled {
		t.Fatal("empty alt not discoverable", empty)
	}
	tester.Advance(time.Second)
	clickImageReference(t, tester, "")
	clickImageReference(t, tester, "列表")
	if len(opened) != 4 || opened[2] != "empty.jpg" || opened[3] != "list.png" {
		t.Fatal("empty/list image target", opened)
	}
	if dir := os.Getenv("LEVNOTE_IMAGE_REFERENCE_CAPTURE_DIR"); dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		f, err := os.Create(filepath.Join(dir, "markdown-image-reference-265x480.png"))
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(f, tester.Image())
		_ = f.Close()
		if err != nil {
			t.Fatal(err)
		}
	}
	longAlt, longHref := strings.Repeat("中🙂", 80), strings.Repeat("目", 200)+".png"
	v = Adapter().Create(editor.Host{Buffer: text.New("![" + longAlt + "](" + longHref + ")"), OpenReference: func(s string) { opened = append(opened, s) }}).(*View)
	tester = ui.NewTester(v.Draw, 720, 640)
	info = imageReferenceAccess(t, tester, longAlt)
	if !strings.HasSuffix(info.Name, "…") || len(info.Name) > len("图片引用：")+131 ||
		!utf8.ValidString(info.Name) || !utf8.ValidString(info.Description) || len(info.Description) > 640 {
		t.Fatal("unbounded image metadata", info)
	}
	clickImageReference(t, tester, longAlt)
	if opened[len(opened)-1] != longHref {
		t.Fatal("target truncated", opened)
	}
	v.host.OpenReference = nil
	tester.Frame()
	if info = imageReferenceAccess(t, tester, longAlt); !info.Disabled || info.Focusable ||
		info.Description != imageReferenceNoHost || !tester.HasText("〔图片引用不可用〕") {
		t.Fatal("missing host not explicit", info)
	}
}

func TestImageReferenceSharedBudgetsAndLiteralFallback(t *testing.T) {
	for _, count := range []int{16, 17} {
		var source, visible strings.Builder
		for i := 0; i < count; i++ {
			if i%2 == 0 {
				fmt.Fprintf(&source, "![图%d](p%d.png) ", i, i)
				fmt.Fprintf(&visible, "![图%d](p%d.png) ", i, i)
			} else {
				fmt.Fprintf(&source, "[文%d](p%d.txt) ", i, i)
				fmt.Fprintf(&visible, "文%d ", i)
			}
		}
		v := Adapter().Create(editor.Host{Buffer: text.New(source.String()), OpenReference: func(string) { t.Fatal("draw opened reference") }}).(*View)
		tester := ui.NewTester(v.Draw, 720, 480)
		_, active := tester.AccessByRole(ui.RoleLink, "")
		if active != (count == 16) || tester.HasText(denseLinkGuidance) != (count == 17) || !tester.HasText(visible.String()) {
			t.Fatal("mixed control budget or raw fallback", count, tester.Texts())
		}
	}
	for _, count := range []int{64, 65} {
		raw := "![图](p.png) " + strings.Repeat("**格式** ", count-1)
		v := Adapter().Create(editor.Host{Buffer: text.New(raw), OpenReference: func(string) {}}).(*View)
		tester := ui.NewTester(v.Draw, 265, 480)
		_, active := tester.AccessByRole(ui.RoleLink, "")
		if active != (count == 64) || tester.HasText(styledLinkGuidance) != (count == 65) || !tester.HasText("![图](p.png)") {
			t.Fatal("shared span budget", count, tester.Texts())
		}
	}
	oversize := "![大图](" + strings.Repeat("x", 4097) + ")"
	v := Adapter().Create(editor.Host{Buffer: text.New(oversize)}).(*View)
	tester := ui.NewTester(v.Draw, 265, 480)
	if _, active := tester.AccessByRole(ui.RoleLink, ""); active || !tester.HasText(oversize) || len(v.Warnings()) == 0 {
		t.Fatal("oversized image must be warned literal, not a disabled partial action")
	}
	if tester.FramePending() {
		t.Fatal("literal fallback did not settle")
	}
}

func TestImageReferenceOwnedSyntaxAndOuterLinkRemainLiteral(t *testing.T) {
	const image = "![图](inside.png)"
	raw := "`" + image + "`\n\n**" + image + "**\n\n*" + image + "*\n\n" +
		"| H |\n|---|\n| " + image + " |\n\n[" + image + "](outer.md)\n"
	var opened []string
	v := Adapter().Create(editor.Host{Buffer: text.New(raw), OpenReference: func(s string) { opened = append(opened, s) }}).(*View)
	tester := ui.NewTester(v.Draw, 720, 640)
	if _, exists := tester.AccessByRole(ui.RoleLink, imageReferenceName("图")); exists {
		t.Fatal("image inside another syntax owner became an independent control")
	}
	if !tester.HasText(image) || v.host.Buffer.String() != raw {
		t.Fatal("nonrecursive owners lost original image syntax", tester.Texts())
	}
	clickLink(t, tester, image)
	if len(opened) != 1 || opened[0] != "outer.md" || v.host.Buffer.String() != raw {
		t.Fatal("outer ordinary link semantics changed", opened)
	}
}

func TestImageReferenceMappedIdentityAndKind(t *testing.T) {
	for _, action := range []string{"unchanged", "prefix", "duplicate-prefix", "href", "image-to-link", "buffer", "release", "open-fence", "restore", "foreign-group"} {
		t.Run(action, func(t *testing.T) {
			raw := "![相同](first.png)\r\n\r\n- [ ] ![相同](second.png)\r\n"
			buffer := text.New(raw)
			var opened []string
			v := Adapter().Create(editor.Host{Buffer: buffer, OpenReference: func(s string) { opened = append(opened, s) }}).(*View)
			target := captureImageReference(t, v, 1)
			success := action == "unchanged" || action == "prefix" || action == "duplicate-prefix"
			switch action {
			case "prefix":
				_ = buffer.ReplaceUTF16(0, 0, "# 新🙂\r\n\r\n")
			case "duplicate-prefix":
				_ = buffer.ReplaceUTF16(0, 0, "![相同](wrong.png)\r\n\r\n")
			case "href":
				_ = buffer.ReplaceUTF16(target.syntax.End()-11, target.syntax.End()-1, "other0.png")
			case "image-to-link":
				_ = buffer.ReplaceUTF16(target.syntax.Start(), target.syntax.Start()+1, "")
			case "buffer":
				v.host.Buffer = text.New(raw)
			case "release":
				v.Release()
			case "open-fence":
				_ = buffer.ReplaceUTF16(0, 0, "```\n")
			case "restore":
				buffer.Restore(buffer.Snapshot())
			case "foreign-group":
				_ = buffer.BeginGroup()
			}
			before, selection, history := v.host.Buffer.String(), v.host.Buffer.Selection(), v.host.Buffer.History()
			err := v.activateLink(target)
			if success && (err != nil || len(opened) != 1 || opened[0] != "second.png") ||
				!success && (err == nil || len(opened) != 0) {
				t.Fatal("captured image identity", err, opened)
			}
			if v.host.Buffer.String() != before || v.host.Buffer.Selection() != selection || v.host.Buffer.History() != history {
				t.Fatal("activation changed authority")
			}
		})
	}
	// Explicitly exercise the kind gate with equal ranges/target; edit mapping
	// alone cannot distinguish a stale descriptor from a different inline kind.
	v := Adapter().Create(editor.Host{Buffer: text.New("![图](same.png)")}).(*View)
	target := captureImageReference(t, v, 0)
	doc := markdown.Parse("![图](same.png)")
	doc.Blocks[0].Inline[0].Kind = markdown.InlineLink
	if findLink(doc, target.enclosing, target.syntax, target) {
		t.Fatal("same-range wrong kind accepted")
	}
}

func TestImageReferenceNativeGestureCancellationStaleAndRepeat(t *testing.T) {
	for _, action := range []string{"cancel", "modifier-loss", "scroll", "owner", "release", "href", "kind", "repeat"} {
		t.Run(action, func(t *testing.T) {
			buffer := text.New("![图](first.png)\n\n" + headingFixture(100))
			var opened []string
			v := Adapter().Create(editor.Host{Buffer: buffer, OpenReference: func(s string) { opened = append(opened, s) }}).(*View)
			var once func()
			tester := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().ObserveInput(func(event ui.InputEvent) {
					if event.Kind == ui.InputPointerDown && once != nil {
						fn := once
						once = nil
						fn()
					}
				}).Children(func() { v.Draw(c) })
			}, 265, 480)
			rect, _ := tester.Find(imageReferenceName("图"))
			x, y := rect.X+4, rect.Y+rect.H/2
			switch action {
			case "cancel":
				once = tester.CancelPress
			case "modifier-loss":
				once = func() { tester.Release(x, y) }
			case "scroll":
				once = func() { tester.Scroll(x, y, 0, 2200) }
			case "owner":
				once = func() { v.host.Buffer = text.New("![图](wrong.png)\n") }
			case "release":
				once = v.Release
			case "href":
				once = func() { _ = buffer.ReplaceUTF16(6, 11, "other") }
			case "kind":
				once = func() { _ = buffer.ReplaceUTF16(0, 1, "") }
			}
			tester.ClickAtWith(ui.Cmd, x, y)
			if action == "repeat" {
				tester.ClickAtWith(ui.Cmd, x, y)
				if len(opened) != 1 || opened[0] != "first.png" {
					t.Fatal("rapid continuation opened twice", opened)
				}
			} else if len(opened) != 0 {
				t.Fatal("canceled/stale image opened", opened)
			}
			if v.linkActivation.buffer != nil || v.draft != nil || tester.FramePending() {
				t.Fatal("gesture/source retained or not settled")
			}
		})
	}
}

func TestImageReferenceKeyboardPrefixAndSynchronousRelease(t *testing.T) {
	buffer := text.New("![图](original.png)\n\n" + headingFixture(80))
	var v *View
	var opened []string
	v = Adapter().Create(editor.Host{Buffer: buffer, OpenReference: func(s string) { opened = append(opened, s); v.Release() }}).(*View)
	armed := false
	tester := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().ObserveInput(func(event ui.InputEvent) {
			if armed && event.Kind == ui.InputKeyDown && event.Key == ui.KeyEnter {
				armed = false
				_ = buffer.ReplaceUTF16(0, 0, "![图](wrong.png)\n\n# 新🙂\n\n")
			}
		}).Children(func() { v.Draw(c) })
	}, 265, 480)
	for i := 0; i < 10 && !imageReferenceAccess(t, tester, "图").Focused; i++ {
		tester.Key(0, ui.KeyTab)
	}
	if !imageReferenceAccess(t, tester, "图").Focused {
		t.Fatal("image not keyboard reachable")
	}
	oldList := v.list
	armed = true
	tester.Key(0, ui.KeyEnter)
	if len(opened) != 1 || opened[0] != "original.png" || v.list == oldList || tester.FramePending() {
		t.Fatal("keyboard prefix mapping/reentrant release", opened)
	}
}

func TestImageReferenceComposeFlushAndConflict(t *testing.T) {
	for _, mode := range []string{"other", "same", "conflict"} {
		t.Run(mode, func(t *testing.T) {
			raw := "# 标题\r\n\r\n- [ ] task ![图](target.png)\r\n- second\r\n"
			buffer := text.New(raw)
			var opened []string
			var reported error
			v := Adapter().Create(editor.Host{Buffer: buffer, OpenReference: func(s string) { opened = append(opened, s) }, Report: func(err error) { reported = err }}).(*View)
			tester := ui.NewTester(v.Draw, 720, 640)
			if mode == "same" {
				beginDraft(t, v, tester, "task ![图](target.png)")
			} else {
				beginDraft(t, v, tester, "标题")
			}
			tester.Command("selectAll")
			composition := "中文🙂"
			if mode == "same" {
				composition = "- [ ] changed ![图](target.png)\r\n- second\r\n"
			}
			tester.Compose(composition, 3)
			if mode == "conflict" {
				_ = buffer.ReplaceUTF16(2, 4, "外部")
			}
			before := buffer.String()
			clickImageReference(t, tester, "图")
			if mode == "other" {
				if len(opened) != 1 || opened[0] != "target.png" || reported != nil || !strings.Contains(buffer.String(), "# 中文🙂") || buffer.History().UndoDepth != 1 {
					t.Fatal("other draft flush", opened, reported)
				}
				if !buffer.Undo() || buffer.String() != raw {
					t.Fatal("image action added undo")
				}
			} else if mode == "same" {
				if len(opened) != 0 || !errors.Is(reported, errLinkStale) || !strings.Contains(buffer.String(), "changed") {
					t.Fatal("same field silently retargeted", opened, reported)
				}
			} else if len(opened) != 0 || !errors.Is(reported, errDraftConflict) || buffer.String() != before || v.draft == nil || v.draft.Buffer.String() != composition {
				t.Fatal("conflict lost draft", opened, reported)
			}
		})
	}
}

type a9ResourceRun struct {
	owner       editor.View
	request     editor.ResourceRequest
	complete    func(*editor.ResourceResult, error)
	provider    *a9ControlledResourceProvider
	charge      int
	cancelCalls int
	canceled    bool
	released    bool
}

type a9ControlledResourceProvider struct {
	mounted     editor.View
	targetLease *editor.ResourceLease
	mountLease  *editor.ResourceLease
	inputLease  *editor.ResourceLease
	issued      map[*editor.ResourceLease]bool
	targetKey   string
	runs        []*a9ResourceRun
	attempts    int
	starts      int
	timeouts    int
	cancelHook  func(*a9ResourceRun)
	used        int
	limit       int
	nextCharge  int
}

type a9ResourceFixture struct {
	view     *View
	buffer   *text.Buffer
	provider *a9ControlledResourceProvider
	changed  int
	reports  int
	reported error
}

func newA9ResourceFixture(source string) *a9ResourceFixture {
	fixture := &a9ResourceFixture{buffer: text.New(source)}
	fixture.provider = new(a9ControlledResourceProvider)
	fixture.provider.issueLifecycleLeases()
	fixture.view = Adapter().Create(editor.Host{
		Buffer: fixture.buffer,
		Path:   "/fixture/note.md",
		Changed: func() {
			fixture.changed++
		},
		Report: func(err error) {
			fixture.reports++
			fixture.reported = err
		},
	}).(*View)
	fixture.view.host.BeginResource = fixture.provider.begin
	fixture.provider.mounted = fixture.view
	fixture.view.refresh()
	return fixture
}

func (p *a9ControlledResourceProvider) issueLease() *editor.ResourceLease {
	if p.issued == nil {
		p.issued = make(map[*editor.ResourceLease]bool)
	}
	lease := editor.NewResourceLease()
	p.issued[lease] = true
	return lease
}

func (p *a9ControlledResourceProvider) issueLifecycleLeases() {
	p.targetKey = "B"
	p.targetLease = p.issueLease()
	p.mountLease = p.issueLease()
	p.inputLease = p.issueLease()
}

func (p *a9ControlledResourceProvider) retireLease(lease *editor.ResourceLease) {
	if lease != nil {
		p.issued[lease] = false
	}
}

func (p *a9ControlledResourceProvider) rotateTarget(key string) {
	p.retireLease(p.targetLease)
	p.targetKey = key
	p.targetLease = p.issueLease()
}

func (p *a9ControlledResourceProvider) rotateMount() {
	p.retireLease(p.mountLease)
	p.mountLease = p.issueLease()
}

func (p *a9ControlledResourceProvider) rotateInput() {
	p.retireLease(p.inputLease)
	p.inputLease = p.issueLease()
}

func (p *a9ControlledResourceProvider) signs(identity editor.ResourceIdentity, source string, selections text.SelectionSet) editor.ResourceRequest {
	identity.Operation = p.issueLease()
	identity.TargetLease = p.targetLease
	identity.MountLease = p.mountLease
	identity.InputLease = p.inputLease
	return editor.NewResourceRequest(identity, source, "captured-payload", "image/png", selections)
}

func (p *a9ControlledResourceProvider) issuedAndCurrent(identity editor.ResourceIdentity) bool {
	return p.issued[identity.Operation] && p.issued[identity.TargetLease] &&
		p.issued[identity.MountLease] && p.issued[identity.InputLease] &&
		identity.TargetLease == p.targetLease && identity.MountLease == p.mountLease &&
		identity.InputLease == p.inputLease
}

func (p *a9ControlledResourceProvider) begin(
	owner editor.View,
	request editor.ResourceRequest,
	complete func(*editor.ResourceResult, error),
) (func(), error) {
	p.attempts++
	identity := request.Identity()
	if owner == nil || owner != p.mounted || !p.issuedAndCurrent(identity) {
		return nil, markdownResourceFailure(editor.ResourceStaleOwner, "capture", errMarkdownResourceStale)
	}
	charge := p.nextCharge
	p.nextCharge = 0
	if p.limit > 0 && p.used+charge > p.limit {
		p.retireLease(identity.Operation)
		return nil, markdownResourceFailure(editor.ResourceBusy, "reserve", errMarkdownResourceStale)
	}
	run := &a9ResourceRun{owner: owner, request: request, complete: complete, provider: p, charge: charge}
	p.runs = append(p.runs, run)
	p.starts++
	p.used += charge
	return func() {
		if run.canceled {
			return
		}
		run.canceled = true
		run.cancelCalls++
		p.retireLease(run.request.Identity().Operation)
		if p.cancelHook != nil {
			p.cancelHook(run)
		}
	}, nil
}

func (run *a9ResourceRun) deliver(result *editor.ResourceResult, err error) {
	if err == nil {
		identity := run.request.Identity()
		provider := run.provider
		if run.owner != provider.mounted || !provider.issuedAndCurrent(identity) {
			err = markdownResourceFailure(editor.ResourceStaleOwner, "dispatch", errMarkdownResourceStale)
		}
	}
	run.provider.retireLease(run.request.Identity().Operation)
	run.complete(result, err)
}

func (run *a9ResourceRun) logicalTimeout() {
	run.provider.timeouts++
	run.provider.retireLease(run.request.Identity().Operation)
	run.complete(nil, markdownResourceFailure(editor.ResourceTimeout, "wait", context.DeadlineExceeded))
}

func (f *a9ResourceFixture) request() editor.ResourceRequest {
	buffer := f.buffer
	source := buffer.String()
	identity := editor.ResourceIdentity{
		Buffer:              buffer,
		Policy:              editor.ResourcePolicyID,
		Path:                f.view.host.Path,
		Name:                "note.md",
		Encoding:            "UTF-8",
		Mode:                "preview",
		Adapter:             "markdown",
		Baseline:            "baseline-1",
		BlockID:             f.provider.targetKey,
		ReadOnly:            f.view.host.ReadOnly,
		MountEpoch:          1,
		AdapterGeneration:   1,
		Version:             buffer.Version(),
		SelectionGeneration: buffer.SelectionGeneration(),
		Stamp:               buffer.ChangeStamp(),
		ByteRange:           editor.ResourceRange{Start: 0, End: len(source)},
		UTF16Range:          editor.ResourceRange{Start: 0, End: text.UTF16Len(source)},
		SourceSHA256:        sha256.Sum256([]byte(source)),
		SyntaxSHA256:        sha256.Sum256([]byte(source)),
	}
	return f.provider.signs(identity, source, buffer.SelectionSet())
}

func a9ResourceResult(run *a9ResourceRun, payload string) *editor.ResourceResult {
	return editor.NewResourceResult(run.request.Identity(), payload, "image/png", nil, func() {
		if run.released {
			return
		}
		run.released = true
		run.provider.used -= run.charge
	})
}

func (f *a9ResourceFixture) begin(
	request editor.ResourceRequest,
	present func(*editor.ResourceResult),
	disclose func(error),
) (func(), *a9ResourceRun, error) {
	cancel, err := f.view.beginImageReferenceResource(request, present, disclose)
	if err != nil {
		return nil, nil, err
	}
	return cancel, f.provider.runs[len(f.provider.runs)-1], nil
}

func TestA9ResourceRequestRequiresCurrentMountedOwner(t *testing.T) {
	f := newA9ResourceFixture("![图](image.png)\n")
	request := f.request()
	starts := f.provider.starts

	begin := f.view.host.BeginResource
	f.view.host.BeginResource = nil
	if _, err := f.view.beginImageReferenceResource(request, nil, nil); err == nil || f.provider.starts != starts {
		t.Fatal("missing provider started work", err, f.provider.starts)
	}
	f.view.host.BeginResource = begin

	identity := request.Identity()
	identity.MountLease = nil
	incomplete := editor.NewResourceRequest(identity, request.Source(), request.Payload(), request.MIME(), request.Selections())
	if _, err := f.view.beginImageReferenceResource(incomplete, nil, nil); err == nil || f.provider.starts != starts {
		t.Fatal("incomplete captured authority reached provider", err, f.provider.starts)
	}
	for _, field := range []string{"operation", "target", "mount", "input"} {
		forgedIdentity := request.Identity()
		forged := editor.NewResourceLease()
		switch field {
		case "operation":
			forgedIdentity.Operation = forged
		case "target":
			forgedIdentity.TargetLease = forged
		case "mount":
			forgedIdentity.MountLease = forged
		case "input":
			forgedIdentity.InputLease = forged
		}
		forgedRequest := editor.NewResourceRequest(forgedIdentity, request.Source(), request.Payload(), request.MIME(), request.Selections())
		if _, err := f.view.beginImageReferenceResource(forgedRequest, nil, nil); err == nil || f.provider.starts != starts {
			t.Fatal("caller-forged lease reached an admitted run", field, err, f.provider.starts)
		}
	}

	foreign := Adapter().Create(editor.Host{Buffer: text.New("![图](image.png)\n"), Path: f.view.host.Path}).(*View)
	f.provider.mounted = foreign
	if _, err := f.view.beginImageReferenceResource(request, nil, nil); err == nil || f.provider.starts != starts {
		t.Fatal("foreign mounted owner started work", err, f.provider.starts)
	}
	f.provider.mounted = f.view

	cancel, run, err := f.begin(request, nil, nil)
	if err != nil || run == nil || f.provider.starts != starts+1 {
		t.Fatal("complete request from current owner refused", err, f.provider.starts)
	}
	cancel()
	if !run.canceled || run.cancelCalls != 1 {
		t.Fatal("request cancellation was not bound to its own run", run)
	}

	f.view.Release()
	if _, err := f.view.beginImageReferenceResource(request, nil, nil); err == nil || f.provider.starts != starts+1 {
		t.Fatal("released owner started work", err, f.provider.starts)
	}
}

func TestA9ResourceRequestRejectsBufferStampAndSelectionABA(t *testing.T) {
	for _, transition := range []string{"same-bytes-new-buffer", "restore-baseline", "selection-aba", "operation-lease-retired", "input-lease-retired", "mount-lease-retired", "target-lease-retired", "target-b-a-b"} {
		f := newA9ResourceFixture("甲🙂![图](image.png)尾\r\n")
		request := f.request()
		accepted, released := 0, 0
		_, run, err := f.begin(request, func(result *editor.ResourceResult) {
			accepted++
			result.Release()
		}, nil)
		if err != nil {
			t.Fatal("start", transition, err)
		}
		result := editor.NewResourceResult(request.Identity(), "pixels", "image/png", nil, func() { released++ })
		switch transition {
		case "same-bytes-new-buffer":
			f.view.host.Buffer = text.New(f.buffer.String())
			f.view.refresh()
		case "restore-baseline":
			baseline := f.buffer.Snapshot()
			_ = f.buffer.ReplaceUTF16(0, 0, "x")
			f.buffer.Restore(baseline)
			f.view.refresh()
		case "selection-aba":
			before := f.buffer.Selection()
			_ = f.buffer.SetSelection(1, 1)
			_ = f.buffer.SetSelection(before.Anchor, before.Head)
		case "operation-lease-retired":
			f.provider.retireLease(request.Identity().Operation)
		case "input-lease-retired":
			f.provider.rotateInput()
		case "mount-lease-retired":
			f.provider.rotateMount()
		case "target-lease-retired":
			f.provider.rotateTarget("A")
		case "target-b-a-b":
			captured := run.request.Identity()
			f.provider.rotateTarget("A")
			f.provider.rotateTarget("B")
			if run.request.Identity().BlockID != "B" || captured.BlockID != f.provider.targetKey ||
				captured.TargetLease == f.provider.targetLease {
				t.Fatal("target B→A→B did not retire the captured lease", captured, f.provider.targetLease)
			}
		}
		run.deliver(result, nil)
		if accepted != 0 || released != 1 || f.reports != 0 || f.changed != 0 {
			t.Fatal("stale result escaped its captured authority", transition, accepted, released, f.reports, f.changed)
		}
	}
}

func TestA9ResourceCompletionRetirementAndDuplicateDelivery(t *testing.T) {
	for _, retirement := range []string{"refresh", "release"} {
		f := newA9ResourceFixture("![图](image.png)\n")
		request := f.request()
		presented, released := 0, 0
		_, run, err := f.begin(request, func(result *editor.ResourceResult) {
			presented++
			result.Release()
		}, nil)
		if err != nil {
			t.Fatal("start", retirement, err)
		}
		if retirement == "refresh" {
			_ = f.buffer.ReplaceUTF16(0, 0, "# 更新\n")
			f.view.refresh()
		} else {
			f.view.Release()
			f.view.refresh()
		}
		result := editor.NewResourceResult(request.Identity(), "pixels", "image/png", nil, func() { released++ })
		run.deliver(result, nil)
		if presented != 0 || released != 1 || f.reports != 0 || f.changed != 0 {
			t.Fatal("retired callback revived old view", retirement, presented, released, f.reports, f.changed)
		}
	}

	f := newA9ResourceFixture("![图](image.png)\n")
	request := f.request()
	presented, released := 0, 0
	cancel, run, err := f.begin(request, func(result *editor.ResourceResult) {
		presented++
		if result.Payload() != "pixels" {
			t.Fatal("captured payload changed", result.Payload())
		}
		result.Release()
	}, nil)
	if err != nil {
		t.Fatal("start duplicate delivery", err)
	}
	result := editor.NewResourceResult(request.Identity(), "pixels", "image/png", nil, func() { released++ })
	run.deliver(result, nil)
	run.deliver(result, nil)
	cancel()
	if presented != 1 || released != 1 || f.reports != 0 || f.changed != 0 {
		t.Fatal("duplicate delivery repeated effects or release", presented, released, f.reports, f.changed)
	}
	if run.cancelCalls != 0 {
		t.Fatal("cancel after terminal completion entered provider", run.cancelCalls)
	}

	late := newA9ResourceFixture("![图](image.png)\n")
	cancelA, runA, err := late.begin(late.request(), nil, nil)
	if err != nil {
		t.Fatal("start late A", err)
	}
	cancelA()
	presentedB, releasedA, releasedB := 0, 0, 0
	cancelB, runB, err := late.begin(late.request(), func(result *editor.ResourceResult) {
		presentedB++
		result.Release()
	}, nil)
	if err != nil {
		t.Fatal("start successor B", err)
	}
	lateA := editor.NewResourceResult(runA.request.Identity(), "late-A", "image/png", nil, func() { releasedA++ })
	runA.deliver(lateA, nil)
	if releasedA != 1 || runB.canceled || runB.cancelCalls != 0 || late.provider.starts != 2 ||
		late.reports != 0 || late.changed != 0 {
		t.Fatal("O07 late callback changed successor state", releasedA, runB, late.provider.starts, late.reports, late.changed)
	}
	resultB := editor.NewResourceResult(runB.request.Identity(), "B", "image/png", nil, func() { releasedB++ })
	runB.deliver(resultB, nil)
	cancelB()
	if presentedB != 1 || releasedB != 1 || runB.cancelCalls != 0 || late.reports != 0 || late.changed != 0 {
		t.Fatal("late A damaged successor completion", presentedB, releasedB, runB.cancelCalls, late.reports, late.changed)
	}

	reentrant := newA9ResourceFixture("![图](image.png)\n")
	cancelReentrant, runReentrant, err := reentrant.begin(reentrant.request(), nil, nil)
	if err != nil {
		t.Fatal("start reentrant release", err)
	}
	_ = reentrant.buffer.ReplaceUTF16(0, 0, "# stale\n")
	var reentrantResult *editor.ResourceResult
	reentrantResult = editor.NewResourceResult(runReentrant.request.Identity(), "stale", "image/png", nil, func() {
		cancelReentrant()
		runReentrant.deliver(reentrantResult, nil)
	})
	runReentrant.deliver(reentrantResult, nil)
	if runReentrant.cancelCalls != 0 || reentrant.reports != 0 || reentrant.changed != 0 {
		t.Fatal("reentrant ResourceResult.Release escaped terminal state", runReentrant.cancelCalls, reentrant.reports, reentrant.changed)
	}
}

func TestA9ResourceCancellationDoesNotCancelSuccessor(t *testing.T) {
	f := newA9ResourceFixture("![图](image.png)\n")
	requestA := f.request()
	cancelA, runA, err := f.begin(requestA, nil, nil)
	if err != nil {
		t.Fatal("start A", err)
	}
	var cancelB func()
	var successor *a9ResourceRun
	f.provider.cancelHook = func(run *a9ResourceRun) {
		if run != runA {
			return
		}
		var beginErr error
		cancelB, successor, beginErr = f.begin(f.request(), nil, nil)
		if beginErr != nil {
			t.Fatal("cancel A did not permit its successor", beginErr)
		}
	}
	cancelA()
	cancelA()
	if successor == nil || runA.cancelCalls != 1 || successor.canceled || f.provider.starts != 2 {
		t.Fatal("old cancellation reached successor", runA.cancelCalls, successor, f.provider.starts)
	}
	if f.provider.issued[requestA.Identity().Operation] {
		t.Fatal("explicit cancellation kept operation authority live")
	}
	cancelB()
	if !successor.canceled || successor.cancelCalls != 1 {
		t.Fatal("successor did not retain its own cancellation", successor)
	}

	ledger := newA9ResourceFixture("![图](image.png)\n")
	ledger.provider.limit = 10
	ledger.provider.nextCharge = 6
	cancelOld, oldRun, err := ledger.begin(ledger.request(), nil, nil)
	if err != nil || ledger.provider.used != 6 {
		t.Fatal("reserve A", err, ledger.provider.used)
	}
	cancelOld()
	if ledger.provider.used != 6 {
		t.Fatal("cancel falsely released a running reservation", ledger.provider.used)
	}
	ledger.provider.nextCharge = 5
	if _, err := ledger.view.beginImageReferenceResource(ledger.request(), nil, nil); err == nil || ledger.provider.starts != 1 {
		t.Fatal("over-budget successor was queued or retried", err, ledger.provider.starts)
	} else {
		var resourceError *editor.ResourceError
		if !errors.As(err, &resourceError) || resourceError.Code != editor.ResourceBusy {
			t.Fatal("reservation refusal lost its stage/code", err)
		}
	}
	oldResult := a9ResourceResult(oldRun, "old")
	oldRun.deliver(oldResult, nil)
	if ledger.provider.used != 0 {
		t.Fatal("actual old completion did not release its own reservation", ledger.provider.used)
	}
	ledger.provider.nextCharge = 5
	cancelSuccessor, newRun, err := ledger.begin(ledger.request(), nil, nil)
	if err != nil || newRun == nil || ledger.provider.used != 5 {
		t.Fatal("explicit retry after real release was not admitted", err, ledger.provider.used)
	}
	oldRun.deliver(oldResult, nil)
	cancelOld()
	if ledger.provider.used != 5 || newRun.canceled || newRun.cancelCalls != 0 {
		t.Fatal("duplicate old delivery/cancel released successor reservation", ledger.provider.used, newRun)
	}
	cancelSuccessor()

	timed := newA9ResourceFixture("![图](image.png)\n")
	timed.provider.limit = 10
	timed.provider.nextCharge = 6
	timeoutReports := 0
	var timeoutReported error
	_, timedRun, err := timed.begin(timed.request(), nil, func(err error) {
		timeoutReports++
		timeoutReported = err
	})
	if err != nil || timed.provider.used != 6 {
		t.Fatal("reserve logical-timeout request", err, timed.provider.used)
	}
	timedRun.logicalTimeout()
	var timeout *editor.ResourceError
	if timeoutReports != 1 || !errors.As(timeoutReported, &timeout) || timeout.Code != editor.ResourceTimeout ||
		timeout.Stage != "wait" || !errors.Is(timeoutReported, context.DeadlineExceeded) ||
		timedRun.canceled || timed.provider.timeouts != 1 || timed.provider.used != 6 || timed.provider.starts != 1 ||
		timed.provider.attempts != 1 || timed.provider.issued[timedRun.request.Identity().Operation] {
		t.Fatal("logical timeout did not retain a running reservation", timeoutReported, timedRun, timed.provider)
	}
	timed.provider.nextCharge = 5
	if _, err := timed.view.beginImageReferenceResource(timed.request(), nil, nil); err == nil ||
		timed.provider.starts != 1 || len(timed.provider.runs) != 1 || timed.provider.used != 6 {
		t.Fatal("timeout auto-retried or released a still-running reservation", err, timed.provider.starts, timed.provider.used)
	}
	timedResult := a9ResourceResult(timedRun, "late-after-timeout")
	timedRun.deliver(timedResult, nil)
	if timed.provider.used != 0 || timedResult.Payload() != "" || timeoutReports != 1 {
		t.Fatal("late timeout completion did not release once without redisclosure", timed.provider.used, timeoutReports)
	}
}

func TestA9ResourceFailureDisclosurePreservesSourceAndHistory(t *testing.T) {
	type failureCase struct {
		name                    string
		code                    editor.ResourceCode
		stage                   string
		cause                   error
		byteRange, utf16Range   editor.ResourceRange
		observed, limit         int64
		unit, detail            string
	}
	cases := []failureCase{
		{name: "missing/read", code: editor.ResourceMissing, stage: "read", cause: os.ErrNotExist,
			byteRange: editor.ResourceRange{Start: 8, End: 15}, utf16Range: editor.ResourceRange{Start: 4, End: 9}},
		{name: "permission/read", code: editor.ResourceIOFailed, stage: "read", cause: os.ErrPermission,
			byteRange: editor.ResourceRange{Start: 2, End: 9}, utf16Range: editor.ResourceRange{Start: 2, End: 7}, detail: "permission denied"},
		{name: "invalid/validate", code: editor.ResourceInvalidInput, stage: "validate", cause: errors.New("invalid image reference"),
			byteRange: editor.ResourceRange{Start: 0, End: 9}, utf16Range: editor.ResourceRange{Start: 0, End: 7}},
		{name: "decode/decode", code: editor.ResourceDecodeFailed, stage: "decode", cause: errors.New("unsupported image bytes"),
			byteRange: editor.ResourceRange{Start: 4, End: 12}, utf16Range: editor.ResourceRange{Start: 4, End: 10}},
		{name: "budget/reserve", code: editor.ResourceAggregateLimit, stage: "reserve", cause: errors.New("aggregate byte budget exceeded"),
			byteRange: editor.ResourceRange{Start: 0, End: 12}, utf16Range: editor.ResourceRange{Start: 0, End: 10}, observed: 11, limit: 10, unit: "bytes"},
		{name: "canceled/cancel", code: editor.ResourceCanceled, stage: "cancel", cause: context.Canceled,
			byteRange: editor.ResourceRange{Start: 2, End: 9}, utf16Range: editor.ResourceRange{Start: 2, End: 7}},
		{name: "timeout/wait", code: editor.ResourceTimeout, stage: "wait", cause: context.DeadlineExceeded,
			byteRange: editor.ResourceRange{Start: 2, End: 9}, utf16Range: editor.ResourceRange{Start: 2, End: 7}},
	}
	for _, tc := range cases {
		f := newA9ResourceFixture("# 标题\n\n正文🙂\n")
		_ = f.buffer.ReplaceUTF16(0, 0, "x")
		_ = f.buffer.Undo()
		f.view.refresh()
		tester := ui.NewTester(f.view.Draw, 720, 640)
		beginDraft(t, f.view, tester, "标题")
		tester.Command("selectAll")
		tester.Compose("草稿🙂", 3)
		draft := f.view.draft
		marked, composing := draft.MarkedRange()
		if !composing || !tester.Focused(draft.Label) {
			t.Fatal("fixture did not retain marked input and focus", tc.name)
		}
		source, stamp, version := f.buffer.String(), f.buffer.ChangeStamp(), f.buffer.Version()
		selection, history := f.buffer.SelectionSet(), f.buffer.History()
		draftSource, draftSelection, draftHistory := draft.Buffer.String(), draft.Buffer.SelectionSet(), draft.Buffer.History()
		draftVersion := draft.Buffer.Version()
		_, run, err := f.begin(f.request(), nil, nil)
		if err != nil {
			t.Fatal("start failure fixture", tc.name, err)
		}
		failure := &editor.ResourceError{
			Schema: editor.ResourceDiagnosticSchema, Code: tc.code, Stage: tc.stage,
			Policy: editor.ResourcePolicyID, ByteRange: tc.byteRange, UTF16Range: tc.utf16Range,
			Observed: tc.observed, Limit: tc.limit, Unit: tc.unit, Detail: tc.detail, Cause: tc.cause,
		}
		want := &editor.ResourceError{
			Schema: editor.ResourceDiagnosticSchema, Code: tc.code, Stage: tc.stage,
			Policy: editor.ResourcePolicyID, ByteRange: tc.byteRange, UTF16Range: tc.utf16Range,
			Observed: tc.observed, Limit: tc.limit, Unit: tc.unit, Detail: tc.detail, Cause: tc.cause,
		}
		wantMessage := fmt.Sprintf("资源处理失败：%s（%s）", tc.code, tc.stage)
		if tc.detail != "" {
			wantMessage += "：" + tc.detail
		}
		run.deliver(nil, failure)
		run.deliver(nil, failure)
		markedAfter, composingAfter := draft.MarkedRange()
		if f.reports != 1 || f.reported != failure || !errors.Is(f.reported, tc.cause) ||
			!reflect.DeepEqual(f.reported, want) || f.reported.Error() != wantMessage ||
			f.buffer.String() != source || f.buffer.ChangeStamp() != stamp || f.buffer.Version() != version ||
			!equalResourceSelections(selection, f.buffer.SelectionSet()) || f.buffer.History() != history ||
			!f.buffer.CanRedo() || f.view.draft != draft || draft.Buffer.String() != draftSource ||
			draft.Buffer.Version() != draftVersion || !equalResourceSelections(draftSelection, draft.Buffer.SelectionSet()) ||
			draft.Buffer.History() != draftHistory || !composingAfter || markedAfter != marked ||
			!tester.Focused(draft.Label) || f.changed != 0 {
			t.Fatal("failure matrix changed source/draft/IME/focus or lost diagnostics", tc.name, f.reports, f.reported, f.changed)
		}

		second, lateRun, err := f.begin(f.request(), nil, nil)
		if err != nil {
			t.Fatal("start retired failure fixture", tc.name, err)
		}
		second()
		lateRun.deliver(nil, failure)
		if f.reports != 1 || f.reported != failure || f.changed != 0 {
			t.Fatal("retired failure disclosed into the live successor", tc.name, f.reports, f.reported, f.changed)
		}
	}
}

func TestA9ResourceReadSuccessIsNotDocumentEdit(t *testing.T) {
	f := newA9ResourceFixture("甲🙂![图](image.png)尾\r\n")
	_ = f.buffer.ReplaceUTF16(0, 0, "x")
	_ = f.buffer.Undo()
	f.view.refresh()
	request := f.request()
	source, stamp, version := f.buffer.String(), f.buffer.ChangeStamp(), f.buffer.Version()
	selection, history := f.buffer.SelectionSet(), f.buffer.History()
	presented, released := 0, 0
	_, run, err := f.begin(request, func(result *editor.ResourceResult) {
		presented++
		if result.Payload() != "decoded-pixels" || result.MIME() != "image/png" {
			t.Fatal("controlled read result changed", result.Payload(), result.MIME())
		}
		result.Release()
	}, nil)
	if err != nil {
		t.Fatal("start read-only success", err)
	}
	result := editor.NewResourceResult(request.Identity(), "decoded-pixels", "image/png", nil, func() { released++ })
	run.deliver(result, nil)
	if presented != 1 || released != 1 || f.changed != 0 || f.reports != 0 ||
		f.buffer.String() != source || f.buffer.ChangeStamp() != stamp || f.buffer.Version() != version ||
		!equalResourceSelections(selection, f.buffer.SelectionSet()) || f.buffer.History() != history || !f.buffer.CanRedo() {
		t.Fatal("resource read became a document edit or escaped its request", presented, released, f.changed, f.reports)
	}
}
