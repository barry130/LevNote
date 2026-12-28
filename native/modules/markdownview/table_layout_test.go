package markdownview

import (
	"math"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/editor"
)

func TestTableColumnWidthsKeepTechnicalSequenceNarrow(t *testing.T) {
	metrics := []tableColumnMetric{
		{header: "序号", contentWidth: 28, valueCount: 12, numeric: true},
		{header: "接口 / 字段", contentWidth: 105, valueCount: 12},
		{header: "类型", contentWidth: 42, valueCount: 12},
		{header: "说明", contentWidth: 245, valueCount: 12},
	}
	widths := tableColumnWidths(metrics, 680)
	if len(widths) != 4 {
		t.Fatalf("width count = %d", len(widths))
	}
	if widths[0] >= widths[1] || widths[0] > tableSequenceMaxWidth {
		t.Fatalf("sequence column was not kept narrow: %#v", widths)
	}
	if widths[3] <= widths[2] {
		t.Fatalf("description column did not receive content-driven space: %#v", widths)
	}
	if got := sumTableWidths(widths); math.Abs(float64(got-680)) > 0.1 {
		t.Fatalf("widths = %#v, sum=%v", widths, got)
	}
}

func TestTableColumnWidthsShrinkToReachableMinimums(t *testing.T) {
	metrics := []tableColumnMetric{
		{header: "序号", contentWidth: 28, valueCount: 4, numeric: true},
		{header: "接口", contentWidth: 420, valueCount: 4},
		{header: "类型", contentWidth: 280, valueCount: 4},
		{header: "说明", contentWidth: 560, valueCount: 4},
	}
	widths := tableColumnWidths(metrics, 360)
	if got := sumTableWidths(widths); math.Abs(float64(got-360)) > 0.1 {
		t.Fatalf("widths = %#v, sum=%v", widths, got)
	}
	if widths[0] < tableSequenceMinWidth || widths[1] < tableColumnMinWidth ||
		widths[2] < tableColumnMinWidth || widths[3] < tableColumnMinWidth {
		t.Fatalf("widths fell below reachable minimums: %#v", widths)
	}
}

func TestTableColumnMetricsUseHeaderAndAllRows(t *testing.T) {
	source := "| 序号 | 字段 | 类型 | 说明 |\n| --- | --- | --- | --- |\n| 1 | user_id | string | 用户唯一标识 |\n"
	buffer := text.New(source)
	doc := markdown.Parse(source)
	if len(doc.Blocks) != 1 || doc.Blocks[0].Table.Problem != "" {
		t.Fatalf("table fixture did not parse: %#v", doc)
	}
	metrics := tableColumnMetrics(
		previewSnapshot{doc: doc, buffer: buffer, version: buffer.Version()},
		doc.Blocks[0],
		4,
	)
	if metrics[0].header != "序号" ||
		metrics[1].contentWidth <= tableDisplayWidth("字段") ||
		metrics[3].contentWidth <= tableDisplayWidth("说明") {
		t.Fatalf("metrics did not include header and rows: %#v", metrics)
	}
}

func TestTableKeepsShortStatusesNarrowWithOneLongException(t *testing.T) {
	source := "| 车次 | 路线说明 | 状态 |\n| --- | --- | --- |\n" +
		strings.Repeat("| #001 | 到站后由工作人员引导换乘，沿站台标识前往下一班车的候车区 | ✅ |\n", 9) +
		"| #010 | 临时停靠 | 线路检修，换乘接驳车后从北门重新进站，请保留原车票 |\n"
	doc := markdown.Parse(source)
	metrics := tableColumnMetrics(previewSnapshot{doc: doc}, doc.Blocks[0], 3)
	widths := tableColumnWidths(metrics, 480)
	if widths[1] < 2*widths[2] || widths[2] < tableColumnMinWidth || math.Abs(float64(sumTableWidths(widths)-480)) > .1 {
		t.Fatalf("long status displaced the main text column: %v", widths)
	}
}

func TestTableCellMaxLinesLeavesNormalTextUncapped(t *testing.T) {
	if got := tableCellMaxLines("常规内容", true); got != 0 {
		t.Fatalf("normal cell max lines = %d, want uncapped", got)
	}
	if got := tableCellMaxLines(string(make([]byte, tableCellLargeBytes+1)), true); got != tableCellLines {
		t.Fatalf("large cell max lines = %d, want %d", got, tableCellLines)
	}
}

func TestTableGridRowsShareOneRule(t *testing.T) {
	source := "| 序号 | 字段 | 类型 | 说明 |\n| --- | --- | --- | --- |\n| 1 | alpha | string | first |\n| 2 | beta | string | second |\n"
	buffer := text.New(source)
	v := Adapter().Create(editor.Host{Buffer: buffer}).(*View)
	tester := ui.NewTester(v.Draw, 760, 480)
	tester.Frame()
	tester.Frame()
	if !tableRowUsableForGrid(v, 4) {
		t.Fatalf("four-column table did not settle to grid: known=%v viewport=%v", v.tableViewportKnown, v.tableViewport)
	}
	button := tableAccess(t, tester)
	if !tester.HasText("表格：2 行数据 · 4 列") || button.Bounds.W < 24 || button.Bounds.H < 24 || button.Description == "" {
		t.Fatalf("missing grid size or unobtrusive source control: %+v, %q", button, tester.Texts())
	}
	first, ok := tester.AccessByRole(ui.RoleCell, "数据，第 2 行，第 1 列：1")
	if !ok {
		t.Fatal("first grid data row is missing")
	}
	second, ok := tester.AccessByRole(ui.RoleCell, "数据，第 3 行，第 1 列：2")
	if !ok {
		t.Fatal("second grid data row is missing")
	}
	gap := second.Bounds.Y - (first.Bounds.Y + first.Bounds.H)
	if math.Abs(float64(gap-1)) > 0.1 {
		t.Fatalf("grid rows have unexpected outer gap: first=%+v second=%+v gap=%v", first.Bounds, second.Bounds, gap)
	}
}
