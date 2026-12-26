package markdown

// Only inspect lines reached by the block parser. Fences, quotes, front matter
// and display formulas consume their own bodies before another marker can start.
func isTOCMarker(content string) bool {
	return content == "[TOC]" || content == "[toc]"
}
