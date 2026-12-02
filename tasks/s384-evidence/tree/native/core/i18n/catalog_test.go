package i18n

import "testing"

func TestA15S1CatalogExactResources(t *testing.T) {
	if problem := builtinCatalog().validate(); problem != "" {
		t.Fatal(problem)
	}
	// Independent literal oracle: neither text nor schema is derived from the
	// resolver or either production resource set.
	cases := []struct {
		key Key
		zh  string
		en  string
	}{
		{"source.operation.diagnostics", "分析", "Analysis"},
		{"source.operation.symbols", "符号", "Symbols"},
		{"source.operation.definition", "定义", "Definition"},
		{"source.operation.references", "引用", "References"},
		{"source.operation.info", "信息", "Information"},
		{"source.operation.completion", "源码补全", "Source completion"},
		{"source.operation.rename", "本文件符号重命名", "Rename symbol in this file"},
		{"source.completion.title", "源码补全候选", "Source completion candidates"},
		{"source.completion.scope", "仅提供 Go 关键字 / 本文件词，或 JSON 原始键；不做类型检查", "Go keywords and words in this file, or literal JSON keys; no type checking"},
		{"source.completion.empty", "当前请求没有可用的本文件词汇候选", "No vocabulary candidates are available in this file for this request"},
		{"source.completion.shown", "显示前 2 / 5 个候选", "Showing 2 of 5 candidates"},
		{"source.completion.confirm", "确认补全", "Confirm completion"},
		{"source.completion.cancel", "取消补全", "Cancel completion"},
		{"source.completion.row_label", "补全候选：Alpha", "Completion candidate: Alpha"},
	}
	if len(resourceSchema()) != len(cases) || len(resourcesZhCN()) != len(cases) || len(resourcesEn()) != len(cases) {
		t.Fatal("resource key set drift")
	}
	for _, tc := range cases {
		var args []Arg
		switch tc.key {
		case "source.completion.shown":
			args = []Arg{IntArg("shown", 2), IntArg("total", 5)}
		case "source.completion.row_label":
			args = []Arg{TextArg("label", "Alpha")}
		}
		t.Run("zh-CN__"+string(tc.key), func(t *testing.T) {
			assertResolution(t, Resolve("zh-CN", NewMessage(tc.key, args...)), tc.zh, LocaleZhCN, Exact)
		})
		t.Run("en__"+string(tc.key), func(t *testing.T) {
			assertResolution(t, Resolve("en", NewMessage(tc.key, args...)), tc.en, LocaleEn, Exact)
		})
	}
}

func TestA15S1FallbackDisclosure(t *testing.T) {
	key := SourceCompletionTitle
	m := NewMessage(key)
	t.Run("missing-selected", func(t *testing.T) {
		c := builtinCatalog()
		c.en = nil
		assertResolution(t, c.resolve("en", m), "源码补全候选", LocaleZhCN, Fallback, Issue{Code: MissingTranslation, Locale: LocaleEn, Key: key})
	})
	t.Run("missing-default", func(t *testing.T) {
		c := builtinCatalog()
		c.en, c.zh = nil, nil
		assertInvalid(t, c.resolve("en", m), Issue{Code: MissingTranslation, Locale: LocaleEn, Key: key}, Issue{Code: DefaultUnavailable, Locale: LocaleZhCN, Key: key})
		assertInvalid(t, c.resolve("zh-CN", m), Issue{Code: DefaultUnavailable, Locale: LocaleZhCN, Key: key})
	})
	t.Run("bad-template", func(t *testing.T) {
		for _, broken := range []string{"", "{", "}", "{unknown}", "{{{", "\xff"} {
			c := privateCatalog(key, "源码补全候选")
			c.en[0].template = broken
			assertResolution(t, c.resolve("en", m), "源码补全候选", LocaleZhCN, Fallback, Issue{Code: BadTemplate, Locale: LocaleEn, Key: key})
			c.zh[0].template = broken
			assertInvalid(t, c.resolve("en", m), Issue{Code: BadTemplate, Locale: LocaleEn, Key: key}, Issue{Code: DefaultUnavailable, Locale: LocaleZhCN, Key: key})
			assertInvalid(t, c.resolve("zh-CN", m), Issue{Code: DefaultUnavailable, Locale: LocaleZhCN, Key: key})
		}
	})
	t.Run("unsupported-and-missing", func(t *testing.T) {
		c := builtinCatalog()
		c.zh = nil
		assertInvalid(t, c.resolve("fr", m), Issue{Code: UnsupportedLocale}, Issue{Code: DefaultUnavailable, Locale: LocaleZhCN, Key: key})
		assertInvalid(t, c.resolve("fr", NewMessage(SourceCompletionShown)), Issue{Code: UnsupportedLocale}, Issue{Code: MissingArg, Key: SourceCompletionShown, Param: "shown"})
		// Schema failure precedes resource inspection, and every returned Issue
		// slice belongs to the caller, including compound failures.
		r := c.resolve("fr", m)
		r.Issues[0].Code = "corrupted"
		assertInvalid(t, c.resolve("fr", m), Issue{Code: UnsupportedLocale}, Issue{Code: DefaultUnavailable, Locale: LocaleZhCN, Key: key})
	})
}

func TestA15S1CatalogInvalidNegativeControls(t *testing.T) {
	t.Run("missing", func(t *testing.T) {
		for _, locale := range []Locale{LocaleZhCN, LocaleEn} {
			c := builtinCatalog()
			if locale == LocaleZhCN {
				c.zh = c.zh[1:]
			} else {
				c.en = c.en[1:]
			}
			if got := c.validate(); got != "catalog-missing" {
				t.Fatalf("%s: %s", locale, got)
			}
		}
	})
	t.Run("duplicate", func(t *testing.T) {
		for _, domain := range []string{"schema", "zh", "en"} {
			c := builtinCatalog()
			switch domain {
			case "schema":
				c.schema = append(c.schema, c.schema[0])
			case "zh":
				c.zh = append(c.zh, c.zh[0])
			case "en":
				c.en = append(c.en, c.en[0])
			}
			if got := c.validate(); got != "catalog-duplicate" {
				t.Fatalf("%s: %s", domain, got)
			}
		}
	})
	t.Run("placeholder-shape", func(t *testing.T) {
		for _, broken := range []string{"no placeholder", "{unknown}", "{label", "label}", "{label}}", "{{label}}", "{label}{missing}"} {
			c := privateCatalog("test.shape", broken, paramSpec{"label", textKind})
			if got := c.validate(); got != "catalog-placeholder-shape" {
				t.Fatalf("%q: %s", broken, got)
			}
		}
		for _, specs := range [][]paramSpec{{{"label", textKind}, {"label", textKind}}, {{"label", 99}}, {{"Bad", textKind}}} {
			if got := privateCatalog("test.shape", "{label}", specs...).validate(); got != "catalog-placeholder-shape" {
				t.Fatalf("invalid schema accepted: %s", got)
			}
		}
	})
	t.Run("empty", func(t *testing.T) {
		c := privateCatalog("test.empty", "")
		if got := c.validate(); got != "catalog-empty" {
			t.Fatal(got)
		}
	})
	t.Run("invalid-utf8", func(t *testing.T) {
		c := privateCatalog("test.utf8", "\xff")
		if got := c.validate(); got != "catalog-invalid-utf8" {
			t.Fatal(got)
		}
	})
}
