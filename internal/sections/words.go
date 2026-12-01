package sections

// The one place that names the sections and panes of BurnMon Dev. The gear's
// Layout tab and the screen both read these names (rule 15, one word per
// meaning); TestPaneWords keeps Groups and Panes equal to them, and a page test
// keeps the page's own pane list equal to them. Chosen by lane A, for the gate
// (spec L6, L7).

// SectionNames maps a Group id to its name.
var SectionNames = map[string]string{
	"status":          "Status",
	"sessions_30min":  "Sessions, last 30 min",
	"processes_30min": "Processes, last 30 min",
	"todo":            "Microsoft To Do",
}

// PaneNames maps a Pane id to its name.
var PaneNames = map[string]string{
	"status_row1":      "Top row",
	"burn_30min":       "Chart",
	"sessions_list":    "Sessions list",
	"vendor_strip":     "Vendor strip",
	"activity_heatmap": "Activity and Heatmap",
	"turn_ticker":      "Turn ticker",
	"system":           "System",
	"process_groups":   "Process groups",
	"processes":        "Processes",
	"todo":             "To Do",
}
