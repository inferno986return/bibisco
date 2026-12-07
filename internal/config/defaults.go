package config

// DefaultProperties returns the initial global preference key-value pairs.
func DefaultProperties() map[string]string {
	return map[string]string{
		"locale":                   "en",
		"theme":                    "classic",
		"zoomLevel":                "100",
		"font":                     "garamond",
		"font-size":                "medium",
		"linespacing":              "14",
		"paragraphspacing":         "medium",
		"indentParagraphEnabled":   "true",
		"spellCheckEnabled":        "true",
		"autoSaveEnabled":          "true",
		"autocapitalizeEnabled":    "true",
		"projectsDirectory":        "",
		"backupDirectory":          "",
		"maxBackupNumber":          "10",
		"autoBackupOnExit":         "true",
		"autoBackupFrequency":      "TWO_HOURS",
		"sceneseparator":           "blank_line",
		"chaptertitleformat":       "numbertitle",
		"chaptertitleposition":     "left",
		"exportscenetitle":         "false",
		"scenetitleformat":         "title",
		"scenetitleposition":       "left",
		"pagenumberposition":       "footer",
		"pagenumberalignment":      "center",
		"showfirstpagenumber":      "false",
		"pagenumberformat":         "number",
		"exporthighlightedtext":    "false",
		"exportpath":               "",
		"exportfontsize":           "12",
		"exportunansweredquestions": "false",
		"autoOpenProjectExplorer":  "false",
		"defaultElementOpenMode":   "edit",
	}
}
