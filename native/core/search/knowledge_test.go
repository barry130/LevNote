package search

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"levnote.local/native/core/text"
)

func noteFixture(t *testing.T, root, name, source string) string {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func noteSelection(t *testing.T, row Clue, source, expected string) {
	t.Helper()
	buffer := text.New(source)
	value, err := buffer.SliceUTF16(row.Start, row.End)
	if err != nil || value != expected || !row.MatchesBuffer(buffer) {
		t.Fatalf("selection %q, want %q (%v), row=%+v", value, expected, err, row)
	}
}

func TestKnowledgeLinksUseLiveSnapshotsAndFreshNames(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	focusPath := noteFixture(t, root, "计划/日程.md", "[[过时]] #过时")
	source := "# 今日\r\n\r\n🌤️ [[../出行/路线 图#公交 车|交通]] #旅行/春天\r\n[[攻略]]"
	target := "# 路线\n\n## 公交 车\n\n🧭 [返回](../计划/日程.md#今日)"
	targetPath := noteFixture(t, root, "出行/路线 图.markdown", "# 旧路线")
	reference := "🌏 推荐 [[日程|日历]]\n\n[查阅](计划/%E6%97%A5%E7%A8%8B.md#今日 \"日程\")\n\n[目录](<计划/日程.md>)"
	noteFixture(t, root, "指南.md", reference)
	noteFixture(t, root, "攻略.md", "# 攻略")
	s1, s2 := text.New(source).Snapshot(), text.New(target).Snapshot()
	live := []LiveFile{{Path: focusPath, TabID: 4, Snapshot: &s1}, {Path: targetPath, TabID: 8, Snapshot: &s2}}
	lib, err := BuildLibrary(ctx, root, live, nil)
	if err != nil {
		t.Fatal(err)
	}
	result := lib.FindRelations(ctx, 4, "", "", text.UTF16Len(source[:strings.Index(source, "交通")]))
	if result.Incoming != 4 || result.Outgoing != 2 || len(result.Rows) != 6 || result.More || result.AtCursor == nil {
		t.Fatalf("wrong neighborhood: %+v", result)
	}
	if result.AtCursor.TabID != 8 || result.AtCursor.Line != 3 || result.AtCursor.LinkIssue != "" {
		t.Fatalf("target of alias: %+v", result.AtCursor)
	}
	noteSelection(t, *result.AtCursor, target, "公交 车")
	back := lib.FindRelations(ctx, 4, "返回", Incoming, -1)
	if len(back.Rows) != 1 || back.Rows[0].TabID != 8 || back.Rows[0].Line != 5 {
		t.Fatalf("wrong backlink %+v", back)
	}
	noteSelection(t, back.Rows[0], target, "[返回](../计划/日程.md#今日)")
	for _, token := range []string{"[[日程|日历]]", "[查阅](计划/%E6%97%A5%E7%A8%8B.md#今日 \"日程\")", "[目录](<计划/日程.md>)"} {
		rows := lib.FindRelations(ctx, 4, token, Incoming, -1).Rows
		if len(rows) != 1 {
			t.Fatalf("%s: %+v", token, rows)
		}
		noteSelection(t, rows[0], reference, token)
	}
	if rows, _ := lib.Find(ctx, "#过时", Tag); len(rows) != 0 {
		t.Fatalf("shadowed disk marks visible: %+v", rows)
	}
	noteFixture(t, root, "同名/日程.md", "")
	noteFixture(t, root, "同名/攻略.md", "")
	fresh, err := BuildLibrary(ctx, root, live, lib.DiskCache())
	if err != nil || fresh.Reused != 2 {
		t.Fatalf("expected reuse, got %+v, %v", fresh, err)
	}
	if got := fresh.FindRelations(ctx, 4, "", Incoming, -1); got.Incoming != 3 || len(got.Rows) != 3 || got.Outgoing != 2 {
		t.Fatalf("ambiguous cached backlink: %+v", got)
	}
	got := fresh.FindRelations(ctx, 4, "攻略", Outgoing, -1)
	if len(got.Rows) != 1 || got.Rows[0].TabID != 4 || !strings.Contains(got.Rows[0].LinkIssue, "同名") {
		t.Fatalf("ambiguous target: %+v", got)
	}
	noteSelection(t, got.Rows[0], source, "[[攻略]]")
}

func TestKnowledgeTagsAndCodeExclusions(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	source := strings.Join([]string{
		"# 标题\r", "", "🦋 #出行/火车，#春天 #Go #go", "- [ ] [[地图]] #出行", "",
		"`[[地图]] #代码`  `` ` [[地图]] #代码 ` ``  C#词 foo#词 ##标题",
		`\[[地图]] \#转义 \[链接](地图.md) \` + "`普通 #春天",
		"![图片](地图.md) [网站](https://example.org/地图.md#远程) ![[地图]]",
		"    [[地图]] #代码", "\t[[地图]] #代码", "", "```go", "[[地图]] #代码", "```", "",
		"~~~markdown", "[[地图]] #代码", "~~~", "", "> ```", "> [[地图]] #代码", "> ```",
		"| `[[地图]] #代码` | #春天 |", "", "#最后一项", "```", "#忽略 [[地图]]",
	}, "\n")
	noteFixture(t, root, "地图.md", "#春天 #出行")
	noteFixture(t, root, "日志.txt", "#外部 [[地图]]")
	s := text.New(source).Snapshot()
	lib, err := BuildLibrary(ctx, root, []LiveFile{{Name: "临时.md", TabID: 12, Snapshot: &s}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	rows, more := lib.Find(ctx, "", Tag)
	if more || len(rows) != 5 || rows[0].Preview != "#春天" || rows[0].TagCount != 4 || rows[0].TagFiles != 2 {
		t.Fatalf("unexpected tag groups: %+v", rows)
	}
	rows, _ = lib.Find(ctx, "#GO", Tag)
	if len(rows) != 2 || rows[0].Line != 3 {
		t.Fatalf("case insensitive tag: %+v", rows)
	}
	noteSelection(t, rows[0], source, "#Go")
	noteSelection(t, rows[1], source, "#go")
	rows, _ = lib.Find(ctx, "出行", Tag)
	if len(rows) != 3 {
		t.Fatalf("hierarchy: %+v", rows)
	}
	noteSelection(t, rows[0], source, "#出行/火车")
	rows, _ = lib.Find(ctx, "#出行", Tag)
	if len(rows) != 2 {
		t.Fatalf("exact tag included child: %+v", rows)
	}
	links := lib.FindRelations(ctx, 12, "", "", -1)
	if len(links.Rows) != 1 || links.Rows[0].Relative != "地图.md" {
		t.Fatalf("escaped/code link leaked: %+v", links)
	}
}

func TestKnowledgeNestedListReferences(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	source := strings.Join([]string{
		"# 路线🌱", "", "- 准备",
		"    - [ ] 🚲 [[西湖|骑行]] #出行/早晨 `[[代码]] #隐藏`",
		"\t1. [x] 🚌 **[[西湖#乘车|公交]] #出行/晚上** $x+[[公式]]$",
		"\t    续行 [[续行]] #隐藏", "",
		"- 下一站", "  未支持的延续 [[续行]] #隐藏", "  - [[伪子项]] #隐藏", "",
		"    - [[代码]] #隐藏", "\t- [[代码]] #隐藏", "",
		"~~~md", "- 示例", "    - [[围栏]] #隐藏", "~~~", "",
		"```md", "- 示例", "\t- [[围栏]] #隐藏", "```", "",
		"- 返程", "    - [车票](西湖.md) #返程",
	}, "\r\n")
	origin := text.New(source).Snapshot()
	destination := text.New("# 西湖\r\n\r\n## 乘车").Snapshot()
	lib, err := BuildLibrary(ctx, root, []LiveFile{
		{TabID: 1, Path: filepath.Join(root, "计划.md"), Snapshot: &origin},
		{TabID: 2, Path: filepath.Join(root, "西湖.md"), Snapshot: &destination},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	back := lib.FindRelations(ctx, 2, "", Incoming, -1)
	if len(back.Rows) != 3 || back.More {
		t.Fatalf("nested backlinks: %+v", back)
	}
	for i, want := range []struct {
		line int
		link string
		tag  string
	}{
		{4, "[[西湖|骑行]]", "#出行/早晨"},
		{5, "[[西湖#乘车|公交]]", "#出行/晚上"},
		{26, "[车票](西湖.md)", "#返程"},
	} {
		noteSelection(t, back.Rows[i], source, want.link)
		hits, more := lib.Find(ctx, want.tag, Tag)
		if more || len(hits) != 1 || hits[0].Line != want.line || back.Rows[i].Line != want.line {
			t.Fatalf("line %d: tags=%+v backlink=%+v", want.line, hits, back.Rows[i])
		}
		noteSelection(t, hits[0], source, want.tag)
	}
	offset := text.UTF16Len(source[:strings.Index(source, "公交")])
	links := lib.FindRelations(ctx, 1, "", Outgoing, offset)
	if links.Outgoing != 3 || links.AtCursor == nil || links.AtCursor.TabID != 2 || links.AtCursor.Line != 3 {
		t.Fatalf("nested destination or leaked code link: %+v", links)
	}
	if hits, _ := lib.Find(ctx, "#隐藏", Tag); len(hits) != 0 {
		t.Fatalf("code or unsupported continuation indexed: %+v", hits)
	}
}

func TestKnowledgeRelativeBoundaryAndMissingAnchors(t *testing.T) {
	ctx := context.Background()
	parent := t.TempDir()
	root := filepath.Join(parent, "库")
	outside := noteFixture(t, parent, "外部.md", "[[本地]]")
	noteFixture(t, root, "本地.md", "# 重复\n\n## 重复")
	noteFixture(t, root, "别处/本地.md", "# 另一份")
	source := strings.Join([]string{
		"[[./本地#重复-2|指定]]", "[参阅](本地.md)", "[[本地]]", "[[./本地#没有]]", "[[../外部]]", "[跳出](%2e%2e/外部.md)", "[[找不到]]",
		"[[https://example.org/本地.md]]", "[远程](//example.org/本地.md)", `[[\\server\share\本地.md]]`,
		"[[%2f%2fexample.org/本地.md]]", "[盘符](C%3a/本地.md)", "[[file:///本地.md]]", "[附件](图片.png)", "[站内](#标题)",
	}, "\n")
	s1, s2 := text.New(source).Snapshot(), text.New("[[本地]]").Snapshot()
	lib, err := BuildLibrary(ctx, root, []LiveFile{{Path: filepath.Join(root, "起点.md"), TabID: 5, Snapshot: &s1}, {Path: outside, TabID: 7, Snapshot: &s2}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := lib.FindRelations(ctx, 5, "", "", -1)
	if len(got.Rows) != 7 || got.Incoming != 0 || got.Rows[0].Line != 3 || got.Rows[0].Relative != "本地.md" || got.Rows[1].Relative != "本地.md" {
		t.Fatalf("wrong links: %+v", got)
	}
	for i, want := range []string{"同名", "未找到目标标题", "超出工作区", "超出工作区", "未找到目标"} {
		if row := got.Rows[i+2]; !strings.Contains(row.LinkIssue, want) || row.TabID != 5 || !row.MatchesBuffer(text.New(source)) {
			t.Fatalf("unsafe or stale result: %+v", row)
		}
	}
	if _, err := BuildLibrary(ctx, `\\server\share`, nil, nil); err == nil {
		t.Fatal("network root accepted")
	}
}

func TestKnowledgeBudgetAndCancellation(t *testing.T) {
	source := strings.Repeat("#词 ", resultLimit+10) + strings.Repeat("[[目标]] ", resultLimit+1)
	s := text.New(source).Snapshot()
	ctx := context.Background()
	lib, err := BuildLibrary(ctx, "", []LiveFile{{Name: "草稿.md", TabID: 1, Snapshot: &s}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if rows, more := lib.Find(ctx, "#词", Tag); !more || len(rows) != resultLimit {
		t.Fatalf("tag cap: %d %v", len(rows), more)
	}
	if got := lib.FindRelations(ctx, 1, "", "", text.UTF16Len(source)-2); !got.More || len(got.Rows) != resultLimit || got.AtCursor == nil {
		t.Fatalf("link cap: %d %v %v", len(got.Rows), got.More, got.AtCursor)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if rows, more := lib.Find(cancelled, "", Tag); len(rows) > 0 || more {
		t.Fatal("cancelled tags published")
	}
	if got := lib.FindRelations(cancelled, 1, "", "", -1); len(got.Rows) > 0 || got.More {
		t.Fatal("cancelled links published")
	}
	limited := &Library{rows: indexRows - 2}
	file := newIndexedFile("", "草稿.md")
	limited.extract(ctx, file, "#甲 #乙 #丙")
	limited.appendFile(file)
	if !file.partial || limited.rows != indexRows || len(file.marks) != 1 {
		t.Fatalf("knowledge exceeded shared row budget: %+v", limited)
	}
}
