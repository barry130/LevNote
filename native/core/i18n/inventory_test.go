package i18n

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"
)

type inventoryScope struct{ File, Function, Receiver string }
type inventoryKey struct {
	Key    Key
	Params map[string]string
}
type inventoryUse struct {
	UseID, Anchor, Original, Purpose, Owner, Status, NextGate string
	Key                                                   Key
}
type inventoryClass struct{ Anchor, Original, Class, Purpose string }
type stringInventory struct {
	Schema          int
	Scopes          []inventoryScope
	Keys            []inventoryKey
	Uses            []inventoryUse
	Classifications []inventoryClass
	Operations      map[string]string
}
type observedString struct{ Anchor, Original string }

func readInventory(t *testing.T) stringInventory {
	t.Helper()
	data, err := os.ReadFile("testdata/a15s1-strings.json")
	if err != nil {
		t.Fatal(err)
	}
	var inv stringInventory
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&inv); err != nil {
		t.Fatal(err)
	}
	return inv
}

func readInventorySources(t *testing.T) map[string][]byte {
	t.Helper()
	sources := make(map[string][]byte)
	for _, name := range []string{"../../app/source_language_ui.go", "../../app/source_language_completion.go", "../../formats/code/service.go"} {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal("inventory-missing-source: ", err)
		}
		sources[name] = data
	}
	return sources
}

func expression(node ast.Node) string {
	var out bytes.Buffer
	if err := format.Node(&out, token.NewFileSet(), node); err != nil {
		return "<invalid-expression>"
	}
	return out.String()
}

func unparenExpression(expr ast.Expr) ast.Expr {
	if paren, ok := expr.(*ast.ParenExpr); ok {
		return unparenExpression(paren.X)
	}
	return expr
}

func callName(expr ast.Expr) string {
	switch n := expr.(type) {
	case *ast.Ident:
		return n.Name
	case *ast.SelectorExpr:
		return callName(n.X) + "." + n.Sel.Name
	case *ast.CallExpr:
		return callName(n.Fun)
	}
	return expression(expr)
}

func scopeFunction(file *ast.File, scope inventoryScope) *ast.FuncDecl {
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Name.Name != scope.Function {
			continue
		}
		receiver := ""
		if fn.Recv != nil && len(fn.Recv.List) == 1 {
			receiver = expression(fn.Recv.List[0].Type)
		}
		if receiver == scope.Receiver {
			return fn
		}
	}
	return nil
}

// Semantic anchors use function, call chain/branch, argument and same-shape
// occurrence. No line number, translated-text ID or source hash is an oracle.
func observeScope(fn *ast.FuncDecl) ([]observedString, []observedString) {
	var literals, raw []observedString
	counts := map[string]int{}
	add := func(dst *[]observedString, base, original string) {
		counts[base]++
		*dst = append(*dst, observedString{fn.Name.Name + "|" + base + "|" + strconv.Itoa(counts[base]), original})
	}
	var stack []ast.Node
	ast.Inspect(fn.Body, func(node ast.Node) bool {
		if node == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		var parent ast.Node
		if len(stack) > 0 {
			parent = stack[len(stack)-1]
		}
		stack = append(stack, node)
		if lit, ok := node.(*ast.BasicLit); ok && lit.Kind == token.STRING {
			value, _ := strconv.Unquote(lit.Value)
			base := ""
			switch p := parent.(type) {
			case *ast.CallExpr:
				for i, arg := range p.Args {
					if arg == lit {
						base = "call:" + callName(p.Fun) + ":arg:" + strconv.Itoa(i)
					}
				}
			case *ast.BinaryExpr:
				base = "binary:" + p.Op.String() + ":" + expression(p.Y)
			case *ast.ReturnStmt:
				base = "return"
				for _, ancestor := range stack {
					if clause, ok := ancestor.(*ast.CaseClause); ok && len(clause.List) == 1 {
						base = "case:" + expression(clause.List[0]) + ":return"
					}
				}
			}
			if base == "" {
				base = "unclassified:" + fmt.Sprintf("%T", parent)
			}
			add(&literals, base, value)
		}
		if call, ok := node.(*ast.CallExpr); ok {
			name := callName(call.Fun)
			if name == "ui.Text" || name == "workbenchButton" || strings.HasSuffix(name, ".Label") {
				index := 0
				if name == "ui.Text" || name == "workbenchButton" {
					index = 1
				}
				if len(call.Args) > index {
					arg := call.Args[index]
					if _, literal := arg.(*ast.BasicLit); !literal {
						add(&raw, "display:"+name, expression(arg))
					}
				}
			}
			if name == "a.queueSourceLanguageAction" && len(call.Args) == 2 {
				if _, literal := call.Args[1].(*ast.BasicLit); !literal {
					add(&raw, "action-id:"+name, expression(call.Args[1]))
				}
			}
		}
		if ret, ok := node.(*ast.ReturnStmt); ok && len(ret.Results) == 1 {
			value := expression(ret.Results[0])
			if _, literal := ret.Results[0].(*ast.BasicLit); !literal {
				add(&raw, "return-expression", value)
			}
		}
		return true
	})
	return literals, raw
}

func checkInventory(inv stringInventory, sources map[string][]byte) string {
	if inv.Schema != 1 || len(inv.Scopes) != 2 || len(inv.Keys) != 14 || len(inv.Uses) != 17 {
		return "inventory-missing-key"
	}
	wantScopes := []inventoryScope{
		{"../../app/source_language_ui.go", "sourceLanguageOperation", ""},
		{"../../app/source_language_completion.go", "sourceCompletionPanel", "*App"},
	}
	if !reflect.DeepEqual(inv.Scopes, wantScopes) {
		return "inventory-missing-source"
	}
	keys := map[Key]bool{}
	for _, item := range inv.Keys {
		if keys[item.Key] {
			return "inventory-missing-key"
		}
		keys[item.Key] = true
		schema, ok := builtinCatalog().schemaFor(item.Key)
		want := map[string]string{}
		for _, p := range schema.params {
			kind := "string"
			if p.kind == intKind {
				kind = "int64"
			}
			want[p.name] = kind
		}
		if !ok || !reflect.DeepEqual(want, item.Params) {
			return "inventory-missing-key"
		}
	}
	uses := map[string]inventoryUse{}
	ids := map[string]bool{}
	for _, use := range inv.Uses {
		if !keys[use.Key] || use.Status != "planned-unwired" || use.Owner != "A15-UI-consumer" || use.NextGate != "A15-UI/B6" || use.Purpose == "" || use.UseID == "" || ids[use.UseID] {
			return "inventory-missing-key"
		}
		if _, duplicate := uses[use.Anchor]; duplicate {
			return "inventory-missing-key"
		}
		ids[use.UseID], uses[use.Anchor] = true, use
	}
	classes := map[string]inventoryClass{}
	for _, class := range inv.Classifications {
		if _, duplicate := classes[class.Anchor]; duplicate || class.Purpose == "" || class.Class != "raw-param" && class.Class != "technical-id" {
			return "inventory-unclassified-label"
		}
		classes[class.Anchor] = class
	}
	seenUses, seenClasses := map[string]bool{}, map[string]bool{}
	var operationFunction *ast.FuncDecl
	for _, scope := range inv.Scopes {
		data, ok := sources[scope.File]
		if !ok || len(data) == 0 {
			return "inventory-missing-source"
		}
		file, err := parser.ParseFile(token.NewFileSet(), scope.File, data, 0)
		if err != nil {
			return "inventory-missing-source"
		}
		fn := scopeFunction(file, scope)
		if fn == nil {
			return "inventory-missing-source"
		}
		if scope.Function == "sourceLanguageOperation" {
			operationFunction = fn
		}
		literals, raw := observeScope(fn)
		for _, obs := range literals {
			if use, ok := uses[obs.Anchor]; ok {
				if use.Original != obs.Original {
					return "inventory-changed-literal"
				}
				seenUses[obs.Anchor] = true
			} else if class, ok := classes[obs.Anchor]; ok {
				if class.Original != obs.Original || class.Class != "technical-id" {
					return "inventory-changed-literal"
				}
				seenClasses[obs.Anchor] = true
			} else if strings.Contains(obs.Anchor, "Label") {
				return "inventory-unclassified-label"
			} else {
				return "inventory-new-ui-literal"
			}
		}
		for _, obs := range raw {
			if use, ok := uses[obs.Anchor]; ok {
				if use.Original != obs.Original {
					return "inventory-changed-literal"
				}
				seenUses[obs.Anchor] = true
				continue
			}
			class, ok := classes[obs.Anchor]
			if !ok || class.Original != obs.Original {
				return "inventory-unclassified-label"
			}
			kind := "technical-id"
			if strings.Contains(obs.Original, ".label") || strings.Contains(obs.Original, "fmt.Sprintf") {
				kind = "raw-param"
			}
			if class.Class != kind {
				return "inventory-unclassified-label"
			}
			seenClasses[obs.Anchor] = true
		}
	}
	if len(seenUses) != len(uses) {
		return "inventory-missing-key"
	}
	if len(seenClasses) != len(classes) {
		return "inventory-unclassified-label"
	}
	completionBindings := map[string]Key{
		"call:ui.Text:arg:1|1": SourceCompletionTitle,
		"call:ui.Text.Label:arg:0|1": SourceCompletionTitle,
		"call:ui.Text:arg:1|2": SourceCompletionScope,
		"call:ui.Text:arg:1|3": SourceCompletionEmpty,
		"call:fmt.Sprintf:arg:0|1": SourceCompletionShown,
		"call:workbenchButton:arg:1|1": SourceCompletionConfirm,
		"call:workbenchButton.Label:arg:0|1": SourceCompletionConfirm,
		"call:workbenchButton:arg:1|2": SourceCompletionCancel,
		"call:workbenchButton.Label:arg:0|2": SourceCompletionCancel,
		"binary:+:rows[i].label|1": SourceCompletionRowLabel,
	}
	for anchor, key := range completionBindings {
		if uses["sourceCompletionPanel|"+anchor].Key != key {
			return "inventory-missing-key"
		}
	}
	data, ok := sources["../../formats/code/service.go"]
	if !ok || len(data) == 0 {
		return "inventory-missing-source"
	}
	file, err := parser.ParseFile(token.NewFileSet(), "service.go", data, 0)
	if err != nil {
		return "inventory-missing-source"
	}
	operations := map[string]string{}
	type constantSpec struct {
		typeName string
		value    ast.Expr
		original string
	}
	constants := map[string]constantSpec{}
	for _, decl := range file.Decls {
		g, ok := decl.(*ast.GenDecl)
		if !ok || g.Tok != token.CONST {
			continue
		}
		inheritedType := ""
		inheritedValues := []ast.Expr(nil)
		for _, spec := range g.Specs {
			v := spec.(*ast.ValueSpec)
			if v.Type != nil {
				inheritedType = expression(unparenExpression(v.Type))
				inheritedValues = v.Values
			} else if len(v.Values) != 0 {
				inheritedType = ""
				inheritedValues = v.Values
			}
			values := v.Values
			if len(values) == 0 {
				values = inheritedValues
			}
			for i, name := range v.Names {
				value := "<implicit>"
				if i < len(values) {
					value = expression(values[i])
				}
				var valueExpr ast.Expr
				if i < len(values) {
					valueExpr = values[i]
				}
				constants[name.Name] = constantSpec{inheritedType, valueExpr, value}
			}
		}
	}
	// Resolve after collecting declarations: constant references may be forward,
	// chained, parenthesized or part of a typed string concatenation.
	resolving := map[string]bool{}
	var operationExpression func(ast.Expr) bool
	var operationConstant func(string) bool
	operationConstant = func(name string) bool {
		constant, ok := constants[name]
		if !ok || resolving[name] {
			return false
		}
		if constant.typeName != "" {
			return constant.typeName == "ServiceOperation"
		}
		resolving[name] = true
		operation := operationExpression(constant.value)
		delete(resolving, name)
		return operation
	}
	operationExpression = func(expr ast.Expr) bool {
		switch value := expr.(type) {
		case *ast.CallExpr:
			return expression(unparenExpression(value.Fun)) == "ServiceOperation"
		case *ast.Ident:
			return operationConstant(value.Name)
		case *ast.ParenExpr:
			return operationExpression(value.X)
		case *ast.BinaryExpr:
			return operationExpression(value.X) || operationExpression(value.Y)
		}
		return false
	}
	for name, constant := range constants {
		if operationConstant(name) {
			operations[name] = constant.original
		}
	}
	if !reflect.DeepEqual(operations, inv.Operations) {
		return "inventory-extra-enum"
	}
	// Bind each known branch to its resource; do not merely count literals.
	branches := map[string]Key{
		"code.ServiceDiagnostics": SourceOperationDiagnostics, "code.ServiceSymbols": SourceOperationSymbols,
		"code.ServiceDefinition": SourceOperationDefinition, "code.ServiceReferences": SourceOperationReferences,
		"code.ServiceInfo": SourceOperationInfo, "code.ServiceCompletion": SourceOperationCompletion, "code.ServiceRename": SourceOperationRename,
	}
	branchCount := 0
	ast.Inspect(operationFunction, func(node ast.Node) bool {
		clause, ok := node.(*ast.CaseClause)
		if !ok || len(clause.List) == 0 {
			return true
		}
		branchCount++
		if len(clause.List) != 1 {
			branchCount += 100
			return true
		}
		name := expression(clause.List[0])
		anchor := "sourceLanguageOperation|case:" + name + ":return|1"
		if use, ok := uses[anchor]; !ok || use.Key != branches[name] || branches[name] == "" {
			branchCount += 100
		}
		return true
	})
	if branchCount != 7 {
		return "inventory-extra-enum"
	}
	return ""
}

func TestA15S1InventoryMatchesSource(t *testing.T) {
	for _, name := range []string{"operations", "completion"} {
		t.Run(name, func(t *testing.T) {
			if problem := checkInventory(readInventory(t), readInventorySources(t)); problem != "" {
				t.Fatal(problem)
			}
		})
	}
}

func TestA15S1InventoryClassification(t *testing.T) {
	t.Run("planned-unwired", func(t *testing.T) {
		inv := readInventory(t)
		sources := readInventorySources(t)
		if problem := checkInventory(inv, sources); problem != "" {
			t.Fatal(problem)
		}
		for i := range inv.Uses {
			for _, forbidden := range []string{"migrated", "accepted"} {
				copy := readInventory(t)
				copy.Uses[i].Status = forbidden
				if checkInventory(copy, sources) != "inventory-missing-key" {
					t.Fatal("false migration claim accepted")
				}
			}
		}
	})
	for _, kind := range []string{"raw-param", "technical-id"} {
		t.Run(kind, func(t *testing.T) {
			inv := readInventory(t)
			if problem := checkInventory(inv, readInventorySources(t)); problem != "" {
				t.Fatal(problem)
			}
			var anchors []string
			for _, class := range inv.Classifications {
				if class.Class == kind {
					anchors = append(anchors, class.Anchor)
				}
			}
			sort.Strings(anchors)
			want := 14
			if kind == "raw-param" {
				want = 4
			}
			if len(anchors) != want {
				t.Fatalf("%s: got %d classifications, want %d: %v", kind, len(anchors), want, anchors)
			}
		})
	}
}

func TestA15S1InventoryDriftNegativeControls(t *testing.T) {
	for _, name := range []string{"missing-source", "changed-literal", "new-ui-literal", "extra-enum", "unclassified-label", "missing-key", "implicit-extra-enum", "dynamic-workbench-label"} {
		t.Run(name, func(t *testing.T) {
			inv, sources := readInventory(t), readInventorySources(t)
			switch name {
			case "missing-source":
				delete(sources, "../../app/source_language_ui.go")
			case "changed-literal":
				path := "../../app/source_language_ui.go"
				sources[path] = bytes.Replace(sources[path], []byte(`return "分析"`), []byte(`return "分析改动"`), 1)
			case "new-ui-literal", "unclassified-label":
				path := "../../app/source_language_completion.go"
				addition := `ui.Text(c, "new untranslated text")`
				if name == "unclassified-label" {
					addition = `ui.Text(c, rows[0].label).Label("unclassified label")`
				}
				needle := []byte("s.listLifetime.built = true\n}")
				replacement := []byte(addition + "\n\t" + string(needle))
				if !bytes.Contains(sources[path], needle) {
					t.Fatal("negative control anchor missing")
				}
				sources[path] = bytes.Replace(sources[path], needle, replacement, 1)
			case "extra-enum":
				path := "../../formats/code/service.go"
				sources[path] = append(append([]byte(nil), sources[path]...), []byte("\nconst ServiceNewA15 ServiceOperation = \"new-a15\"\n")...)
			case "implicit-extra-enum":
				path := "../../formats/code/service.go"
				for _, addition := range []string{
					"\nconst ServiceNewA15 = ServiceOperation(\"new-a15\")\n",
					"\nconst ServiceNewA15 = (ServiceOperation)(\"new-a15\")\n",
					"\nconst ServiceNewA15 (ServiceOperation) = \"new-a15\"\n",
					"\nconst ServiceNewA15 = (((ServiceOperation)))(\"new-a15\")\n",
					"\nconst ServiceNewA15 (((ServiceOperation))) = \"new-a15\"\n",
					"\nconst ServiceNewA15 = ServiceDiagnostics\n",
					"\nconst ServiceNewA15 = (ServiceLaterA15)\nconst ServiceLaterA15 = ServiceDiagnostics + \"-new\"\n",
					"\nconst (ServiceNewA15 = ServiceOperation(\"new-a15\"); ServiceNextA15)\n",
				} {
					fixture := readInventorySources(t)
					fixture[path] = append(append([]byte(nil), fixture[path]...), []byte(addition)...)
					if got := checkInventory(inv, fixture); got != "inventory-extra-enum" {
						t.Fatalf("implicit enum %q got %q, want inventory-extra-enum", addition, got)
					}
				}
				return
			case "dynamic-workbench-label":
				path := "../../app/source_language_completion.go"
				needle := []byte("s.listLifetime.built = true\n}")
				replacement := []byte("workbenchButton(c, a.Message)\n\t" + string(needle))
				if !bytes.Contains(sources[path], needle) {
					t.Fatal("negative control anchor missing")
				}
				sources[path] = bytes.Replace(sources[path], needle, replacement, 1)
			case "missing-key":
				inv.Keys = inv.Keys[1:]
			}
			want := "inventory-" + name
			if name == "implicit-extra-enum" {
				want = "inventory-extra-enum"
			} else if name == "dynamic-workbench-label" {
				want = "inventory-unclassified-label"
			}
			if got := checkInventory(inv, sources); got != want {
				t.Fatalf("negative control got %q, want %q", got, want)
			}
		})
	}
}
