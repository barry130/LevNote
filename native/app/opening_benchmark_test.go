package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func BenchmarkOpenMarkdownFirstFrame(b *testing.B) {
	const section = "## 验证方法\r\n\r\n1. 读取账单计划和税率。\r\n2. 检查本期金额。\r\n\r\n" +
		"| 期次 | 本金 | 税额 |\r\n| --- | ---: | ---: |\r\n| 1 | 2800 | 21 |\r\n\r\n"
	for _, size := range []struct {
		name     string
		sections int
	}{{"note", 32}, {"report", 512}} {
		b.Run(size.name, func(b *testing.B) {
			content := "# 核对记录\r\n\r\n" + strings.Repeat(section, size.sections)
			path := filepath.Join(b.TempDir(), "核对记录.md")
			if err := os.WriteFile(path, []byte(content), 0600); err != nil {
				b.Fatal(err)
			}
			config := b.TempDir()
			b.SetBytes(int64(len(content)))
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				b.StopTimer()
				a := New(config)
				tester := ui.NewTester(a.View, 1180, 780)
				b.StartTimer()
				a.Open(path)
				tester.Frame()
				b.StopTimer()
				visible := tester.HasText("核对记录")
				a.Shutdown()
				if !visible {
					b.Fatal("the first frame did not show the Markdown heading")
				}
				b.StartTimer()
			}
		})
	}
}

func BenchmarkOpenUTF8Large(b *testing.B) {
	const targetBytes = 8 << 20
	const line = "Opening latency fixture — 甲🙂\r\n"
	content := strings.Repeat(line, targetBytes/len(line))
	path := filepath.Join(b.TempDir(), "opening.txt")
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		b.Fatal(err)
	}

	b.Run("load", func(b *testing.B) {
		b.SetBytes(int64(len(content)))
		b.ReportAllocs()
		for b.Loop() {
			doc, warning, issue, inspect, reinterpret, err := loadForOpen(path)
			if err != nil || doc == nil || warning != "" || issue != "" || inspect || reinterpret || doc.Buffer.LenBytes() != len(content) {
				b.Fatalf("load fixture: doc=%v warning=%q issue=%q inspect=%v reinterpret=%v err=%v", doc != nil, warning, issue, inspect, reinterpret, err)
			}
		}
	})

	b.Run("open-requests", func(b *testing.B) {
		b.SetBytes(int64(len(content)))
		b.ReportAllocs()
		configDir := b.TempDir()
		for i := 0; i < b.N; i++ {
			b.StopTimer()
			a := New(configDir)
			b.StartTimer()

			<-a.openRequests([]openRequest{{path: path}})

			b.StopTimer()
			a.Shutdown()
			b.StartTimer()
		}
		b.StopTimer()
	})

	b.Run("open-and-first-frame", func(b *testing.B) {
		b.SetBytes(int64(len(content)))
		b.ReportAllocs()
		configDir := b.TempDir()
		for i := 0; i < b.N; i++ {
			b.StopTimer()
			a := New(configDir)
			tester := ui.NewTester(a.View, 1180, 780)
			b.StartTimer()

			<-a.openRequests([]openRequest{{path: path}})
			tester.Frame()
			current := a.Current()
			if current == nil || current.Doc.Buffer.LenBytes() != len(content) {
				b.StopTimer()
				a.Shutdown()
				b.Fatal("first frame did not contain the opened fixture")
			}

			b.StopTimer()
			a.Shutdown()
			b.StartTimer()
		}
		b.StopTimer()
	})

	// A window dispatches file admission and publication on the UI thread,
	// and computes statistics off that thread for documents above 64 KiB.
	b.Run("dispatched-first-frame", func(b *testing.B) {
		b.SetBytes(int64(len(content)))
		b.ReportAllocs()
		configDir := b.TempDir()
		for i := 0; i < b.N; i++ {
			b.StopTimer()
			a := New(configDir)
			updates := make(chan func(), 16)
			a.uiDispatch = func(fn func()) { updates <- fn }
			tester := ui.NewTester(a.View, 1180, 780)
			b.StartTimer()
			done := a.openRequests([]openRequest{{path: path}})
			for done != nil {
				select {
				case update := <-updates:
					update()
				case <-done:
					done = nil
				}
			}
			tester.Frame()
			b.StopTimer()
			current := a.Current()
			a.Shutdown()
			if current == nil || current.Doc.Buffer.LenBytes() != len(content) || !tester.HasText("文档编辑区") {
				b.Fatal("dispatched open did not show the document")
			}
			b.StartTimer()
		}
	})

	b.Run("first-frame-after-open", func(b *testing.B) {
		b.ReportAllocs()
		configDir := b.TempDir()
		for i := 0; i < b.N; i++ {
			b.StopTimer()
			a := New(configDir)
			tester := ui.NewTester(a.View, 1180, 780)
			if done := a.openRequests([]openRequest{{path: path}}); done != nil {
				<-done
			}
			b.StartTimer()

			tester.Frame()
			current := a.Current()
			if current == nil || current.Doc.Buffer.LenBytes() != len(content) {
				b.StopTimer()
				a.Shutdown()
				b.Fatal("first frame did not contain the opened fixture")
			}

			b.StopTimer()
			a.Shutdown()
			b.StartTimer()
		}
		b.StopTimer()
	})
}
