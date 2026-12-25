package app

import "github.com/egoist/mygo/ui"

// The workbench uses local, monochrome SVGs. They follow the theme's text
// color and never depend on a symbol font, a network asset or an icon package.
func workbenchSVG(body string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">` + body + `</svg>`))
}

var (
	workbenchBookmarkIcon    = workbenchSVG(`<path d="M6 4a1 1 0 0 1 1-1h10a1 1 0 0 1 1 1v17l-6-4-6 4z"/>`)
	workbenchBookmarkedIcon  = workbenchSVG(`<path fill="currentColor" d="M6 4a1 1 0 0 1 1-1h10a1 1 0 0 1 1 1v17l-6-4-6 4z"/>`)
	workbenchCollectIcon     = workbenchSVG(`<rect x="7" y="3" width="14" height="16" rx="2"/><path d="M3 7v12a3 3 0 0 0 3 3h10M11 8h6M11 12h6M11 16h3"/>`)
	workbenchBrandIcon       = workbenchSVG(`<path d="M6.5 5v11.5a2 2 0 0 0 2 2H17.5" stroke-width="2.3"/><path d="M12.5 5.5h5v5" stroke-width="2.1"/><path d="M11.5 11.5l6-6" stroke-width="2.1"/>`)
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
	workbenchReplaceIcon     = workbenchSVG(`<path d="M4 7h11m0 0-3-3m3 3-3 3M20 17H9m0 0 3-3m-3 3 3 3"/>`)
	workbenchReplaceAllIcon  = workbenchSVG(`<path d="M4 6h12m0 0-2.5-2.5M16 6l-2.5 2.5M4 12h12m0 0-2.5-2.5M16 12l-2.5 2.5M20 18H8m0 0 2.5-2.5M8 18l2.5 2.5"/>`)
	workbenchFolderFindIcon  = workbenchSVG(`<path d="M3 8V6a2 2 0 0 1 2-2h4l2 2.5h8a2 2 0 0 1 2 2V11M3 8v10a2 2 0 0 0 2 2h6"/><circle cx="16.5" cy="16.5" r="3.25"/><path d="m19 19 2 2"/>`)
	workbenchCopyIcon        = workbenchSVG(`<rect x="9" y="9" width="11" height="11" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/>`)
	workbenchInstallIcon     = workbenchSVG(`<path d="M12 3v12m0 0-4-4m4 4 4-4M4 17v2a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-2"/>`)
	workbenchImageIcon       = workbenchSVG(`<rect x="3" y="4" width="18" height="16" rx="2"/><circle cx="8.5" cy="9.5" r="1.5"/><path d="m21 15-5-5-8 8"/>`)
	workbenchSaveCopyIcon    = workbenchSVG(`<path d="M17 21H6a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2h9l4 4v11a2 2 0 0 1-2 2zM14 4v4h4M8 15h6m-3-3v6"/>`)
	workbenchTrashIcon       = workbenchSVG(`<path d="M3 6h18M8 6V4a1 1 0 0 1 1-1h6a1 1 0 0 1 1 1v2m2 0v13a2 2 0 0 1-2 2H8a2 2 0 0 1-2-2V6h12zM10 11v6M14 11v6"/>`)
)
