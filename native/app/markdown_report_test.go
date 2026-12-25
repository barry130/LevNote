package app

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode"

	"github.com/egoist/mygo/ui"
)

const markdownReportSignature = "prcRpmtAllocation(LnMainAcct mainAcct, List<LnRpmtPaymentInfo> payments, BigDecimal actualPayoffAmt, String rpmtSysSeq)"

const markdownReportBody = "# 贷款还款接口说明\r\n\r\n" +
	"按规则 [1] 传入 List<T>，字段采用 snake_case 命名。费用配置见 klnb_fee_config，流水号取 `rpmt_sys_seq`。\r\n\r\n" +
	"| 序号 | 方法名 | 参数 | 说明 |\r\n" +
	"| :---: | --- | --- | --- |\r\n" +
	"| 1 | prcFullRpymtBalInfo | List<LnRpmtPaymentInfo> payments | **全额还款**<br>汇总本金、利息和费用 |\r\n" +
	"| 2 | `prcRpmtAllocation` | " + markdownReportSignature + " | 按还款顺序分配实收金额 |\r\n" +
	"| 3 | getFeeConfig | klnb_fee_config feeConfig | 读取 `fee_code` 对应的计费规则 |\r\n" +
	"| 4 | calActualPayoffAmt | BigDecimal balance, BigDecimal rebateAmt | 扣除减免金额，返回**实际结清金额** |\r\n\r\n" +
	"同一笔还款的分配明细共用一个流水号。\r\n"

func checkMarkdownReportSource(t *testing.T, tab *Tab, path, source string) {
	t.Helper()
	buffer := tab.Doc.Buffer
	if tab.Doc.Dirty() || buffer.String() != source {
		t.Errorf("preview changed Markdown source or dirty state: dirty=%v, source=%q", tab.Doc.Dirty(), buffer.String())
	}
	if history := buffer.History(); history.UndoDepth != 0 || history.RedoDepth != 0 {
		t.Errorf("preview added edit history: %+v", history)
	}
	if !bytes.Equal(mustReadFile(t, path), alignmentDisk(source)) {
		t.Error("preview changed the original UTF-8 BOM/CRLF bytes")
	}
}

func TestMarkdownReportPreview(t *testing.T) {
	out := os.Getenv("LEVNOTE_WORKBENCH_SCREENSHOT_DIR")
	if out != "" {
		if err := os.MkdirAll(out, 0755); err != nil {
			t.Fatal(err)
		}
	}
	for _, scene := range []struct {
		name          string
		dark          bool
		width, height int
	}{
		{"report-light", false, 1360, 900},
		{"report-dark", true, 1360, 900},
		{"report-narrow", false, 640, 840},
	} {
		t.Run(scene.name, func(t *testing.T) {
			_, tab, tester, path := openMarkdownAlignmentApp(t, markdownReportBody, scene.width, scene.height, false, scene.dark)
			if out != "" {
				captureAcceptanceTester(t, filepath.Join(out, scene.name+".png"), tester)
			}
			checkMarkdownReportSource(t, tab, path, markdownReportBody)
			if tab.Warning != "" || len(tab.ViewWarnings) != 0 || tester.HasText("查看详情") {
				t.Errorf("ordinary technical Markdown triggered a warning: %q %q", tab.Warning, tab.ViewWarnings)
			}
			for _, text := range []string{"[1]", "List<T>", "snake_case", "klnb_fee_config", "rpmt_sys_seq"} {
				if !tester.HasText(text) {
					t.Errorf("missing prose %q in Markdown preview", text)
				}
			}
			for index, header := range []string{"序号", "方法名", "参数", "说明"} {
				name := fmt.Sprintf("表头，第 1 行，第 %d 列：%s", index+1, header)
				requireMarkdownCellAccess(t, tester, ui.RoleColumnHeader, name)
			}
			requireMarkdownCellAccess(t, tester, ui.RoleCell, "数据，第 2 行，第 2 列：prcFullRpymtBalInfo")
			requireMarkdownCellAccess(t, tester, ui.RoleCell, "数据，第 2 行，第 3 列：List<LnRpmtPaymentInfo> payments")
			if scene.width >= 1000 {
				requireMarkdownCellAccess(t, tester, ui.RoleCell, "数据，第 3 行，第 3 列："+markdownReportSignature)
			}
		})
	}
}

func TestMarkdownReportRepeatedUnsupportedMath(t *testing.T) {
	const source = "# 还款试算\r\n\r\n本金为 $\\unknown{x}$。\r\n\r\n利息为 $\\unknown{x}$。\r\n\r\n费用为 $\\unknown{x}$。\r\n"
	application, tab, tester, path := openMarkdownAlignmentApp(t, source, 1180, 780, false, false)
	checkMarkdownReportSource(t, tab, path, source)
	for _, line := range []string{"本金为 $\\unknown{x}$。", "利息为 $\\unknown{x}$。", "费用为 $\\unknown{x}$。"} {
		if !tester.HasText(line) {
			t.Errorf("unsupported formula lost its literal text in %q", line)
		}
	}
	if len(tab.ViewWarnings) != 1 {
		t.Fatalf("expected one group for repeated formulas: %v", tab.ViewWarnings)
	}
	message := tab.ViewWarnings[0]
	if !strings.ContainsFunc(message, func(char rune) bool { return unicode.Is(unicode.Han, char) }) || !tester.HasText(message) {
		t.Errorf("expected a visible Chinese math warning, got %q in %q", message, tester.Texts())
	}
	for _, detail := range []string{"公式", "3 项", "第 3 行", "第 5 行", "第 7 行"} {
		if !strings.Contains(message, detail) {
			t.Errorf("missing %q in %s", detail, message)
		}
	}
	if err := tester.Click("查看详情"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if !application.ShowIssues || !tester.HasText(message) {
		t.Fatal("warning details missing from the issues panel")
	}
	checkMarkdownReportSource(t, tab, path, source)
}
