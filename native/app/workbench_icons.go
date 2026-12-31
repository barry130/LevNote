package app

import (
	"bytes"
	_ "embed"
	"fmt"
	"image/png"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/ui/markdownbar"
)

// The workbench uses local, monochrome SVGs. They follow the theme's text
// color and never depend on a symbol font, a network asset or an icon package.
func workbenchSVG(body string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">` + body + `</svg>`))
}

//go:embed levnote.svg
var brandSVG []byte

var workbenchBrandIcon = ui.MustParseSVG(brandSVG)

// SetWindowIcon lets MyGo pick separate title-bar and taskbar sizes at the
// window's DPI. Explorer reads the same design from the executable resource.
func (a *App) SetWindowIcon() {
	var buf bytes.Buffer
	err := png.Encode(&buf, workbenchBrandIcon.Image(256, 256, nil))
	if err == nil {
		err = a.Window.SetIcon(buf.Bytes())
	}
	if err != nil {
		a.report(fmt.Errorf("设置窗口图标失败：%w", err))
	}
}

var (
	workbenchMoreIcon        = workbenchSVG(`<circle cx="5" cy="12" r="1"/><circle cx="12" cy="12" r="1"/><circle cx="19" cy="12" r="1"/>`)
	workbenchBookmarkIcon    = workbenchSVG(`<path d="M6 4a1 1 0 0 1 1-1h10a1 1 0 0 1 1 1v17l-6-4-6 4z"/>`)
	workbenchBookmarkedIcon  = workbenchSVG(`<path fill="currentColor" d="M6 4a1 1 0 0 1 1-1h10a1 1 0 0 1 1 1v17l-6-4-6 4z"/>`)
	workbenchCollectIcon     = workbenchSVG(`<rect x="7" y="3" width="14" height="16" rx="2"/><path d="M3 7v12a3 3 0 0 0 3 3h10M11 8h6M11 12h6M11 16h3"/>`)
	workbenchFilesIcon       = workbenchSVG(`<path d="M3 7a2 2 0 0 1 2-2h4.2l2 2.4H19a2 2 0 0 1 2 2V17a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V7z"/>`)
	workbenchOutlineIcon     = workbenchSVG(`<path d="M9 5h11M9 12h8M9 19h11"/><circle cx="4" cy="5" r="1"/><circle cx="4" cy="12" r="1"/><circle cx="4" cy="19" r="1"/>`)
	workbenchSearchIcon      = workbenchSVG(`<circle cx="10.5" cy="10.5" r="6.5"/><path d="m15.5 15.5 4.5 4.5"/>`)
	workbenchPluginsIcon     = workbenchSVG(`<rect x="3" y="3" width="7" height="7" rx="1.5"/><rect x="3" y="14" width="7" height="7" rx="1.5"/><rect x="14" y="14" width="7" height="7" rx="1.5"/><path d="M17.5 3v7M14 6.5h7"/>`)
	workbenchSettingsIcon    = workbenchSVG(`<path d="M3 6h4m4 0h10M3 12h10m4 0h4M3 18h4m4 0h10"/><circle cx="9" cy="6" r="2"/><circle cx="15" cy="12" r="2"/><circle cx="9" cy="18" r="2"/>`)
	workbenchFolderIcon      = workbenchSVG(`<path d="M3 8V6a2 2 0 0 1 2-2h5l2 3h7a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8h18"/>`)
	workbenchDocumentIcon    = workbenchSVG(`<path d="M14 3H7a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8l-5-5v5h5M9 12h6M9 16h4"/>`)
	workbenchMarkdownIcon    = workbenchSVG(`<rect x="2.5" y="5" width="19" height="14" rx="2"/><path d="M6 15V9l3 3 3-3v6M17 9v6m-2-2 2 2 2-2"/>`)
	workbenchCodeIcon        = workbenchSVG(`<path d="m8 7-5 5 5 5m8-10 5 5-5 5M14 4l-4 16"/>`)
	workbenchDiagramIcon     = workbenchSVG(`<rect x="8" y="3" width="8" height="5" rx="1.5"/><rect x="2" y="16" width="8" height="5" rx="1.5"/><rect x="14" y="16" width="8" height="5" rx="1.5"/><path d="M12 8v4M6 16v-4h12v4"/>`)
	workbenchChevronIcon     = workbenchSVG(`<path d="m9 6 6 6-6 6"/>`)
	workbenchNoticeIcon      = workbenchSVG(`<circle cx="12" cy="12" r="8.5"/><path d="M12 7.5v5m0 4v.1"/>`)
	workbenchPlusIcon        = workbenchSVG(`<path d="M12 5v14M5 12h14"/>`)
	workbenchWriteIcon       = workbenchSVG(`<path d="M12 4H5a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2h13a2 2 0 0 0 2-2v-7M17.5 3.5a2.12 2.12 0 0 1 3 3l-10 10-4 1 1-4zM16 5l3 3"/>`)
	workbenchTasksIcon       = workbenchSVG(`<rect x="3.5" y="3.5" width="17" height="17" rx="3"/><path d="m7.5 12 3 3 6-6"/>`)
	workbenchSaveIcon        = workbenchSVG(`<path d="M19 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11l5 5v11a2 2 0 0 1-2 2M17 21v-8H7v8M7 3v5h8"/>`)
	workbenchShapesIcon      = workbenchSVG(`<path d="m8 3 5 9H3L8 3M18.5 21a3.5 3.5 0 1 0 0-7 3.5 3.5 0 0 0 0 7M3 15h10v7H3z"/>`)
	workbenchCommandIcon     = workbenchSVG(`<path d="M9 9V6.5A2.5 2.5 0 1 0 6.5 9H9zm0 0v6m0-6h6m-6 6v2.5A2.5 2.5 0 1 1 6.5 15H9zm6-6h2.5A2.5 2.5 0 1 0 15 6.5V9zm0 6v2.5a2.5 2.5 0 1 0 2.5-2.5H15zm0-6v6"/>`)
	workbenchChevronDownIcon = workbenchSVG(`<path d="m6 9 6 6 6-6"/>`)
	workbenchSidebarIcon     = workbenchSVG(`<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M9 4v16"/>`)
	workbenchRefreshIcon     = workbenchSVG(`<path d="M20 12a8 8 0 1 1-2.34-5.66L20 8.5M20 4v4.5h-4.5"/>`)
	workbenchHistoryIcon     = workbenchSVG(`<path d="M3 12a9 9 0 1 0 3-6.7L3 8m0-5v5h5M12 7v5l3 2"/>`)
	workbenchSunIcon         = workbenchSVG(`<circle cx="12" cy="12" r="4"/><path d="M12 2v2m0 16v2M4.93 4.93l1.41 1.41m11.32 11.32 1.41 1.41M2 12h2m16 0h2M6.34 17.66l-1.41 1.41M19.07 4.93l-1.41 1.41"/>`)
	workbenchMoonIcon        = workbenchSVG(`<path d="M20.5 14.5A8.5 8.5 0 1 1 9.5 3.5a6.5 6.5 0 0 0 11 11z"/>`)
	workbenchOpenFileIcon    = workbenchSVG(`<path d="M14 3H7a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8l-5-5v5h5"/>`)
	workbenchPreviewIcon     = workbenchSVG(`<path d="M2.5 12s3.5-6.5 9.5-6.5S21.5 12 21.5 12s-3.5 6.5-9.5 6.5S2.5 12 2.5 12z"/><circle cx="12" cy="12" r="2.75"/>`)
	workbenchSplitIcon       = workbenchSVG(`<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M12 4v16"/>`)
	workbenchExportIcon      = workbenchSVG(`<path d="M12 3v12m0-12-4 4m4-4 4 4M4 14v5a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-5"/>`)
	workbenchCloseIcon       = workbenchSVG(`<path d="M6 6l12 12M18 6 6 18"/>`)
	workbenchArrowUpIcon     = workbenchSVG(`<path d="m18 15-6-6-6 6"/>`)
	workbenchArrowDownIcon   = workbenchSVG(`<path d="m6 9 6 6 6-6"/>`)
	workbenchBackIcon        = workbenchSVG(`<path d="M20 12H4m7-7-7 7 7 7"/>`)
	workbenchForwardIcon     = workbenchSVG(`<path d="M4 12h16m-7-7 7 7-7 7"/>`)
	workbenchReplaceIcon     = workbenchSVG(`<path d="M4 7h11m0 0-3-3m3 3-3 3M20 17H9m0 0 3-3m-3 3 3 3"/>`)
	workbenchReplaceAllIcon  = workbenchSVG(`<path d="M4 6h12m0 0-2.5-2.5M16 6l-2.5 2.5M4 12h12m0 0-2.5-2.5M16 12l-2.5 2.5M20 18H8m0 0 2.5-2.5M8 18l2.5 2.5"/>`)
	workbenchFolderFindIcon  = workbenchSVG(`<path d="M3 8V6a2 2 0 0 1 2-2h4l2 2.5h8a2 2 0 0 1 2 2V11M3 8v10a2 2 0 0 0 2 2h6"/><circle cx="16.5" cy="16.5" r="3.25"/><path d="m19 19 2 2"/>`)
	workbenchCopyIcon        = workbenchSVG(`<rect x="9" y="9" width="11" height="11" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/>`)
	workbenchInstallIcon     = workbenchSVG(`<path d="M12 3v12m0 0-4-4m4 4 4-4M4 17v2a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-2"/>`)
	workbenchImageIcon       = workbenchSVG(`<rect x="3" y="4" width="18" height="16" rx="2"/><circle cx="8.5" cy="9.5" r="1.5"/><path d="m21 15-5-5-8 8"/>`)
	workbenchSaveCopyIcon    = workbenchSVG(`<path d="M17 21H6a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2h9l4 4v11a2 2 0 0 1-2 2zM14 4v4h4M8 15h6m-3-3v6"/>`)
	workbenchTrashIcon       = workbenchSVG(`<path d="M3 6h18M8 6V4a1 1 0 0 1 1-1h6a1 1 0 0 1 1 1v2m2 0v13a2 2 0 0 1-2 2H8a2 2 0 0 1-2-2V6h12zM10 11v6M14 11v6"/>`)
	workbenchLockIcon        = workbenchSVG(`<rect x="5" y="10" width="14" height="11" rx="2"/><path d="M8 10V7a4 4 0 1 1 8 0v3M12 14v3"/>`)
	workbenchTagIcon         = workbenchSVG(`<path d="M3 4h9l9 9-8 8-10-10z"/><circle cx="8" cy="8" r="1"/>`)
	workbenchLinkIcon        = workbenchSVG(`<path d="M10 13a4 4 0 0 0 6 0l4-4a4 4 0 0 0-6-6l-2 2M14 11a4 4 0 0 0-6 0l-4 4a4 4 0 0 0 6 6l2-2"/>`)
	workbenchWrapIcon        = workbenchSVG(`<path d="M3 5h18M3 11h14a4 4 0 0 1 0 8h-6m3-3-3 3 3 3M3 17h3"/>`)
	workbenchFontIcon        = workbenchSVG(`<path d="M3 19 9 5l6 14M5 14h8M16 12h5m-2.5 0v7"/>`)
	workbenchLineIcon        = workbenchSVG(`<path d="M3 6h18M3 18h18M11 12h10M3 9l3 3-3 3"/>`)
	workbenchEbookIcon       = workbenchSVG(`<path d="M4 4.5A2.5 2.5 0 0 1 6.5 2H20v17H6.5A2.5 2.5 0 0 0 4 21.5zM4 4.5v17M8 6h8M8 10h8M8 14h6"/>`)
	workbenchCommentIcon     = workbenchSVG(`<path d="M5 5h14v11H9l-4 4zM8 9h8m-8 4h5"/>`)
	workbenchParagraphIcon   = workbenchSVG(`<path d="M7 4h7a4 4 0 0 1 0 8H7zm0 0v16m7-8v8M19 4v16"/>`)
	workbenchQuoteIcon       = workbenchSVG(`<path d="M10 11H5V6h6v6l-4 6m12-7h-5V6h6v6l-4 6"/>`)
	workbenchBulletListIcon  = workbenchSVG(`<circle cx="5" cy="6" r="1"/><circle cx="5" cy="12" r="1"/><circle cx="5" cy="18" r="1"/><path d="M9 6h11M9 12h11M9 18h11"/>`)
	workbenchNumberListIcon  = workbenchSVG(`<path d="M4 5h2v4M4 9h3M4 12h3l-3 3h3M10 6h11M10 12h11M10 18h11"/>`)
	workbenchStatisticsIcon  = workbenchSVG(`<path d="M4 20V11h4v9m2 0V5h4v15m2 0v-8h4v8M3 20h18"/>`)
	workbenchHeadingIcons    = [6]*ui.SVG{
		workbenchSVG(`<path d="M2.5 5v14m6-14v14m-6-7h6m5.5 3-1.5-2 4-4v14m-3 0h6"/>`),
		workbenchSVG(`<path d="M2.5 5v14m6-14v14m-6-7h6m5.5-3c0-3 7-3 7 0 0 2-7 5-7 8h7"/>`),
		workbenchSVG(`<path d="M2.5 5v14m6-14v14m-6-7h6m5.5-7h7v5h-6m2 0c5 0 5 8 0 8-1.5 0-2.5-.5-3-1.5"/>`),
		workbenchSVG(`<path d="M2.5 5v14m6-14v14m-6-7h6m6.5 7V5l-5 9h8"/>`),
		workbenchSVG(`<path d="M2.5 5v14m6-14v14m-6-7h6m6.5-7h6l-1 6c-6-1-8 7-2 7 2 0 3-.8 3.5-2"/>`),
		workbenchSVG(`<path d="M2.5 5v14m6-14v14m-6-7h6m7-7c-3 2-4 5-4 9 0 6 9 6 9 1 0-4-6-5-9-1"/>`),
	}
)

func workbenchCommandIconFor(id string) *ui.SVG {
	for _, action := range markdownbar.Actions {
		if id == "edit.markdown."+action.ID {
			return action.Icon
		}
	}
	switch id {
	case "file.versions", "file.compareSaved":
		return workbenchHistoryIcon
	case "edit.markdown.copyRich", "edit.markdown.copyHTMLCode":
		return workbenchCopyIcon
	case "edit.markdown.pasteRich":
		return workbenchMarkdownIcon
	case "file.version.create", "file.template.save":
		return workbenchSaveCopyIcon
	case "file.template.new", "edit.template.insert":
		return workbenchCollectIcon
	case "file.daily":
		return workbenchTasksIcon
	case "workspace.noteSettings", "workbench.shortcuts":
		return workbenchSettingsIcon
	case "bookmark.toggle", "bookmark.next", "bookmark.previous", "bookmark.clear", "bookmark.extract":
		return workbenchBookmarkIcon
	case "file.importOPML":
		return workbenchDiagramIcon
	case "file.exportOPML", "file.exportImagePNG", "file.exportPDF", "file.exportHTML":
		return workbenchExportIcon
	case "drawio.unpack":
		return workbenchShapesIcon
	case "edit.markdown.table.fromTSV", "edit.markdown.table.copyTSV", "edit.markdown.table.pasteTSV",
		"edit.markdown.table.pasteOffice", "edit.markdown.table.pasteDelimited", "edit.markdown.table.fromDelimited":
		return workbenchCollectIcon
	case "outline.markdownToMindmap":
		return workbenchDiagramIcon
	case "outline.mindmapToMarkdown":
		return workbenchMarkdownIcon
	case "edit.markdown.heading1":
		return workbenchHeadingIcons[0]
	case "edit.markdown.heading2":
		return workbenchHeadingIcons[1]
	case "edit.markdown.heading3":
		return workbenchHeadingIcons[2]
	case "edit.markdown.heading4":
		return workbenchHeadingIcons[3]
	case "edit.markdown.heading5":
		return workbenchHeadingIcons[4]
	case "edit.markdown.heading6":
		return workbenchHeadingIcons[5]
	case "edit.markdown.paragraph":
		return workbenchParagraphIcon
	case "edit.markdown.quote":
		return workbenchQuoteIcon
	case "edit.markdown.bullet":
		return workbenchBulletListIcon
	case "edit.markdown.ordered":
		return workbenchNumberListIcon
	case "edit.comment":
		return workbenchCommentIcon
	case "file.exportEPUB":
		return workbenchEbookIcon
	case "view.focus":
		return enterWritingIcon
	case "view.statistics":
		return workbenchStatisticsIcon
	case "view.typewriter":
		return typewriterIcon
	case "view.reveal":
		return workbenchFolderFindIcon
	case "library.insert":
		return workbenchLinkIcon
	case "file.new.markdown":
		return workbenchMarkdownIcon
	case "file.new.text", "file.exportDOCX":
		return workbenchDocumentIcon
	case "file.new.mindmap", "library.graph":
		return workbenchDiagramIcon
	case "file.new.drawio":
		return workbenchShapesIcon
	case "file.open":
		return workbenchOpenFileIcon
	case "file.folder", "view.files":
		return workbenchFolderIcon
	case "file.save":
		return workbenchSaveIcon
	case "file.saveAs":
		return workbenchSaveCopyIcon
	case "file.close", "language.cancel":
		return workbenchCloseIcon
	case "navigation.documents":
		return workbenchCollectIcon
	case "navigation.line", "language.definition":
		return workbenchLineIcon
	case "navigation.find":
		return workbenchReplaceIcon
	case "library.files", "language.references":
		return workbenchSearchIcon
	case "library.search":
		return workbenchFolderFindIcon
	case "library.tasks":
		return workbenchTasksIcon
	case "library.tags":
		return workbenchTagIcon
	case "library.relations", "library.follow":
		return workbenchLinkIcon
	case "library.back":
		return workbenchBackIcon
	case "library.forward":
		return workbenchForwardIcon
	case "fold.current":
		return workbenchChevronIcon
	case "fold.unfoldCurrent", "fold.unfoldAll":
		return workbenchChevronDownIcon
	case "fold.refresh":
		return workbenchRefreshIcon
	case "language.analyze", "view.source", "edit.autoPair":
		return workbenchCodeIcon
	case "language.symbols", "view.outline", "view.lineNumbers":
		return workbenchOutlineIcon
	case "language.info", "workbench.issues":
		return workbenchNoticeIcon
	case "language.complete", "language.rename":
		return workbenchWriteIcon
	case "view.preview", "view.toggleReading":
		return workbenchPreviewIcon
	case "view.split":
		return workbenchSplitIcon
	case "view.sidebar":
		return workbenchSidebarIcon
	case "view.theme":
		return workbenchMoonIcon
	case "view.wrap":
		return workbenchWrapIcon
	case "view.font.increase", "view.font.decrease", "view.fonts", "view.readingStyle", "view.readingPresets":
		return workbenchFontIcon
	case "workbench.settings":
		return workbenchSettingsIcon
	case "workbench.plugins":
		return workbenchPluginsIcon
	default:
		return workbenchCommandIcon
	}
}
