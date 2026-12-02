package i18n

import (
	"go/ast"
	"go/parser"
	"go/token"
	"math"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func assertResolution(t *testing.T, got Resolution, text string, locale Locale, status Status, issues ...Issue) {
	t.Helper()
	if got.Text != text || got.EffectiveLocale != locale || got.Status != status || !reflect.DeepEqual(got.Issues, issues) {
		t.Fatalf("resolution = %#v; want text=%q locale=%q status=%q issues=%#v", got, text, locale, status, issues)
	}
}

func assertInvalid(t *testing.T, got Resolution, issues ...Issue) {
	t.Helper()
	assertResolution(t, got, "[i18n:"+string(issues[len(issues)-1].Code)+"]", "", Invalid, issues...)
}

func privateCatalog(key Key, template string, params ...paramSpec) catalog {
	return catalog{
		schema: []schemaEntry{{key, params}},
		zh:     []resourceEntry{{key, template}},
		en:     []resourceEntry{{key, template}},
	}
}

func TestA15S1MessageSnapshotsArgs(t *testing.T) {
	args := []Arg{TextArg("label", "Alpha")}
	m := NewMessage(SourceCompletionRowLabel, args...)
	args[0] = TextArg("label", "changed")
	assertResolution(t, Resolve("en", m), "Completion candidate: Alpha", LocaleEn, Exact)
	for _, a := range m.args {
		if a.name != "label" || a.text != "Alpha" {
			t.Fatalf("snapshot changed: %#v", m)
		}
	}
	rejected := NewMessage(SourceCompletionRowLabel, TextArg("label", strings.Repeat("x", 4097)))
	if rejected.key != "" || len(rejected.args) != 0 || rejected.failure != (Issue{Code: ArgTextLimit, Key: SourceCompletionRowLabel, Param: "label"}) {
		t.Fatalf("rejection retained input: %#v", rejected)
	}
}

func TestA15S1LocaleResolution(t *testing.T) {
	m := NewMessage(SourceOperationDiagnostics)
	t.Run("default", func(t *testing.T) { assertResolution(t, Resolve("", m), "分析", LocaleZhCN, Exact) })
	t.Run("zh-CN", func(t *testing.T) { assertResolution(t, Resolve("zh-CN", m), "分析", LocaleZhCN, Exact) })
	t.Run("zh-alias", func(t *testing.T) {
		for _, locale := range []Locale{"zh", "zh-cn"} {
			assertResolution(t, Resolve(locale, m), "分析", LocaleZhCN, Exact)
		}
	})
	t.Run("en", func(t *testing.T) { assertResolution(t, Resolve("en", m), "Analysis", LocaleEn, Exact) })
	t.Run("en-US", func(t *testing.T) {
		for _, locale := range []Locale{"en-US", "en-us", "en-GB"} {
			assertResolution(t, Resolve(locale, m), "Analysis", LocaleEn, Exact)
		}
	})
	t.Run("unsupported", func(t *testing.T) {
		for _, locale := range []Locale{"fr", "zh-Hant", "en-gb", "EN", "ZH-CN"} {
			assertResolution(t, Resolve(locale, m), "分析", LocaleZhCN, Fallback, Issue{Code: UnsupportedLocale})
		}
	})
	t.Run("malformed", func(t *testing.T) {
		for _, locale := range []Locale{"en_US", "en--US", " ", " en", "中文", "e", "en-", "-en", "abcdefghi", "en-abcdefghi", "en-🙂"} {
			assertResolution(t, Resolve(locale, m), "分析", LocaleZhCN, Fallback, Issue{Code: InvalidLocale})
		}
	})
}

func TestA15S1NamedInterpolation(t *testing.T) {
	t.Run("counts", func(t *testing.T) {
		m := NewMessage(SourceCompletionShown, IntArg("shown", 2), IntArg("total", 5))
		assertResolution(t, Resolve("zh-CN", m), "显示前 2 / 5 个候选", LocaleZhCN, Exact)
		assertResolution(t, Resolve("en", m), "Showing 2 of 5 candidates", LocaleEn, Exact)
	})
	t.Run("reordered", func(t *testing.T) {
		a := NewMessage(SourceCompletionShown, IntArg("shown", 2), IntArg("total", 5))
		b := NewMessage(SourceCompletionShown, IntArg("total", 5), IntArg("shown", 2))
		for _, locale := range []Locale{"zh-CN", "en", "fr"} {
			if !reflect.DeepEqual(Resolve(locale, a), Resolve(locale, b)) {
				t.Fatalf("argument order changed %s", locale)
			}
		}
	})
	t.Run("opaque", func(t *testing.T) {
		value := "C:\\资料\\A{shown}%🙂.go\nEACCES: denied {label} %s"
		m := NewMessage(SourceCompletionRowLabel, TextArg("label", value))
		assertResolution(t, Resolve("zh-CN", m), "补全候选："+value, LocaleZhCN, Exact)
		assertResolution(t, Resolve("en", m), "Completion candidate: "+value, LocaleEn, Exact)
		for _, tc := range []struct{ template, want string }{
			{"{{{label}}}", "{x}"}, {"{label}/{label}", "x/x"}, {"{{}}{label}", "{}x"},
		} {
			c := privateCatalog("test.opaque", tc.template, paramSpec{"label", textKind})
			assertResolution(t, c.resolve("en", NewMessage("test.opaque", TextArg("label", "x"))), tc.want, LocaleEn, Exact)
		}
	})
	t.Run("unicode", func(t *testing.T) {
		value := "中文🙂\r\n组合e\u0301\n\x00"
		m := NewMessage(SourceCompletionRowLabel, TextArg("label", value))
		assertResolution(t, Resolve("en", m), "Completion candidate: "+value, LocaleEn, Exact)
		assertResolution(t, Resolve("zh-CN", m), "补全候选："+value, LocaleZhCN, Exact)
	})
	t.Run("extreme-integers", func(t *testing.T) {
		m := NewMessage(SourceCompletionShown, IntArg("shown", math.MinInt64), IntArg("total", math.MaxInt64))
		assertResolution(t, Resolve("en", m), "Showing -9223372036854775808 of 9223372036854775807 candidates", LocaleEn, Exact)
		assertResolution(t, Resolve("zh-CN", m), "显示前 -9223372036854775808 / 9223372036854775807 个候选", LocaleZhCN, Exact)
	})
}

func TestA15S1MessageRejections(t *testing.T) {
	t.Run("unknown-key", func(t *testing.T) {
		assertInvalid(t, Resolve("en", NewMessage("unknown.key")), Issue{Code: MissingKey, Key: "unknown.key"})
		for _, key := range []Key{"", "Bad", "a..b", "a.", ".a", "中", "a-b", "a.1", Key(strings.Repeat("a", 97))} {
			assertInvalid(t, Resolve("en", NewMessage(key)), Issue{Code: InvalidKey})
		}
		assertInvalid(t, Resolve("en", Message{}), Issue{Code: InvalidKey})
	})
	t.Run("missing-arg", func(t *testing.T) {
		for _, args := range [][]Arg{nil, {IntArg("z", 1), TextArg("total", "bad")}, {TextArg("total", "bad"), IntArg("z", 1)}} {
			assertInvalid(t, Resolve("fr", NewMessage(SourceCompletionShown, args...)), Issue{Code: UnsupportedLocale}, Issue{Code: MissingArg, Key: SourceCompletionShown, Param: "shown"})
		}
		assertInvalid(t, Resolve("", NewMessage(SourceCompletionShown, IntArg("shown", 1))), Issue{Code: MissingArg, Key: SourceCompletionShown, Param: "total"})
	})
	t.Run("extra-arg", func(t *testing.T) {
		for _, args := range [][]Arg{
			{IntArg("z", 1), IntArg("a", 2)}, {IntArg("a", 2), IntArg("z", 1)},
		} {
			assertInvalid(t, Resolve("en", NewMessage(SourceCompletionTitle, args...)), Issue{Code: ExtraArg, Key: SourceCompletionTitle, Param: "a"})
		}
		assertInvalid(t, Resolve("", NewMessage(SourceCompletionShown, TextArg("shown", "bad"), IntArg("total", 5), IntArg("extra", 1))), Issue{Code: ExtraArg, Key: SourceCompletionShown, Param: "extra"})
	})
	t.Run("duplicate-arg", func(t *testing.T) {
		args := []Arg{TextArg("label", "a"), TextArg("label", "b")}
		before := append([]Arg(nil), args...)
		assertInvalid(t, Resolve("en", NewMessage(SourceCompletionRowLabel, args...)), Issue{Code: DuplicateArg, Key: SourceCompletionRowLabel, Param: "label"})
		if !reflect.DeepEqual(args, before) {
			t.Fatal("construction changed caller's arguments")
		}
		for _, args := range [][]Arg{
			{TextArg("z", "\xff"), TextArg("a", "1"), TextArg("a", "2"), Arg{name: "z", kind: 99}},
			{Arg{name: "z", kind: 99}, TextArg("a", "2"), TextArg("a", "1"), TextArg("z", "\xff")},
		} {
			assertInvalid(t, Resolve("", NewMessage(SourceCompletionTitle, args...)), Issue{Code: DuplicateArg, Key: SourceCompletionTitle, Param: "a"})
		}
	})
	t.Run("wrong-kind", func(t *testing.T) {
		assertInvalid(t, Resolve("en", NewMessage(SourceCompletionRowLabel, IntArg("label", 1))), Issue{Code: WrongKind, Key: SourceCompletionRowLabel, Param: "label"})
		assertInvalid(t, Resolve("en", NewMessage(SourceCompletionShown, TextArg("total", "5"), TextArg("shown", "2"))), Issue{Code: WrongKind, Key: SourceCompletionShown, Param: "shown"})
		for _, args := range [][]Arg{
			{Arg{name: "z", kind: 99}, Arg{name: "a", kind: 0}, TextArg("large", strings.Repeat("x", 4097))},
			{TextArg("large", strings.Repeat("x", 4097)), Arg{name: "a", kind: 0}, Arg{name: "z", kind: 99}},
		} {
			assertInvalid(t, Resolve("", NewMessage(SourceCompletionTitle, args...)), Issue{Code: InvalidArg, Key: SourceCompletionTitle, Param: "a"})
		}
	})
	t.Run("invalid-utf8", func(t *testing.T) {
		value := "\xff"
		assertInvalid(t, Resolve("en", NewMessage(SourceCompletionRowLabel, TextArg("label", value))), Issue{Code: InvalidUTF8, Key: SourceCompletionRowLabel, Param: "label"})
		if value != "\xff" {
			t.Fatal("raw input changed")
		}
		for _, name := range []string{"", "Bad", "a.b", "中", strings.Repeat("a", 33)} {
			assertInvalid(t, Resolve("", NewMessage(SourceCompletionTitle, TextArg(name, value))), Issue{Code: InvalidArgName, Key: SourceCompletionTitle})
		}
		for _, args := range [][]Arg{
			{TextArg("z", "\xff"), TextArg("a", "\xfe")}, {TextArg("a", "\xfe"), TextArg("z", "\xff")},
		} {
			assertInvalid(t, Resolve("", NewMessage(SourceCompletionTitle, args...)), Issue{Code: InvalidUTF8, Key: SourceCompletionTitle, Param: "a"})
		}
	})
}

func TestA15S1BudgetBoundaries(t *testing.T) {
	t.Run("locale", func(t *testing.T) {
		locale := Locale("abcdefgh-abcdefgh-abcdefgh-abcde")
		if len(locale) != 32 {
			t.Fatal("bad boundary fixture")
		}
		m := NewMessage(SourceOperationDiagnostics)
		assertResolution(t, Resolve(locale, m), "分析", LocaleZhCN, Fallback, Issue{Code: UnsupportedLocale})
		assertResolution(t, Resolve(locale+"f", m), "分析", LocaleZhCN, Fallback, Issue{Code: LocaleLimit})
	})
	t.Run("key", func(t *testing.T) {
		key := Key(strings.Repeat("a", 96))
		c := privateCatalog(key, "boundary")
		assertResolution(t, c.resolve("", NewMessage(key)), "boundary", LocaleZhCN, Exact)
		assertInvalid(t, c.resolve("", NewMessage(key+"a")), Issue{Code: InvalidKey})
	})
	t.Run("arg-count", func(t *testing.T) {
		var args []Arg
		var specs []paramSpec
		var template strings.Builder
		for i := 0; i < 8; i++ {
			name := "p" + strconv.Itoa(i)
			args = append(args, IntArg(name, int64(i)))
			specs = append(specs, paramSpec{name, intKind})
			template.WriteString("{" + name + "}")
		}
		c := privateCatalog("test.count", template.String(), specs...)
		assertResolution(t, c.resolve("", NewMessage("test.count", args...)), "01234567", LocaleZhCN, Exact)
		args = append(args, TextArg("bad.name", "\xff"))
		assertInvalid(t, c.resolve("", NewMessage("test.count", args...)), Issue{Code: ArgCountLimit, Key: "test.count"})
		assertInvalid(t, c.resolve("", NewMessage("Bad", args...)), Issue{Code: InvalidKey})
	})
	t.Run("arg-text", func(t *testing.T) {
		c := privateCatalog("test.text", "{label}", paramSpec{"label", textKind})
		for _, value := range []string{strings.Repeat("x", 4096), strings.Repeat("🙂", 1024), strings.Repeat("中", 1365) + "x"} {
			assertResolution(t, c.resolve("", NewMessage("test.text", TextArg("label", value))), value, LocaleZhCN, Exact)
			assertInvalid(t, c.resolve("", NewMessage("test.text", TextArg("label", value+"x"))), Issue{Code: ArgTextLimit, Key: "test.text", Param: "label"})
		}
		assertInvalid(t, c.resolve("", NewMessage("test.text", TextArg("z", "\xff"), TextArg("a", strings.Repeat("x", 4097)))), Issue{Code: ArgTextLimit, Key: "test.text", Param: "a"})
	})
	t.Run("result", func(t *testing.T) {
		value := strings.Repeat("🙂", 1024)
		c := privateCatalog("test.result", "{label}{label}{label}{label}", paramSpec{"label", textKind})
		m := NewMessage("test.result", TextArg("label", value))
		assertResolution(t, c.resolve("", m), strings.Repeat(value, 4), LocaleZhCN, Exact)
		c.zh[0].template += "x"
		assertInvalid(t, c.resolve("", m), Issue{Code: ResultLimit, Locale: LocaleZhCN, Key: "test.result"})
		assertInvalid(t, c.resolve("fr", m), Issue{Code: UnsupportedLocale}, Issue{Code: ResultLimit, Locale: LocaleZhCN, Key: "test.result"})
	})
}

func TestA15S1NoAmbientState(t *testing.T) {
	m := NewMessage(SourceCompletionShown, IntArg("shown", 2), IntArg("total", 5))
	for i := 0; i < 20; i++ {
		r := Resolve("fr", m)
		assertResolution(t, r, "显示前 2 / 5 个候选", LocaleZhCN, Fallback, Issue{Code: UnsupportedLocale})
		r.Issues[0] = Issue{Code: "corrupted"}
		assertResolution(t, Resolve("en", m), "Showing 2 of 5 candidates", LocaleEn, Exact)
	}
	// Guard the production dependency boundary and absence of ambient variables.
	allowed := map[string]bool{"unicode/utf8": true, "strconv": true, "strings": true}
	for _, name := range []string{"message.go", "catalog.go", "resources_zh_cn.go", "resources_en.go"} {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		file, err := parser.ParseFile(token.NewFileSet(), name, data, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, imp := range file.Imports {
			path, err := strconv.Unquote(imp.Path.Value)
			if err != nil || !allowed[path] {
				t.Fatalf("ambient dependency in %s: %s", name, imp.Path.Value)
			}
		}
		for _, decl := range file.Decls {
			if g, ok := decl.(*ast.GenDecl); ok && g.Tok == token.VAR {
				t.Fatalf("mutable production global in %s", name)
			}
		}
	}
}
