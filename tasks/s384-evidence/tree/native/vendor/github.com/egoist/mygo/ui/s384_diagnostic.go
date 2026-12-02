package ui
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
