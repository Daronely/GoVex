package theme

import "github.com/newoxanamerym/GoVex/pkg/styles"

// Shared demo primitives (migrated from demos.css).
var (
	DemoStack = styles.Style{
		Display:  "grid",
		GridCols: "minmax(0, 1fr)",
		Gap:      "16px",
	}

	DemoEmpty = styles.Style{
		Display: "grid",
		Gap:     "2px",
		Padding: "20px",
		Border:  "1px solid var(--rule)",
		Radius:  "10px",
		Color:   "var(--mute)",
		Extra:   map[string]string{"justify-items": "start"},
	}

	DemoRowsScroll = styles.Style{
		Margin:    "0",
		Padding:   "0",
		MaxHeight: "384px",
		Overflow:  "auto",
		Extra:     map[string]string{"list-style": "none"},
		Rules: map[string]*styles.Style{
			" li": {
				Display:       "flex",
				FlexDirection: "column",
				AlignItems:    "flex-start",
				Gap:           "0",
				Padding:       "10px 0",
				Extra:         map[string]string{"border-top": "1px solid var(--rule)"},
				Color:         "var(--ink)",
				FontSize:      "16px",
				LineHeight:    "24px",
			},
			" code": {FontWeight: "600", FontSize: "15px"},
			" span": {Color: "var(--body)"},
		},
	}
)
