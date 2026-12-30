// Package search supplies format-independent matching and transactional edits.
// Match offsets are UTF-16, exactly like the native text input boundary.
package search

import (
	"crypto/sha256"
	"errors"
	"regexp"
	"unicode"
	"unicode/utf8"

	"levnote.local/native/core/text"
)

var ErrStale = errors.New("document changed after the search; search again")
var ErrTooManyMatches = errors.New("search result limit reached; narrow the query")

const MaxMatches = 200000

type Options struct {
	Query                           string
	Regex, CaseSensitive, WholeWord bool
}
type Match struct {
	Start, End int
	Value      string
	// Match identity is tied to the exact snapshot, not a stale document offset.
	hash    [32]byte
	indices []int
	options Options
}

func compile(opts Options) (*regexp.Regexp, error) {
	query := opts.Query
	if !opts.Regex {
		query = regexp.QuoteMeta(query)
	}
	if !opts.CaseSensitive {
		query = "(?i)" + query
	}
	return regexp.Compile(query)
}

func Find(snapshot text.Snapshot, opts Options) ([]Match, error) {
	return FindString(snapshot.String(), opts)
}
func FindString(source string, opts Options) ([]Match, error) {
	if opts.Query == "" {
		return nil, nil
	}
	re, err := compile(opts)
	if err != nil {
		return nil, err
	}
	return findCompiled(source, opts, re, MaxMatches)
}
func findCompiled(source string, opts Options, re *regexp.Regexp, limit int) ([]Match, error) {
	return findWindow(source, opts, re, limit, 0, len(source), 0)
}

// FindInRange treats the selected text as the regex input. Match and capture
// coordinates still refer to the full document, as does the stale edit check.
func FindInRange(buffer *text.Buffer, span text.Range, opts Options) ([]Match, error) {
	_, matches, err := searchRange(buffer, span, opts)
	return matches, err
}

// FindPositions is the live preview path. It needs neither replaceable
// matches nor capture data (which can dwarf the document for a dense regex).
func FindPositions(buffer *text.Buffer, span text.Range, opts Options) ([]text.Range, error) {
	left, right, err := buffer.ByteRange(span.Start(), span.End())
	if err != nil || opts.Query == "" {
		return nil, err
	}
	re, err := compile(opts)
	if err != nil {
		return nil, err
	}
	source := buffer.String()
	indices := re.FindAllStringIndex(source[left:right], MaxMatches+1)
	if len(indices) > MaxMatches {
		return nil, ErrTooManyMatches
	}
	ranges := make([]text.Range, 0, len(indices))
	visitMatches(source, opts, indices, left, span.Start(), func(start, end int, _ []int) {
		ranges = append(ranges, text.Range{Anchor: start, Head: end})
	})
	return ranges, nil
}

func searchRange(buffer *text.Buffer, span text.Range, opts Options) (string, []Match, error) {
	left, right, err := buffer.ByteRange(span.Start(), span.End())
	if err != nil || left == right || opts.Query == "" {
		return "", nil, err
	}
	re, err := compile(opts)
	if err != nil {
		return "", nil, err
	}
	source := buffer.String()
	matches, err := findWindow(source, opts, re, MaxMatches, left, right, span.Start())
	return source, matches, err
}

func findWindow(source string, opts Options, re *regexp.Regexp, limit, left, right, startUnits int) ([]Match, error) {
	indices := re.FindAllStringSubmatchIndex(source[left:right], limit+1)
	// Regex scanning is bounded before filtering. Disclose unvisited candidates
	// even when whole-word filtering discarded some of the initial matches.
	var err error
	if len(indices) > limit {
		err = ErrTooManyMatches
	}
	hash := sha256.Sum256([]byte(source))
	matches := make([]Match, 0, len(indices))
	visitMatches(source, opts, indices, left, startUnits, func(start, end int, pair []int) {
		if len(matches) < limit {
			matches = append(matches, Match{start, end, source[pair[0]:pair[1]], hash, pair, opts})
		}
	})
	return matches, err
}

func visitMatches(source string, opts Options, indices [][]int, left, startUnits int, visit func(int, int, []int)) {
	lastByte, lastUnits := left, startUnits
	for _, pair := range indices {
		if left != 0 {
			for i, pos := range pair {
				if pos >= 0 { // Unmatched optional captures use -1.
					pair[i] += left
				}
			}
		}
		if opts.WholeWord && !whole(source, pair[0], pair[1]) {
			continue
		}
		lastUnits += text.UTF16Len(source[lastByte:pair[0]])
		start := lastUnits
		lastUnits += text.UTF16Len(source[pair[0]:pair[1]])
		lastByte = pair[1]
		visit(start, lastUnits, pair)
	}
}
func word(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsMark(r) || r == '_'
}
func whole(source string, start, end int) bool {
	if start > 0 {
		r, _ := utf8.DecodeLastRuneInString(source[:start])
		if word(r) {
			return false
		}
	}
	if end < len(source) {
		r, _ := utf8.DecodeRuneInString(source[end:])
		if word(r) {
			return false
		}
	}
	return true
}

func Replace(buffer *text.Buffer, match Match, opts Options, replacement string) error {
	source := buffer.String()
	if sha256.Sum256([]byte(source)) != match.hash || opts != match.options {
		return ErrStale
	}
	re, err := compile(opts)
	if err != nil {
		return err
	}
	next := replacement
	if opts.Regex {
		next = string(re.ExpandString(nil, replacement, source, match.indices))
	}
	return buffer.ReplaceUTF16(match.Start, match.End, next)
}
func ReplaceAll(buffer *text.Buffer, opts Options, replacement string) (int, error) {
	source := buffer.String()
	matches, err := FindString(source, opts)
	if err != nil {
		return 0, err
	}
	return replaceMatches(buffer, source, matches, opts, replacement)
}

func ReplaceAllInRange(buffer *text.Buffer, span text.Range, opts Options, replacement string) (int, error) {
	source, matches, err := searchRange(buffer, span, opts)
	if err != nil {
		return 0, err
	}
	return replaceMatches(buffer, source, matches, opts, replacement)
}

// PreviewReplacements prepares a complete, bounded patch for interactive
// review. The caller may omit edits, but must still check the buffer version
// when applying the patch. No partial list is returned on a budget failure.
func PreviewReplacements(buffer *text.Buffer, span text.Range, opts Options, replacement string) ([]text.PatchEdit, error) {
	left, right, err := buffer.ByteRange(span.Start(), span.End())
	if err != nil || opts.Query == "" {
		return nil, err
	}
	if buffer.LenBytes() > LibraryFileLimit || len(opts.Query) > 4096 || len(replacement) > LibraryFileLimit {
		return nil, ErrReplacementLimit
	}
	re, err := compile(opts)
	if err != nil {
		return nil, err
	}
	return previewReplacements(buffer, left, right, span.Start(), opts, re, replacement)
}

func previewReplacements(buffer *text.Buffer, left, right, startUnits int, opts Options, re *regexp.Regexp, replacement string) ([]text.PatchEdit, error) {
	source := buffer.String()
	hits, err := findWindow(source, opts, re, text.MaxPatchEdits, left, right, startUnits)
	if err != nil || len(hits) == 0 {
		return nil, err
	}
	work := DefaultReplacementWork
	template, err := CompileReplacementTemplate(opts, replacement, &work)
	if err != nil {
		return nil, err
	}
	bound, err := template.Bind(source, &work)
	if err != nil {
		return nil, err
	}
	remaining := LibraryFileLimit
	edits := make([]text.PatchEdit, 0, len(hits))
	for _, hit := range hits {
		expanded, err := bound.Expand(hit, remaining, &work)
		if err != nil {
			return nil, err
		}
		remaining -= len(expanded.Text)
		if hit.Value != expanded.Text {
			edits = append(edits, text.PatchEdit{Start: hit.Start, End: hit.End, OldText: hit.Value, NewText: expanded.Text})
		}
	}
	return edits, nil
}

func replaceMatches(buffer *text.Buffer, source string, matches []Match, opts Options, replacement string) (int, error) {
	if len(matches) == 0 {
		return 0, nil
	}
	re, err := compile(opts)
	if err != nil {
		return 0, err
	}
	if buffer.InGroup() {
		return 0, text.ErrGroup
	}
	// Preflight the actual reverse application order, including intermediate
	// sizes. A later shrink does not license an earlier over-limit expansion.
	// Literal replacements share one string. Regex plans retain at most
	// MaxMatches strings whose accepted total bytes cannot exceed the ceiling;
	// the current ExpandString candidate may already allocate before admission.
	var expanded []string
	if opts.Regex {
		expanded = make([]string, len(matches))
	}
	size := buffer.LenBytes()
	for i := len(matches) - 1; i >= 0; i-- {
		m := matches[i]
		next := replacement
		if opts.Regex {
			next = string(re.ExpandString(nil, replacement, source, m.indices))
		}
		if !utf8.ValidString(next) {
			return 0, text.ErrUTF8
		}
		size, err = buffer.CheckReplaceSize(size, m.indices[1]-m.indices[0], len(next))
		if err != nil {
			return 0, err
		}
		if opts.Regex {
			expanded[i] = next
		}
	}
	if err = buffer.BeginGroup(); err != nil {
		return 0, err
	}
	for i := len(matches) - 1; i >= 0; i-- {
		m := matches[i]
		next := replacement
		if opts.Regex {
			next = expanded[i]
		}
		if err = buffer.ReplaceUTF16(m.Start, m.End, next); err != nil {
			buffer.CancelGroup()
			return 0, err
		}
	}
	buffer.EndGroup()
	return len(matches), nil
}
