// Package i18n supplies bounded, deterministic messages. It does not select an
// application language or wire resources into existing user interfaces.
package i18n

import "unicode/utf8"

type Key string
type Locale string
type Status string
type IssueCode string

const (
	LocaleZhCN Locale = "zh-CN"
	LocaleEn   Locale = "en"
	Exact      Status = "exact"
	Fallback   Status = "fallback"
	Invalid    Status = "invalid"
)

const (
	SourceOperationDiagnostics Key = "source.operation.diagnostics"
	SourceOperationSymbols     Key = "source.operation.symbols"
	SourceOperationDefinition  Key = "source.operation.definition"
	SourceOperationReferences  Key = "source.operation.references"
	SourceOperationInfo        Key = "source.operation.info"
	SourceOperationCompletion  Key = "source.operation.completion"
	SourceOperationRename      Key = "source.operation.rename"
	SourceCompletionTitle      Key = "source.completion.title"
	SourceCompletionScope      Key = "source.completion.scope"
	SourceCompletionEmpty      Key = "source.completion.empty"
	SourceCompletionShown      Key = "source.completion.shown"
	SourceCompletionConfirm    Key = "source.completion.confirm"
	SourceCompletionCancel     Key = "source.completion.cancel"
	SourceCompletionRowLabel   Key = "source.completion.row_label"
)

const (
	UnsupportedLocale  IssueCode = "unsupported-locale"
	InvalidLocale      IssueCode = "invalid-locale"
	LocaleLimit        IssueCode = "locale-limit"
	InvalidKey         IssueCode = "invalid-key"
	ArgCountLimit      IssueCode = "arg-count-limit"
	InvalidArgName     IssueCode = "invalid-arg-name"
	DuplicateArg       IssueCode = "duplicate-arg"
	InvalidArg         IssueCode = "invalid-arg"
	ArgTextLimit       IssueCode = "arg-text-limit"
	InvalidUTF8        IssueCode = "invalid-utf8"
	MissingKey         IssueCode = "missing-key"
	MissingArg         IssueCode = "missing-arg"
	ExtraArg           IssueCode = "extra-arg"
	WrongKind          IssueCode = "wrong-kind"
	MissingTranslation IssueCode = "missing-translation"
	BadTemplate        IssueCode = "bad-template"
	DefaultUnavailable IssueCode = "default-unavailable"
	ResultLimit        IssueCode = "result-limit"
)

const (
	maxKeyBytes    = 96
	maxLocaleBytes = 32
	maxNameBytes   = 32
	maxArgs        = 8
	maxTextBytes   = 4096
	maxResultBytes = 16384
)

type argKind uint8

const (
	textKind argKind = iota + 1
	intKind
)

// Arg contains only an immutable text or integer value, never a live object.
type Arg struct {
	name    string
	kind    argKind
	text    string
	integer int64
}

// Message owns its parameter snapshot. Rejected messages retain only bounded
// diagnostic metadata, rather than the rejected input or a partial sentence.
type Message struct {
	key     Key
	args    []Arg
	failure Issue
}

// Issue never contains raw parameter values or an unrecognized locale request.
// Locale identifies a canonical resource when applicable; Param is a validated
// parameter name. Structural and schema diagnostics have no resource locale.
type Issue struct {
	Code   IssueCode
	Locale Locale
	Key    Key
	Param  string
}

type Resolution struct {
	Text            string
	EffectiveLocale Locale
	Status          Status
	Issues          []Issue
}

func TextArg(name, value string) Arg { return Arg{name: name, kind: textKind, text: value} }
func IntArg(name string, value int64) Arg {
	return Arg{name: name, kind: intKind, integer: value}
}

func NewMessage(key Key, args ...Arg) Message {
	fail := func(code IssueCode, param string) Message {
		return Message{failure: Issue{Code: code, Key: key, Param: param}}
	}
	if !validKey(key) {
		return Message{failure: Issue{Code: InvalidKey}}
	}
	if len(args) > maxArgs {
		return fail(ArgCountLimit, "")
	}
	// Validate every category before moving to the next. Neither input order
	// nor map iteration determines the first diagnostic.
	for _, a := range args {
		if !validName(a.name) {
			return fail(InvalidArgName, "")
		}
	}
	checks := []struct {
		code IssueCode
		bad  func(int) bool
	}{
		{DuplicateArg, func(i int) bool {
			for j := range args {
				if i != j && args[i].name == args[j].name {
					return true
				}
			}
			return false
		}},
		{InvalidArg, func(i int) bool { return args[i].kind != textKind && args[i].kind != intKind }},
		{ArgTextLimit, func(i int) bool { return args[i].kind == textKind && len(args[i].text) > maxTextBytes }},
		{InvalidUTF8, func(i int) bool { return args[i].kind == textKind && !utf8.ValidString(args[i].text) }},
	}
	for _, check := range checks {
		first := ""
		for i, a := range args {
			if check.bad(i) && (first == "" || a.name < first) {
				first = a.name
			}
		}
		if first != "" {
			return fail(check.code, first)
		}
	}
	return Message{key: key, args: append([]Arg(nil), args...)}
}

func validName(s string) bool {
	if len(s) == 0 || len(s) > maxNameBytes || s[0] < 'a' || s[0] > 'z' {
		return false
	}
	for i := 1; i < len(s); i++ {
		c := s[i]
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_') {
			return false
		}
	}
	return true
}

func validKey(key Key) bool {
	if len(key) == 0 || len(key) > maxKeyBytes {
		return false
	}
	start := true
	for i := 0; i < len(key); i++ {
		c := key[i]
		if start {
			if c < 'a' || c > 'z' {
				return false
			}
			start = false
		} else if c == '.' {
			start = true
		} else if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_') {
			return false
		}
	}
	return !start
}
