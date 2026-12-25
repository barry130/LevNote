package app

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/enginecatalog"
	"levnote.local/native/core/engineruntime"
)

func (a *App) enginePackagePanel(c *ui.Context) {
	s := a.appearance()
	_, height := c.Size()
	margin, gap, inset, rowGap := float32(20), float32(14), float32(16), float32(10)
	if height < 600 {
		// Keep the installed version and its action together on the first screen.
		margin, gap, inset, rowGap = 12, 9, 10, 6
	}
	ui.Scroll(c.Key("package-scroll")).Grow(1).MinHeight(0).FillWidth().Children(func() {
		ui.Row(c).FillWidth().Justify(ui.Center).Children(func() {
			ui.Column(c).FillWidth().MaxWidth(820).Padding(margin, 20).Gap(gap).Children(func() {
				ui.Text(c, "只导入可信的本地发布文件夹。导入会复制可执行程序，手动启用后才会用于预览或导出。格式配置仅含 JSON，不执行代码。").
					FillWidth().FontSize(12).LineHeight(1.5).TextColor(s.Subtle)
				ui.Row(c).Wrap().Padding(3).Gap(3).Radius(9).Background(s.Track).Border(1, s.Theme.Border).Children(func() {
					for _, item := range []struct {
						engine enginecatalog.EngineID
						face   string
					}{
						{enginecatalog.MarkdownHTML, "Markdown"}, {enginecatalog.MindmapSVG, "导图 SVG"},
						{enginecatalog.MindmapPreview, "只读预览"}, {enginecatalog.DrawioSVG, "图纸 SVG"},
					} {
						if workbenchSegmentButton(c, string(item.engine), item.face, "选择"+packageEngineLabel(item.engine), a.packageEngine == item.engine, false, s).Clicked() {
							a.packageEngine = item.engine
						}
					}
				})
				ui.Column(c).FillWidth().Padding(inset, 14).Gap(rowGap).Radius(10).Background(s.Card).Border(1, s.Theme.Border).Children(func() {
					ui.Text(c, packageEngineLabel(a.packageEngine)).Bold().FontSize(14).TextColor(s.Theme.Text).FillWidth()
					if a.packageInitErr != nil || a.packageManager == nil {
						message := "引擎包仓库不可用"
						if a.packageInitErr != nil {
							message += "：" + a.packageInitErr.Error()
						}
						ui.Text(c, message).FillWidth().FontSize(12).TextColor(s.Theme.Warning)
						return
					}
					blocked := a.packageManager.LoadError()
					for _, status := range a.packageStatuses {
						if status.Engine != a.packageEngine {
							continue
						}
						message := "当前选择：随包版本（运行时验证）"
						if blocked != nil {
							message = "当前选择无法读取；引擎请求已阻断"
						} else if status.Source == engineruntime.PackageInstalled {
							message = "当前选择：已安装 " + status.Version + " · " + shortPackageDigest(status.Digest) + "（运行时验证）"
						}
						ui.Text(c, message).FillWidth().FontSize(12.5).TextColor(s.Theme.Text).Tooltip(string(status.Engine) + "\n" + status.Digest)
					}
					busy := a.packageJob != nil
					if blocked != nil {
						ui.Text(c, "选择状态损坏，所有引擎请求已阻断："+blocked.Error()).FillWidth().FontSize(11.5).TextColor(s.Theme.Warning)
						if workbenchButton(c, "重置全部引擎").Label("将所有引擎恢复为随包选择并保留安装包").Height(30).Padding(0, 12).Radius(7).FontSize(12).Border(1, s.Theme.Border).Disabled(busy || a.enginePoison != nil).Clicked() {
							a.startPackageWork(packageRepairAction, a.packageEngine, "")
						}
					}
					if a.enginePoison != nil {
						ui.Text(c, "引擎清理失败，新任务已停止："+a.enginePoison.Error()).FillWidth().FontSize(11.5).TextColor(s.Theme.Warning)
					}
					ui.Row(c).Wrap().Gap(8).Children(func() {
						if ui.PrimaryButton(c, "导入文件夹").Label("从可信本地发布文件夹导入"+packageEngineLabel(a.packageEngine)).Height(30).Padding(0, 12).Radius(7).FontSize(12.5).Disabled(busy).Clicked() {
							a.chooseEngineImport()
						}
						checkBtn := workbenchButton(c, "检查列表").Label("检查已安装的"+packageEngineLabel(a.packageEngine)).Height(30).Padding(0, 12).Radius(7).FontSize(12.5).Border(1, s.Theme.Border).Disabled(busy)
						if !checkBtn.Hovered() && !checkBtn.Pressed() {
							checkBtn.Background(s.Theme.Surface)
						}
						if checkBtn.Clicked() {
							a.startPackageWork(packageListAction, a.packageEngine, "")
						}
						resetBtn := workbenchButton(c, "恢复随包").Label("恢复"+packageEngineLabel(a.packageEngine)+"的随包版本").Height(30).Padding(0, 12).Radius(7).FontSize(12.5).Border(1, s.Theme.Border).Disabled(busy || blocked != nil || a.enginePoison != nil)
						if !resetBtn.Hovered() && !resetBtn.Pressed() {
							resetBtn.Background(s.Theme.Surface)
						}
						if resetBtn.Clicked() {
							a.startPackageWork(packageResetAction, a.packageEngine, "")
						}
					})
					if a.packageOutcome != "" {
						ui.Text(c, a.packageOutcome).FillWidth().FontSize(11.5).TextColor(s.Subtle)
					}
					if busy {
						ui.Column(c).FillWidth().Padding(10, 12).Gap(6).Radius(8).Background(s.Theme.Surface).Border(1, s.Theme.Border).Children(func() {
							ui.Text(c, packageEngineLabel(a.packageJob.engine)+" · "+packageActionLabel(a.packageJob.action)).FillWidth().FontSize(12).Bold()
							ui.Text(c, "操作正在后台完成；关闭面板不会停止它。").FillWidth().FontSize(11.5).TextColor(s.Subtle)
							if workbenchButton(c, "取消操作").Label("取消当前引擎包操作并等待清理").Height(28).Padding(0, 10).Radius(6).FontSize(12).Border(1, s.Theme.Border).Clicked() {
								a.packageJob.cancel()
								a.packageOutcome = "正在取消；等待文件与进程清理"
							}
						})
					}
				})
				if a.packageInitErr != nil || a.packageManager == nil {
					return
				}
				blocked := a.packageManager.LoadError()
				busy := a.packageJob != nil
				list := a.packageLists[a.packageEngine]
				if !list.checked {
					ui.Text(c, "尚未完整检查已安装列表；导入成功的包会先显示在下方。").FillWidth().FontSize(11.5).TextColor(s.Subtle)
				} else if len(list.receipts) == 0 {
					ui.Text(c, "没有通过本次检查的已安装包。").FillWidth().FontSize(12).TextColor(s.Subtle)
				}
				if list.err != nil {
					ui.Text(c, "列表问题："+list.err.Error()).FillWidth().FontSize(11.5).TextColor(s.Theme.Warning)
				}
				for _, receipt := range list.receipts {
					receipt := receipt
					ui.Row(c.Key(receipt.Digest)).FillWidth().Padding(inset, 14).Gap(10).Radius(10).AlignItems(ui.Center).
						Background(s.Card).Border(1, s.Theme.Border).Children(func() {
						ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
							ui.Text(c, receipt.Version).Bold().FontSize(13).TextColor(s.Theme.Text)
							ui.Text(c, fmt.Sprintf("包 %s · %d 个文件；运行时重新验证", shortPackageDigest(receipt.Digest), len(receipt.Files))).FontSize(11.5).TextColor(s.Subtle).Tooltip(receipt.Digest)
						})
						enableBtn := workbenchButton(c, "启用此包").Label("启用"+packageEngineLabel(receipt.Engine)+" "+receipt.Version+" "+shortPackageDigest(receipt.Digest)).
							Height(28).Padding(0, 12).Radius(6).FontSize(12).Border(1, s.Theme.Border).Disabled(busy || blocked != nil || a.enginePoison != nil)
						if !enableBtn.Hovered() && !enableBtn.Pressed() {
							enableBtn.Background(s.Theme.Surface)
						}
						if enableBtn.Clicked() {
							a.startPackageWork(packageActivateAction, receipt.Engine, receipt.Digest)
						}
					})
				}
			})
		})
	})
}

// Keep the captured operation reachable when the user returns to a document
// or the format configuration tab. This reads cached state only.
func (a *App) packageProgress(c *ui.Context) {
	j := a.packageJob
	if j == nil || a.ShowPlugins && a.showEnginePackages {
		return
	}
	s := workbenchAppearance(a.Dark)
	ui.Row(c.Key("package-progress")).Height(36).Shrink(0).Padding(4, 16).Gap(8).AlignItems(ui.Center).
		Background(s.Chrome).DrawOver(func(p *ui.Painter, r ui.Rect) {
		p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 1, W: r.W, H: 1}, s.Theme.Border, 0)
	}).Children(func() {
		ui.Text(c, packageEngineLabel(j.engine)+" · "+packageActionLabel(j.action)+"…").FontSize(11.5).TextColor(s.Subtle).Grow(1).Shrink(1).SingleLine().Tooltip(a.packageOutcome)
		if workbenchButton(c, "查看操作").Label("查看当前引擎包操作").Height(26).Padding(0, 10).FontSize(12).Border(1, s.Theme.Border).Clicked() {
			a.ShowPlugins, a.showEnginePackages = true, true
			a.packageEngine = j.engine
		}
		if workbenchButton(c, "取消").Label("取消当前引擎包操作并等待清理").Height(26).Padding(0, 10).FontSize(12).TextColor(s.Subtle).Clicked() {
			j.cancel()
			a.packageOutcome = "正在取消；等待文件与进程清理"
		}
	})
}
