package theme

import "github.com/newoxanamerym/GoVex/pkg/styles"

// Compare page layout and typography styles.
var (
	CompareRun = styles.Style{
		Display:    "grid",
		Gap:        "12px",
		AlignItems: "center",
		Lg:         &styles.Style{GridCols: "330px 1fr", Gap: "20px"},
		Rules: map[string]*styles.Style{
			" p":   {Margin: "0", FontSize: "16px", LineHeight: "24px"},
			" pre": {Margin: "0", Padding: "12px 16px", Overflow: "auto", Radius: "10px", Bg: "var(--code)", Color: "#dce4f2", FontSize: "15px", LineHeight: "24px"},
		},
	}

	CompareHead = styles.Style{
		Display:        "flex",
		FlexWrap:       "wrap",
		AlignItems:     "flex-end",
		JustifyContent: "space-between",
		Gap:            "16px",
		Padding:        "32px 0 0",
		Rules: map[string]*styles.Style{
			" h2": {Margin: "0 0 8px"},
			" p":  {Margin: "0", MaxWidth: "720px", FontSize: "18px", LineHeight: "28px"},
		},
	}

	CompareWhen = styles.Style{
		Color:      "var(--mute)",
		FontSize:   "15px",
		LineHeight: "22px",
		Lg:         &styles.Style{TextAlign: "right"},
	}

	CompareNotes = styles.Style{
		Display: "grid",
		Gap:     "24px",
		Padding: "8px 0 0",
		Lg:      &styles.Style{GridCols: "repeat(3, 1fr)", Gap: "40px"},
		Rules: map[string]*styles.Style{
			" h3": {Margin: "0 0 6px", Color: "var(--ink)", FontFamily: "var(--display)", FontWeight: "800", FontSize: "19px", LineHeight: "26px", LetterSpacing: "-.02em"},
			" p":  {Margin: "0", FontSize: "16px", LineHeight: "25px"},
		},
	}
)
