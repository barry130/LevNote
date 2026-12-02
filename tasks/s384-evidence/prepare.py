"""Create isolated diagnostic inputs; never edit engineering originals."""
from pathlib import Path
import hashlib, json, shutil

ROOT = Path('/home/hatch/workspace/projects/LevNote')
OUT = ROOT / 'tasks/s384-evidence'
TREE = OUT / 'tree'
TREE.mkdir()
for name in ['app', 'cmd', 'core', 'formats', 'modules', 'ui', 'vendor', 'dependency-patches']:
    shutil.copytree(ROOT / 'native' / name, TREE / 'native' / name)
for name in ['go.mod', 'go.sum']:
    shutil.copy2(ROOT / 'native' / name, TREE / 'native' / name)
(TREE / '.localtools').mkdir()
for name in ['native-go.sh', 'env.sh']:
    shutil.copy2(ROOT / '.localtools' / name, TREE / '.localtools' / name)
for name in ['bin', 'go1.27.3', 'linux-cache']:
    (TREE / '.localtools' / name).symlink_to(ROOT / '.localtools' / name, target_is_directory=True)
records = []
for p in sorted(TREE.rglob('*')):
    if p.is_file() and not p.is_symlink():
        b = p.read_bytes()
        origin = ROOT / p.relative_to(TREE)
        assert b == origin.read_bytes()
        records.append(dict(path=str(p.relative_to(TREE)), bytes=len(b), sha256=hashlib.sha256(b).hexdigest()))
(OUT / 'copy-baseline.json').write_text(json.dumps(records, indent=2)+'\n')

# Only insert observational calls/imports; preserve every original statement and assertion.
p = TREE / 'native/app/source_language_rename_tab_a15_test.go'
source = p.read_text()
source = source.replace('"errors"', '"errors"\n "encoding/json"\n "fmt"', 1)
source = source.replace('"levnote.local/native/core/text"', '"levnote.local/native/core/text"\n "levnote.local/native/ui/editor"', 1)
source = source.replace('\ttester.Key(mods, ui.KeyTab)\n\tif label ==', '\ts384Snapshot(t, a, tab, tester, "tab-before-"+label)\n\ttester.Key(mods, ui.KeyTab)\n\ts384Snapshot(t, a, tab, tester, "tab-after-"+label)\n\tif label ==', 1)
source = source.replace('\t\tvar cleanup func()', '\t\ts384Snapshot(t, a, tab, tester, "foreign-before-setup")\n\t\tvar cleanup func()', 1)
source = source.replace('\t\twant := a.sourceRenameInputError()', '\t\ts384Snapshot(t, a, tab, tester, "foreign-after-setup")\n\t\twant := a.sourceRenameInputError()', 1)
source = source.replace('\t\t\ttester.Key(mods, ui.KeyTab)\n\t\t\ta15Focus', '\t\t\ts384Snapshot(t, a, tab, tester, fmt.Sprintf("foreign-before-tab-%d", mods))\n\t\t\ttester.Key(mods, ui.KeyTab)\n\t\t\ts384Snapshot(t, a, tab, tester, fmt.Sprintf("foreign-after-tab-%d", mods))\n\t\t\ta15Focus', 1)
source = source.replace('\t\tcleanup(); tester.Frame()', '\t\ts384Snapshot(t, a, tab, tester, "foreign-before-cleanup")\n\t\tcleanup()\n\t\ts384Snapshot(t, a, tab, tester, "foreign-after-cleanup-before-frame")\n\t\ttester.Frame()\n\t\ts384Snapshot(t, a, tab, tester, "foreign-after-cleanup-frame")', 1)
source += '''
// S384 diagnostics: isolated copy only. No focus, input, or assertion changes.
var s384Sequence int
func s384Snapshot(t *testing.T, a *App, tab *Tab, tester *ui.Tester, phase string) {
 s384Sequence++
 s := &a.sourceLanguage
 ed := reflect.ValueOf(tab.Editor).Elem()
 state := map[string]any{
  "test":t.Name(), "phase":phase, "visible":s.visible,
  "presentation":s.presentation, "presentation_current":a.sourceLanguagePresentationCurrent(),
  "session":s.session, "activation":s.activation, "request":s.request,
  "status":s.status, "reason":s.reason, "message":s.message, "app_message":a.Message,
  "owner":fmt.Sprintf("%p",s.owner), "rename":fmt.Sprintf("%p",s.rename),
  "source_input_error":fmt.Sprint(tab.Editor.InputActionError()),
  "rename_input_error":fmt.Sprint(a.sourceRenameInputError()),
  "source_text":tab.Doc.Buffer.String(), "source_version":tab.Doc.Buffer.Version(),
  "source_selection_generation":tab.Doc.Buffer.SelectionGeneration(),
  "source_selection":tab.Doc.Buffer.SelectionSet(), "source_history":tab.Doc.Buffer.History(),
  "composition_generation":ed.FieldByName("compositionGeneration").Uint(),
  "source_composing":ed.FieldByName("composing").Bool(),
 }
 if d := s.rename; d != nil {
  state["original_target"] = fmt.Sprintf("%+v",d.original.target)
  state["original_valid_error"] = fmt.Sprint(a.sourceRenameOriginalValid(d))
  state["name_text"] = d.buffer.String()
  state["field"] = fmt.Sprintf("%p",d.field)
 }
 state["toolkit"] = json.RawMessage(tester.S384DiagnosticSnapshot())
 state["name_access"], state["name_found"] = tester.Access("本文件符号新名称")
 state["source_access"], state["source_found"] = tester.Access("文档编辑区")
 // Capture editor type in the compile-time diagnostic helper without touching its implementation.
 var _ *editor.Editor = tab.Editor
 b, err := json.MarshalIndent(state,"","  "); if err != nil { t.Fatal(err) }
 path := filepath.Join(os.Getenv("S384_SNAPSHOT_DIR"),fmt.Sprintf("%02d.json",s384Sequence))
 if err := os.WriteFile(path,append(b,'\\n'),0600); err != nil { t.Fatal(err) }
 t.Logf("S384 snapshot %s phase=%s",path,phase)
}
'''
p.write_text(source)
(TREE / 'native/vendor/github.com/egoist/mygo/ui/s384_diagnostic.go').write_text('''package ui
import "encoding/json"
// S384DiagnosticSnapshot is observational instrumentation in an evidence copy only.
func (t *Tester) S384DiagnosticSnapshot() string {
 rt := t.rt
 defer func(read bool) { rt.focusRead = read }(rt.focusRead)
 tree := rt.windowAccess(rt.accessTree())
 labels := map[uint64][]string{}
 for _, l := range rt.labels { labels[l.id] = append(labels[l.id],l.text) }
 order := []map[string]any{}
 for _, id := range rt.focusOrder {
  row := map[string]any{"id":id,"labels":labels[id],"tab_stop":rt.tabStop(id),"group":rt.groupOf(id)}
  for _, n := range tree.Nodes { if n.ID == id { row["access"] = n } }
  order = append(order,row)
 }
 b, err := json.Marshal(map[string]any{"focused":rt.focused,"focus_visible":rt.focusVisible,"modal":rt.modal,"focus_chain":rt.focusChain(),"focus_order":order,"at_tree":tree})
 if err != nil { panic(err) }; return string(b)
}
''')
import difflib
(OUT / 'diagnostic-only.diff').write_text(''.join(difflib.unified_diff((ROOT/'native/app/source_language_rename_tab_a15_test.go').read_text().splitlines(True),source.splitlines(True),fromfile='original/native/app/source_language_rename_tab_a15_test.go',tofile='evidence-copy/native/app/source_language_rename_tab_a15_test.go')))
print('Prepared isolated copy:', TREE, 'baseline files:', len(records))
