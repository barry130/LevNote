package search

import (
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"levnote.local/native/core/text"
)

// LibraryFilter is shared by the live search and saved workspace searches.
// Paths are relative to the workspace. Unnamed tabs use their displayed name.
type LibraryFilter struct {
	CaseSensitive bool   `json:"caseSensitive,omitempty"`
	WholeWord     bool   `json:"wholeWord,omitempty"`
	Regex         bool   `json:"regex,omitempty"`
	Paths         string `json:"paths,omitempty"`
}

type libraryMatcher struct {
	terms            []string
	expressions      []*regexp.Regexp
	include, exclude []*regexp.Regexp
	wholeWord        bool
}

// Keep the existing * wildcard across directories. A **/ prefix also
// includes the current directory, e.g. !**/归档/ excludes a root archive.
var libraryGlob = strings.NewReplacer("\\*\\*/", "(.*/)?", "\\*", ".*", "\\?", "[^/]")

func (f LibraryFilter) matcher(query string) (libraryMatcher, error) {
	m := libraryMatcher{wholeWord: f.WholeWord}
	if text.UTF16Len(f.Paths) > LibraryQueryLimit {
		return m, errors.New("路径筛选过长")
	}
	for part := range strings.SplitSeq(f.Paths, ",") {
		pattern := strings.TrimSpace(part)
		if pattern == "" {
			continue
		}
		pattern, exclude := strings.CutPrefix(pattern, "!")
		pattern = strings.TrimSpace(pattern)
		if pattern == "" {
			return m, errors.New("请在 ! 后填写排除路径")
		}
		pattern = strings.ReplaceAll(pattern, "\\", "/")
		pattern, rooted := strings.CutPrefix(pattern, "./")
		// A plain filename pattern applies at any depth. A directory prefix
		// anchors it to the workspace root. Wildcards span subdirectories.
		prefix := "(?i)^"
		if !rooted && !strings.Contains(pattern, "/") {
			prefix += "(.*/)?"
		}
		if pattern == "" || strings.HasSuffix(pattern, "/") {
			pattern += "*"
		}
		glob := libraryGlob.Replace(regexp.QuoteMeta(pattern))
		re, err := regexp.Compile(prefix + glob + "$")
		if err != nil {
			return m, fmt.Errorf("路径筛选无效：%w", err)
		}
		if exclude {
			m.exclude = append(m.exclude, re)
		} else {
			m.include = append(m.include, re)
		}
	}
	m.terms = strings.Fields(query)
	if f.Regex && query != "" {
		m.terms = []string{query}
	}
	if !f.CaseSensitive && !f.Regex && !f.WholeWord {
		for i, term := range m.terms {
			m.terms[i] = strings.ToLower(term)
		}
		return m, nil
	}
	for _, term := range m.terms {
		re, err := compile(Options{Query: term, Regex: f.Regex, CaseSensitive: f.CaseSensitive})
		if err != nil {
			return m, fmt.Errorf("正则表达式无效：%w", err)
		}
		m.expressions = append(m.expressions, re)
	}
	return m, nil
}

func (m libraryMatcher) accepts(relative string) bool {
	path := filepath.ToSlash(relative)
	for _, re := range m.exclude {
		if re.MatchString(path) {
			return false
		}
	}
	for _, re := range m.include {
		if re.MatchString(path) {
			return true
		}
	}
	return len(m.include) == 0
}

// Return byte offsets in the original text, even when case folding changes
// byte length. The caller converts to UTF-16 only for navigable text rows.
func (m libraryMatcher) locate(value, folded string) (int, int, bool, error) {
	start, end := 0, 0
	if len(m.expressions) == 0 {
		for i, term := range m.terms {
			offset := strings.Index(folded, term)
			if offset < 0 {
				return 0, 0, false, nil
			}
			if i == 0 {
				start = originalByteOffset(value, folded, offset)
				end = originalByteOffset(value, folded, offset+len(term))
			}
		}
		return start, end, true, nil
	}
	for i, re := range m.expressions {
		match := re.FindStringIndex(value)
		if match != nil && m.wholeWord && !whole(value, match[0], match[1]) {
			// Keep regexp anchors in the context of the complete row.
			const limit = 8192
			match = nil
			for j, span := range re.FindAllStringIndex(value, limit+1) {
				if j == limit {
					return 0, 0, false, errors.New("单行候选超过 8192 个，请缩小全词匹配范围")
				}
				if whole(value, span[0], span[1]) {
					match = span
					break
				}
			}
		}
		if match == nil {
			return 0, 0, false, nil
		}
		if i == 0 {
			start, end = match[0], match[1]
		}
	}
	return start, end, true, nil
}
