package markdown

import (
	"strings"
	"testing"
)

func TestSetextHeadingsAndTildeFences(t *testing.T) {
	const raw = "[TOC]\r\n\r\n简介🙂\r\n====\r\n\r\n  明细  \n---\n\n" +
		"~~~~go\r\n# 代码\r\n~~~\r\n[冒充]: 错误.md\r\n```\r\n~~~~\r\n\r\n[链接][冒充]"
	doc := Parse(raw)
	headings, _ := Headings(doc, 10)
	if len(headings) != 2 || len(doc.Blocks) != 5 || doc.Blocks[1].Text != "简介🙂" || doc.Blocks[2].Text != "明细" ||
		headings[0].Level != 1 || headings[1].Level != 2 || doc.Blocks[3].Kind != BlockCode || doc.Blocks[3].Language != "go" ||
		doc.Blocks[3].Text != "# 代码\r\n~~~\r\n[冒充]: 错误.md\r\n```\r\n" {
		t.Fatalf("%+v %+v", headings, doc.Blocks)
	}
	html, _ := ExportHTML(doc)
	if strings.Contains(html, `href="错误.md"`) || !strings.Contains(html, "<h2 ") || !strings.Contains(html, "<pre><code># 代码") {
		t.Fatal(html)
	}
	for _, raw := range []string{"    缩进\n---", "- 清单\n---", "> 引用\n====", "引言\n--- 备注", "~~~md\n标题\n---\n~~~", "a | b\n---|---"} {
		doc := Parse(raw)
		if h, _ := Headings(doc, 2); len(h) > 0 {
			t.Fatal("spurious heading", raw, h)
		}
	}
}
