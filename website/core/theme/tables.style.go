package theme

import "github.com/newoxanamerym/GoVex/pkg/styles"

// Records table and copy-cell helpers (migrated from tables.css).
var (
	RecordsTable = styles.Style{
		Margin: "0",
		Radius: "12px",
		Rules: map[string]*styles.Style{
			" th":       {Padding: "8px 24px", FontSize: "17px", Extra: map[string]string{"vertical-align": "middle"}},
			" td":       {Padding: "8px 24px", FontSize: "17px", Extra: map[string]string{"vertical-align": "middle"}},
			" thead th": {Padding: "11px 24px", FontSize: "14px"},
		},
	}

	WithCopy = styles.Style{
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "space-between",
		Gap:            "16px",
		Color:          "var(--ink)",
		Rules: map[string]*styles.Style{
			" code":        {FontSize: "15px"},
			" .copy":       {Color: "var(--mute)"},
			" .copy:hover": {Color: "var(--ink)"},
		},
	}
)
