package markdown

import "strings"

// Preflight only documents containing a possible marker. The native block
// parser consumes backtick fences and display math itself, but indented and
// tilde fences may survive as multiple paragraphs. Never split those at a TOC.
func tocMarkers(source string, lines []line) map[int]bool {
	if !strings.Contains(source, "[TOC]") && !strings.Contains(source, "[toc]") {
		return nil
	}
	var markers map[int]bool
	var fence string
	for i, line := range lines {
		if strings.HasPrefix(strings.TrimLeft(line.content, " "), ">") || skipNoteLine(line.content, &fence) {
			continue
		}
		if line.content == "[TOC]" || line.content == "[toc]" {
			if markers == nil {
				markers = make(map[int]bool)
			}
			markers[i] = true
		}
	}
	return markers
}
