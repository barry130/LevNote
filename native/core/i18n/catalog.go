package i18n

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// Raw slices preserve duplicate entries until validation. These private seams
// let tests exercise the production algorithm without mutating global data.
type paramSpec struct {
	name string
	kind argKind
}
type schemaEntry struct {
	key    Key
	params []paramSpec
}
type resourceEntry struct {
	key      Key
	template string
}
type catalog struct {
	schema []schemaEntry
	zh     []resourceEntry
	en     []resourceEntry
}
type templatePart struct{ literal, name string }

// Resolve returns both the complete text and every applicable diagnostic.
func Resolve(requested Locale, message Message) Resolution {
	return builtinCatalog().resolve(requested, message)
}

func builtinCatalog() catalog {
	return catalog{schema: resourceSchema(), zh: resourcesZhCN(), en: resourcesEn()}
}

func chooseLocale(requested Locale) (Locale, IssueCode) {
	switch requested {
	case "", "zh", "zh-cn", "zh-CN":
		return LocaleZhCN, ""
	case "en", "en-US", "en-us", "en-GB":
		return LocaleEn, ""
	}
	if len(requested) > maxLocaleBytes {
		return LocaleZhCN, LocaleLimit
	}
	parts := strings.Split(string(requested), "-")
	for i, p := range parts {
		if len(p) == 0 || len(p) > 8 || i == 0 && len(p) < 2 {
			return LocaleZhCN, InvalidLocale
		}
		for j := range p {
			c := p[j]
			if !(c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || i > 0 && c >= '0' && c <= '9') {
				return LocaleZhCN, InvalidLocale
			}
		}
	}
	return LocaleZhCN, UnsupportedLocale
}

func (c catalog) schemaFor(key Key) (schemaEntry, bool) {
	var found schemaEntry
	count := 0
	for _, entry := range c.schema {
		if entry.key == key {
			found = entry
			count++
		}
	}
	return found, count == 1
}

func resourceFor(entries []resourceEntry, key Key) (string, bool) {
	value, count := "", 0
	for _, entry := range entries {
		if entry.key == key {
			value = entry.template
			count++
		}
	}
	return value, count == 1
}

func schemaProblem(schema schemaEntry, args []Arg) (IssueCode, string) {
	// Missing, extra, then wrong-kind; lexical order within each class.
	first := func(names []string) string {
		value := ""
		for _, name := range names {
			if value == "" || name < value {
				value = name
			}
		}
		return value
	}
	var missing, extra, wrong []string
	for _, p := range schema.params {
		found := false
		for _, a := range args {
			if p.name == a.name {
				found = true
				if p.kind != a.kind {
					wrong = append(wrong, p.name)
				}
			}
		}
		if !found {
			missing = append(missing, p.name)
		}
	}
	for _, a := range args {
		found := false
		for _, p := range schema.params {
			found = found || a.name == p.name
		}
		if !found {
			extra = append(extra, a.name)
		}
	}
	for _, pair := range []struct {
		code  IssueCode
		names []string
	}{{MissingArg, missing}, {ExtraArg, extra}, {WrongKind, wrong}} {
		if name := first(pair.names); name != "" {
			return pair.code, name
		}
	}
	return "", ""
}

func (c catalog) resolve(requested Locale, message Message) Resolution {
	locale, localeCode := chooseLocale(requested)
	result := Resolution{Status: Exact}
	add := func(code IssueCode, resourceLocale Locale, key Key, param string) {
		result.Issues = append(result.Issues, Issue{Code: code, Locale: resourceLocale, Key: key, Param: param})
	}
	fatal := func(code IssueCode) Resolution {
		result.Text = "[i18n:" + string(code) + "]"
		result.Status = Invalid
		result.EffectiveLocale = ""
		return result
	}
	if localeCode != "" {
		add(localeCode, "", "", "")
	}
	if message.failure.Code != "" {
		result.Issues = append(result.Issues, message.failure)
		return fatal(message.failure.Code)
	}
	if !validKey(message.key) {
		add(InvalidKey, "", "", "")
		return fatal(InvalidKey)
	}
	schema, exists := c.schemaFor(message.key)
	if !exists {
		add(MissingKey, "", message.key, "")
		return fatal(MissingKey)
	}
	if code, param := schemaProblem(schema, message.args); code != "" {
		add(code, "", message.key, param)
		return fatal(code)
	}
	entries := c.zh
	if locale == LocaleEn {
		entries = c.en
	}
	template, exists := resourceFor(entries, message.key)
	parts, valid := parseTemplate(template, schema)
	if !exists || !valid {
		if locale != LocaleZhCN {
			code := BadTemplate
			if !exists {
				code = MissingTranslation
			}
			add(code, locale, message.key, "")
			locale = LocaleZhCN
			template, exists = resourceFor(c.zh, message.key)
			parts, valid = parseTemplate(template, schema)
		}
		if !exists || !valid {
			add(DefaultUnavailable, LocaleZhCN, message.key, "")
			return fatal(DefaultUnavailable)
		}
	}
	text, ok := render(parts, message.args)
	if !ok {
		add(ResultLimit, locale, message.key, "")
		return fatal(ResultLimit)
	}
	result.Text, result.EffectiveLocale = text, locale
	if len(result.Issues) != 0 {
		result.Status = Fallback
	}
	return result
}

func parseTemplate(template string, schema schemaEntry) ([]templatePart, bool) {
	if template == "" || len(template) > maxResultBytes || !utf8.ValidString(template) || len(schema.params) > maxArgs {
		return nil, false
	}
	seen := make(map[string]bool, len(schema.params))
	for _, p := range schema.params {
		if !validName(p.name) || p.kind != textKind && p.kind != intKind {
			return nil, false
		}
		if _, duplicate := seen[p.name]; duplicate {
			return nil, false
		}
		seen[p.name] = false
	}
	var parts []templatePart
	start := 0
	for i := 0; i < len(template); {
		if template[i] != '{' && template[i] != '}' {
			i++
			continue
		}
		if start < i {
			parts = append(parts, templatePart{literal: template[start:i]})
		}
		if i+1 < len(template) && template[i] == template[i+1] {
			parts = append(parts, templatePart{literal: template[i : i+1]})
			i += 2
		} else {
			if template[i] != '{' {
				return nil, false
			}
			end := strings.IndexByte(template[i+1:], '}')
			if end < 0 {
				return nil, false
			}
			end += i + 1
			name := template[i+1 : end]
			if _, exists := seen[name]; !exists {
				return nil, false
			}
			seen[name] = true
			parts = append(parts, templatePart{name: name})
			i = end + 1
		}
		start = i
	}
	if start < len(template) {
		parts = append(parts, templatePart{literal: template[start:]})
	}
	for _, present := range seen {
		if !present {
			return nil, false
		}
	}
	return parts, true
}

func render(parts []templatePart, args []Arg) (string, bool) {
	// At most eight bounded argument encodings; validate the complete expanded
	// size before allocating any result, including repeated placeholders.
	values := make(map[string]string, len(args))
	for _, a := range args {
		value := a.text
		if a.kind == intKind {
			value = strconv.FormatInt(a.integer, 10)
		}
		values[a.name] = value
	}
	size := 0
	for _, part := range parts {
		n := len(part.literal)
		if part.name != "" {
			n = len(values[part.name])
		}
		if n > maxResultBytes-size {
			return "", false
		}
		size += n
	}
	var out strings.Builder
	out.Grow(size)
	for _, part := range parts {
		if part.name == "" {
			out.WriteString(part.literal)
		} else {
			out.WriteString(values[part.name])
		}
	}
	return out.String(), true
}

// validate checks every raw entry before any lookup can hide duplicates.
// Its diagnostics belong to catalog validation, separate from runtime Issues.
func (c catalog) validate() string {
	keys := make(map[Key]bool, len(c.schema))
	for _, schema := range c.schema {
		if keys[schema.key] {
			return "catalog-duplicate"
		}
		keys[schema.key] = true
		if !validKey(schema.key) {
			return "catalog-placeholder-shape"
		}
	}
	for _, entries := range [][]resourceEntry{c.zh, c.en} {
		seen := make(map[Key]bool, len(entries))
		for _, entry := range entries {
			if seen[entry.key] {
				return "catalog-duplicate"
			}
			seen[entry.key] = true
			schema, ok := c.schemaFor(entry.key)
			if !ok {
				return "catalog-placeholder-shape"
			}
			if entry.template == "" {
				return "catalog-empty"
			}
			if !utf8.ValidString(entry.template) {
				return "catalog-invalid-utf8"
			}
			if _, ok := parseTemplate(entry.template, schema); !ok {
				return "catalog-placeholder-shape"
			}
		}
		for _, schema := range c.schema {
			if !seen[schema.key] {
				return "catalog-missing"
			}
		}
	}
	return ""
}
