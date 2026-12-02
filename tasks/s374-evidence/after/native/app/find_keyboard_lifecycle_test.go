package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

func TestHostFindFocusRequestDoesNotCrossCurrentOwner(t *testing.T) {
	for _, change := range []string{"tab", "doc", "editor", "buffer", "closed", "generation", "plugins", "view", "scene", "host", "version-undo", "observed-view-aba", "observed-buffer-aba", "observed-scene-buffer-aba"} {
		a, tab := newSearchTextApp(t, "needle")
		v := &hostFindGuardFixture{epoch: 7}
		tab.View = v
		a.ShowFind = true
		tester := ui.NewTester(a.View, 1180, 780)
		tester.Frame()
		if err := tester.Click("文档编辑区"); err != nil { t.Fatal(err) }
		if !a.openFind() || a.findFocus != findFocusQuery { t.Fatal("request not queued") }
		doc, input, buffer, tabs := tab.Doc, tab.Editor, tab.Doc.Buffer, append([]*Tab(nil), a.Tabs...)
		sentinel := "successor must not receive old request or message"
		a.Message = sentinel
		switch change {
		case "tab": a.Tabs = []*Tab{{ID: tab.ID + 1, Doc: doc, Editor: input, Mode: "source"}}
		case "doc": tab.Doc = document.New("new document")
		case "editor": tab.Editor = editor.New(buffer)
		case "buffer": doc.Buffer = text.New("new buffer")
		case "closed": a.Tabs = nil
		case "generation": a.findGeneration++
		case "plugins": a.ShowPlugins = true
		case "view": tab.View = &hostFindGuardFixture{err: &hostFindIssueFixture{state: "completion", detail: "successor failure"}, epoch: 7}
		case "scene": v.epoch++
		case "host": tab.formatHostEpoch++
		case "version-undo":
			if err := buffer.ReplaceUTF16(0, 0, "x"); err != nil || !buffer.Undo() { t.Fatal("undo fixture", err) }
		case "observed-view-aba":
			tab.View = &hostFindGuardFixture{epoch: 7}
			a.expireFindFocus() // existing frame observation boundary
			tab.View = v
		case "observed-buffer-aba":
			doc.Buffer = text.New("B")
			a.expireFindFocus()
			doc.Buffer = buffer
		case "observed-scene-buffer-aba":
			v.sceneBuffer = text.New("B inside Scene")
			a.expireFindFocus()
			v.sceneBuffer = nil
		}
		// Exercise both observation and effect boundaries. The effect cannot
		// rely only on expireFindFocus having happened earlier in the frame.
		a.resolveFindFocus(a.findGeneration)
		if a.findFocus != findFocusNone || a.findNavigation.host.focus != nil || a.Message != sentinel || len(a.findNavigation.host.issues) != 0 {
			t.Fatal("stale request focused/messaged/recorded for a successor", change, a.Message)
		}
		// Restore fixture attachment before a real frame/cleanup; the consumed
		// request must stay consumed even when the final pointers are A again.
		a.Tabs, a.Active, tab.Doc, tab.Editor, doc.Buffer, input.Buffer, tab.View = tabs, 0, doc, input, buffer, buffer, v
		a.ShowPlugins = false
		tester.Frame()
		tester.Frame()
		if tester.Focused("查找内容") { t.Fatal("late request revived after restoration", change) }
	}
	// The actual document builder runs AFTER findbar has checked the request.
	// These replacements prove that its check alone cannot authorize Focus.
	for _, change := range []string{"view-during-draw", "scene-during-draw"} {
		a, tab := newSearchTextApp(t, "needle")
		v := &hostFindGuardFixture{epoch: 7}
		tab.View, tab.Mode = v, "preview"
		tab.Adapter = &editor.Adapter{ID: "host-find-lifecycle-fixture", Create: func(editor.Host) editor.View { return v }}
		a.ShowFind = true
		tester := ui.NewTester(a.View, 1180, 780)
		tester.Frame()
		if !a.openFind() { t.Fatal(a.Message) }
		a.Message = "do not message successor"
		v.draw = func() {
			v.draw = nil
			if change == "view-during-draw" {
				tab.View = &hostFindGuardFixture{err: &hostFindIssueFixture{state: "completion", detail: "successor failure"}}
			} else { v.epoch++ }
		}
		tester.Frame()
		if tester.Focused("查找内容") || a.findFocus != findFocusNone || a.Message != "do not message successor" || len(a.findNavigation.host.issues) != 0 {
			t.Fatal("post-findbar View/Scene replacement crossed actual Focus", change, a.Message)
		}
	}

	// Same owner may become refused between queue and actual Focus. Consume
	// that request, retain visible cause, and require an explicit retry.
	a, tab := newSearchTextApp(t, "needle")
	v := &hostFindGuardFixture{epoch: 2}
	tab.View, a.ShowFind = v, true
	tester := ui.NewTester(a.View, 1180, 780)
	tester.Frame()
	if err := tester.Click("文档编辑区"); err != nil { t.Fatal(err) }
	if !a.openFind() { t.Fatal(a.Message) }
	v.err = editor.ErrHostFindFocusDraft
	tester.Frame()
	if tester.Focused("查找内容") || a.findFocus != findFocusNone || a.Message != v.err.Error() { t.Fatal("late refusal not enforced at actual focus") }
	v.err = nil
	tester.Frame()
	if tester.Focused("查找内容") { t.Fatal("settlement replayed consumed request") }
	if !a.openFind() { t.Fatal(a.Message) }
	tester.Frame()
	if !tester.Focused("查找内容") { t.Fatal("explicit retry did not focus") }
	if err := tester.Click("文档编辑区"); err != nil { t.Fatal(err) }
	tester.Frame()
	if tester.Focused("查找内容") { t.Fatal("one-shot success stole focus again") }
}

func TestFindKeyboardFocusLeaveReconcilesComposition(t *testing.T) {
	t.Run("query to source", func(t *testing.T) {
		a, tab := newSearchTextApp(t, "needle needle")
		a.ShowFind = true
		a.Replacement = "match"
		a.CaseSensitive = true
		tester := ui.NewTester(a.View, 1180, 780)
		tester.Frame()
		if err := tester.Click("查找内容"); err != nil {
			t.Fatal(err)
		}
		tester.Compose("needle", 6)
		if !a.FindQueryComposing {
			t.Fatal("query composition was not routed to Find")
		}

		beforeText := tab.Doc.Buffer.String()
		beforeVersion := tab.Doc.Buffer.Version()
		beforeHistory := tab.Doc.Buffer.History()
		if err := tester.Click("文档编辑区"); err != nil {
			t.Fatal(err)
		}
		if a.FindQueryComposing || a.Query != "needle" {
			t.Fatalf("source focus left stale query composition: composing=%v query=%q focused-query=%v",
				a.FindQueryComposing, a.Query, tester.Focused("查找内容"))
		}
		queryAccess, ok := tester.AccessByRole(ui.RoleTextField, "查找内容")
		if !ok || queryAccess.Value != "needle" {
			t.Fatalf("query commit did not happen exactly once: %#v", queryAccess)
		}
		afterFocus := tab.Doc.Buffer.Selection()
		tester.Frame()
		tester.Frame()
		if tab.Doc.Buffer.String() != beforeText || tab.Doc.Buffer.Version() != beforeVersion ||
			tab.Doc.Buffer.History() != beforeHistory || tab.Doc.Buffer.Selection() != afterFocus {
			t.Fatalf("Find cleanup changed source: text=%q version=%d history=%+v selection=%+v/%+v",
				tab.Doc.Buffer.String(), tab.Doc.Buffer.Version(), tab.Doc.Buffer.History(),
				tab.Doc.Buffer.Selection(), afterFocus)
		}

		tester.Key(ui.Cmd, ui.KeyF)
		if !tester.Focused("查找内容") {
			t.Fatalf("Ctrl+F stayed blocked after query focus leave: composing=%v message=%q",
				a.FindQueryComposing, a.Message)
		}
		setSearchSelection(t, tab, 0, 0)
		tester.Key(0, ui.KeyEnter)
		assertSearchSelection(t, tab, 0, 6)
		if !tester.Focused("查找内容") {
			t.Fatal("Enter did not retain query focus after focus-leave reconciliation")
		}
		tester.Key(0, ui.KeyEscape)
		if a.ShowFind || !tester.Focused("文档编辑区") {
			t.Fatalf("Escape did not return to source: show=%v focused=%v",
				a.ShowFind, tester.Focused("文档编辑区"))
		}
	})

	t.Run("replacement to source", func(t *testing.T) {
		a, tab := newSearchTextApp(t, "needle needle")
		a.Query = "needle"
		a.ShowFind = true
		a.CaseSensitive = true
		tester := ui.NewTester(a.View, 1180, 780)
		tester.Frame()
		if err := tester.Click("替换内容"); err != nil {
			t.Fatal(err)
		}
		tester.Compose("match", 5)
		if !a.FindReplacementComposing {
			t.Fatal("replacement composition was not routed to Find")
		}

		beforeText := tab.Doc.Buffer.String()
		beforeVersion := tab.Doc.Buffer.Version()
		beforeHistory := tab.Doc.Buffer.History()
		if err := tester.Click("文档编辑区"); err != nil {
			t.Fatal(err)
		}
		if a.FindReplacementComposing || a.Replacement != "match" {
			t.Fatalf("source focus left stale replacement composition: composing=%v replacement=%q focused-replacement=%v",
				a.FindReplacementComposing, a.Replacement, tester.Focused("替换内容"))
		}
		replacementAccess, ok := tester.AccessByRole(ui.RoleTextField, "替换内容")
		if !ok || replacementAccess.Value != "match" {
			t.Fatalf("replacement commit did not happen exactly once: %#v", replacementAccess)
		}
		afterFocus := tab.Doc.Buffer.Selection()
		tester.Frame()
		tester.Frame()
		if tab.Doc.Buffer.String() != beforeText || tab.Doc.Buffer.Version() != beforeVersion ||
			tab.Doc.Buffer.History() != beforeHistory || tab.Doc.Buffer.Selection() != afterFocus {
			t.Fatalf("replacement cleanup changed source: text=%q version=%d history=%+v selection=%+v/%+v",
				tab.Doc.Buffer.String(), tab.Doc.Buffer.Version(), tab.Doc.Buffer.History(),
				tab.Doc.Buffer.Selection(), afterFocus)
		}

		tester.Key(ui.Cmd, ui.KeyF)
		if !tester.Focused("查找内容") {
			t.Fatalf("Ctrl+F stayed blocked after replacement focus leave: composing=%v message=%q",
				a.FindReplacementComposing, a.Message)
		}
		setSearchSelection(t, tab, 0, 6)
		if err := tester.Click("替换内容"); err != nil {
			t.Fatal(err)
		}
		history := tab.Doc.Buffer.History().UndoDepth
		tester.Key(0, ui.KeyEnter)
		if tab.Doc.Buffer.String() != "match needle" || tab.Doc.Buffer.History().UndoDepth != history+1 ||
			!tester.Focused("替换内容") {
			t.Fatalf("replacement Enter after focus leave: text=%q history=%+v focused=%v",
				tab.Doc.Buffer.String(), tab.Doc.Buffer.History(), tester.Focused("替换内容"))
		}
		tester.Key(0, ui.KeyEscape)
		if a.ShowFind || !tester.Focused("文档编辑区") {
			t.Fatalf("replacement Escape did not return to source: show=%v focused=%v",
				a.ShowFind, tester.Focused("文档编辑区"))
		}
	})

	t.Run("query to tab", func(t *testing.T) {
		a, first := newSearchTextApp(t, "needle needle")
		first.Name = "first-source.txt"
		a.add(document.New("needle needle"), "second-source.txt", "")
		second := a.Current()
		if !a.Select(0) {
			t.Fatal("could not return to first tab")
		}
		a.ShowFind = true
		a.Replacement = "match"
		a.CaseSensitive = true
		firstBefore := first.Doc.Buffer.String()
		firstVersion := first.Doc.Buffer.Version()
		firstHistory := first.Doc.Buffer.History()
		secondBefore := second.Doc.Buffer.String()
		secondVersion := second.Doc.Buffer.Version()
		secondHistory := second.Doc.Buffer.History()
		tester := ui.NewTester(a.View, 1180, 780)
		tester.Frame()
		if err := tester.Click("查找内容"); err != nil {
			t.Fatal(err)
		}
		tester.Compose("needle", 6)
		if !a.FindQueryComposing {
			t.Fatal("query composition was not routed before tab switch")
		}

		if err := tester.Click("• second-source.txt"); err != nil {
			t.Fatal(err)
		}
		if a.Current() != second || a.FindQueryComposing || a.Query != "needle" ||
			tester.Focused("查找内容") {
			t.Fatalf("tab switch left stale query lifecycle: current=%p composing=%v query=%q focused-query=%v",
				a.Current(), a.FindQueryComposing, a.Query, tester.Focused("查找内容"))
		}
		if a.findFocus != findFocusNone || a.findFocusTab != nil || a.findFocusDoc != nil ||
			a.findFocusEditor != nil || a.findFocusBuffer != nil {
			t.Fatalf("tab switch retained stale Find focus request: target=%v tab=%p doc=%p editor=%p buffer=%p",
				a.findFocus, a.findFocusTab, a.findFocusDoc, a.findFocusEditor, a.findFocusBuffer)
		}
		if first.Doc.Buffer.String() != firstBefore || first.Doc.Buffer.Version() != firstVersion ||
			first.Doc.Buffer.History() != firstHistory ||
			second.Doc.Buffer.String() != secondBefore || second.Doc.Buffer.Version() != secondVersion ||
			second.Doc.Buffer.History() != secondHistory {
			t.Fatalf("Find lifecycle crossed source ownership: first=%q/%d/%+v second=%q/%d/%+v",
				first.Doc.Buffer.String(), first.Doc.Buffer.Version(), first.Doc.Buffer.History(),
				second.Doc.Buffer.String(), second.Doc.Buffer.Version(), second.Doc.Buffer.History())
		}

		tester.Frame()
		if tester.Focused("查找内容") {
			t.Fatal("a later frame stole focus back to the abandoned query")
		}
		tester.Key(ui.Cmd, ui.KeyF)
		if !tester.Focused("查找内容") {
			t.Fatalf("Ctrl+F stayed blocked after tab switch: composing=%v message=%q",
				a.FindQueryComposing, a.Message)
		}
		setSearchSelection(t, second, 0, 0)
		tester.Key(0, ui.KeyEnter)
		assertSearchSelection(t, second, 0, 6)
		if first.Doc.Buffer.String() != firstBefore {
			t.Fatalf("Enter after tab switch changed old source: %q", first.Doc.Buffer.String())
		}
		tester.Key(0, ui.KeyEscape)
		if a.ShowFind || !tester.Focused("文档编辑区") {
			t.Fatalf("Escape after tab switch did not restore current source: show=%v focused=%v",
				a.ShowFind, tester.Focused("文档编辑区"))
		}
	})

	t.Run("replacement to tab", func(t *testing.T) {
		a, first := newSearchTextApp(t, "needle needle")
		first.Name = "first-source.txt"
		a.add(document.New("needle needle"), "second-source.txt", "")
		second := a.Current()
		if !a.Select(0) {
			t.Fatal("could not return to first tab")
		}
		a.Query = "needle"
		a.ShowFind = true
		a.CaseSensitive = true
		firstBefore := first.Doc.Buffer.String()
		firstVersion := first.Doc.Buffer.Version()
		firstHistory := first.Doc.Buffer.History()
		secondBefore := second.Doc.Buffer.String()
		secondVersion := second.Doc.Buffer.Version()
		secondHistory := second.Doc.Buffer.History()
		tester := ui.NewTester(a.View, 1180, 780)
		tester.Frame()
		if err := tester.Click("替换内容"); err != nil {
			t.Fatal(err)
		}
		tester.Compose("match", 5)
		if !a.FindReplacementComposing {
			t.Fatal("replacement composition was not routed before tab switch")
		}

		if err := tester.Click("• second-source.txt"); err != nil {
			t.Fatal(err)
		}
		if a.Current() != second || a.FindReplacementComposing || a.Replacement != "match" ||
			tester.Focused("替换内容") {
			t.Fatalf("tab switch left stale replacement lifecycle: current=%p composing=%v replacement=%q focused-replacement=%v",
				a.Current(), a.FindReplacementComposing, a.Replacement, tester.Focused("替换内容"))
		}
		if a.findFocus != findFocusNone || a.findFocusTab != nil || a.findFocusDoc != nil ||
			a.findFocusEditor != nil || a.findFocusBuffer != nil {
			t.Fatalf("replacement tab switch retained stale Find focus request: target=%v tab=%p doc=%p editor=%p buffer=%p",
				a.findFocus, a.findFocusTab, a.findFocusDoc, a.findFocusEditor, a.findFocusBuffer)
		}
		if first.Doc.Buffer.String() != firstBefore || first.Doc.Buffer.Version() != firstVersion ||
			first.Doc.Buffer.History() != firstHistory ||
			second.Doc.Buffer.String() != secondBefore || second.Doc.Buffer.Version() != secondVersion ||
			second.Doc.Buffer.History() != secondHistory {
			t.Fatalf("replacement lifecycle crossed source ownership: first=%q/%d/%+v second=%q/%d/%+v",
				first.Doc.Buffer.String(), first.Doc.Buffer.Version(), first.Doc.Buffer.History(),
				second.Doc.Buffer.String(), second.Doc.Buffer.Version(), second.Doc.Buffer.History())
		}

		tester.Frame()
		if tester.Focused("替换内容") {
			t.Fatal("a later frame stole focus back to the abandoned replacement")
		}
		tester.Key(ui.Cmd, ui.KeyF)
		if !tester.Focused("查找内容") {
			t.Fatalf("Ctrl+F stayed blocked after replacement tab switch: composing=%v message=%q",
				a.FindReplacementComposing, a.Message)
		}
		setSearchSelection(t, second, 0, 6)
		if err := tester.Click("替换内容"); err != nil {
			t.Fatal(err)
		}
		history := second.Doc.Buffer.History().UndoDepth
		tester.Key(0, ui.KeyEnter)
		if second.Doc.Buffer.String() != "match needle" || second.Doc.Buffer.History().UndoDepth != history+1 ||
			first.Doc.Buffer.String() != firstBefore || !tester.Focused("替换内容") {
			t.Fatalf("replacement Enter after tab switch: second=%q/%+v first=%q focused=%v",
				second.Doc.Buffer.String(), second.Doc.Buffer.History(), first.Doc.Buffer.String(),
				tester.Focused("替换内容"))
		}
		tester.Key(0, ui.KeyEscape)
		if a.ShowFind || !tester.Focused("文档编辑区") {
			t.Fatalf("replacement tab-switch Escape did not restore current source: show=%v focused=%v",
				a.ShowFind, tester.Focused("文档编辑区"))
		}
	})

	t.Run("plugins hide and show", func(t *testing.T) {
		a, tab := newSearchTextApp(t, "needle needle")
		a.ShowFind = true
		a.Replacement = "match"
		a.CaseSensitive = true
		tester := ui.NewTester(a.View, 1180, 780)
		tester.Frame()
		if err := tester.Click("查找内容"); err != nil {
			t.Fatal(err)
		}
		tester.Compose("needle", 6)
		if !a.FindQueryComposing {
			t.Fatal("query composition was not routed before plugin hide")
		}
		beforeText := tab.Doc.Buffer.String()
		beforeVersion := tab.Doc.Buffer.Version()
		beforeHistory := tab.Doc.Buffer.History()

		if err := tester.Click("插件"); err != nil {
			t.Fatal(err)
		}
		if !a.ShowPlugins || !a.ShowFind || a.FindQueryComposing || a.Query != "needle" ||
			a.Replacement != "match" || !a.CaseSensitive || a.Regex {
			t.Fatalf("plugin hide did not clear only transient query state: plugins=%v find=%v composing=%v query=%q replacement=%q case=%v regex=%v",
				a.ShowPlugins, a.ShowFind, a.FindQueryComposing, a.Query, a.Replacement, a.CaseSensitive, a.Regex)
		}
		if a.findFocus != findFocusNone || a.findFocusTab != nil || a.findFocusDoc != nil ||
			a.findFocusEditor != nil || a.findFocusBuffer != nil {
			t.Fatalf("plugin hide retained stale Find focus request: target=%v tab=%p doc=%p editor=%p buffer=%p",
				a.findFocus, a.findFocusTab, a.findFocusDoc, a.findFocusEditor, a.findFocusBuffer)
		}
		if tab.Doc.Buffer.String() != beforeText || tab.Doc.Buffer.Version() != beforeVersion ||
			tab.Doc.Buffer.History() != beforeHistory {
			t.Fatalf("plugin hide cleanup changed source: text=%q version=%d history=%+v",
				tab.Doc.Buffer.String(), tab.Doc.Buffer.Version(), tab.Doc.Buffer.History())
		}

		if err := tester.Click("插件"); err != nil {
			t.Fatal(err)
		}
		if a.ShowPlugins || !a.ShowFind || a.Query != "needle" || a.Replacement != "match" ||
			!a.CaseSensitive || a.Regex || tester.Focused("查找内容") {
			t.Fatalf("plugin show restored values with an unsolicited focus: plugins=%v find=%v query=%q replacement=%q case=%v regex=%v focused-query=%v",
				a.ShowPlugins, a.ShowFind, a.Query, a.Replacement, a.CaseSensitive, a.Regex,
				tester.Focused("查找内容"))
		}
		if err := tester.Click("文档编辑区"); err != nil {
			t.Fatal(err)
		}
		tester.Frame()
		tester.Frame()
		if tester.Focused("查找内容") {
			t.Fatal("a later frame stole focus after plugin show")
		}
		tester.Key(ui.Cmd, ui.KeyF)
		if !tester.Focused("查找内容") {
			t.Fatalf("Ctrl+F stayed blocked after plugin show: composing=%v message=%q",
				a.FindQueryComposing, a.Message)
		}
		setSearchSelection(t, tab, 0, 0)
		tester.Key(0, ui.KeyEnter)
		assertSearchSelection(t, tab, 0, 6)
		tester.Key(0, ui.KeyEscape)
		if a.ShowFind || !tester.Focused("文档编辑区") {
			t.Fatalf("Escape after plugin show did not restore source: show=%v focused=%v",
				a.ShowFind, tester.Focused("文档编辑区"))
		}
	})

	t.Run("replacement plugins hide and show", func(t *testing.T) {
		a, tab := newSearchTextApp(t, "needle needle")
		a.Query = "needle"
		a.ShowFind = true
		a.CaseSensitive = true
		tester := ui.NewTester(a.View, 1180, 780)
		tester.Frame()
		if err := tester.Click("替换内容"); err != nil {
			t.Fatal(err)
		}
		tester.Compose("match", 5)
		if !a.FindReplacementComposing {
			t.Fatal("replacement composition was not routed before plugin hide")
		}
		beforeText := tab.Doc.Buffer.String()
		beforeVersion := tab.Doc.Buffer.Version()
		beforeHistory := tab.Doc.Buffer.History()

		if err := tester.Click("插件"); err != nil {
			t.Fatal(err)
		}
		if !a.ShowPlugins || !a.ShowFind || a.FindReplacementComposing || a.Replacement != "match" ||
			a.Query != "needle" || !a.CaseSensitive || a.Regex {
			t.Fatalf("plugin hide did not clear only replacement composition: plugins=%v find=%v composing=%v query=%q replacement=%q case=%v regex=%v",
				a.ShowPlugins, a.ShowFind, a.FindReplacementComposing, a.Query, a.Replacement, a.CaseSensitive, a.Regex)
		}
		if a.findFocus != findFocusNone || a.findFocusTab != nil || a.findFocusDoc != nil ||
			a.findFocusEditor != nil || a.findFocusBuffer != nil {
			t.Fatalf("replacement plugin hide retained stale Find focus request: target=%v tab=%p doc=%p editor=%p buffer=%p",
				a.findFocus, a.findFocusTab, a.findFocusDoc, a.findFocusEditor, a.findFocusBuffer)
		}
		if tab.Doc.Buffer.String() != beforeText || tab.Doc.Buffer.Version() != beforeVersion ||
			tab.Doc.Buffer.History() != beforeHistory {
			t.Fatalf("replacement plugin hide cleanup changed source: text=%q version=%d history=%+v",
				tab.Doc.Buffer.String(), tab.Doc.Buffer.Version(), tab.Doc.Buffer.History())
		}

		if err := tester.Click("插件"); err != nil {
			t.Fatal(err)
		}
		if a.ShowPlugins || !a.ShowFind || a.Query != "needle" || a.Replacement != "match" ||
			!a.CaseSensitive || a.Regex || tester.Focused("替换内容") {
			t.Fatalf("replacement plugin show restored values with unsolicited focus: plugins=%v find=%v query=%q replacement=%q case=%v regex=%v focused-replacement=%v",
				a.ShowPlugins, a.ShowFind, a.Query, a.Replacement, a.CaseSensitive, a.Regex,
				tester.Focused("替换内容"))
		}
		if err := tester.Click("文档编辑区"); err != nil {
			t.Fatal(err)
		}
		tester.Frame()
		tester.Frame()
		if tester.Focused("替换内容") {
			t.Fatal("a later frame stole focus after replacement plugin show")
		}
		tester.Key(ui.Cmd, ui.KeyF)
		if !tester.Focused("查找内容") {
			t.Fatalf("Ctrl+F stayed blocked after replacement plugin show: composing=%v message=%q",
				a.FindReplacementComposing, a.Message)
		}
		setSearchSelection(t, tab, 0, 6)
		if err := tester.Click("替换内容"); err != nil {
			t.Fatal(err)
		}
		history := tab.Doc.Buffer.History().UndoDepth
		tester.Key(0, ui.KeyEnter)
		if tab.Doc.Buffer.String() != "match needle" || tab.Doc.Buffer.History().UndoDepth != history+1 ||
			!tester.Focused("替换内容") {
			t.Fatalf("replacement Enter after plugin show: text=%q history=%+v focused=%v",
				tab.Doc.Buffer.String(), tab.Doc.Buffer.History(), tester.Focused("替换内容"))
		}
		tester.Key(0, ui.KeyEscape)
		if a.ShowFind || !tester.Focused("文档编辑区") {
			t.Fatalf("replacement plugin Escape did not restore source: show=%v focused=%v",
				a.ShowFind, tester.Focused("文档编辑区"))
		}
	})

	t.Run("plugins hide pending focus", func(t *testing.T) {
		a, _ := newSearchTextApp(t, "needle")
		a.ShowFind = true
		tester := ui.NewTester(a.View, 1180, 780)
		tester.Frame()
		if err := tester.Click("文档编辑区"); err != nil {
			t.Fatal(err)
		}
		if !a.openFind() || a.findFocus != findFocusQuery || a.findFocusTab == nil ||
			a.findFocusDoc == nil || a.findFocusEditor == nil || a.findFocusBuffer == nil {
			t.Fatalf("could not stage pending Find focus: target=%v tab=%p doc=%p editor=%p buffer=%p",
				a.findFocus, a.findFocusTab, a.findFocusDoc, a.findFocusEditor, a.findFocusBuffer)
		}

		if err := tester.Click("插件"); err != nil {
			t.Fatal(err)
		}
		if !a.ShowPlugins || a.findFocus != findFocusNone || a.findFocusTab != nil ||
			a.findFocusDoc != nil || a.findFocusEditor != nil || a.findFocusBuffer != nil {
			t.Fatalf("plugin hide retained pending Find focus: plugins=%v target=%v tab=%p doc=%p editor=%p buffer=%p",
				a.ShowPlugins, a.findFocus, a.findFocusTab, a.findFocusDoc, a.findFocusEditor, a.findFocusBuffer)
		}
		if err := tester.Click("插件"); err != nil {
			t.Fatal(err)
		}
		tester.Frame()
		tester.Frame()
		if tester.Focused("查找内容") {
			t.Fatal("hidden pending Find focus became a delayed focus steal")
		}
	})
}
