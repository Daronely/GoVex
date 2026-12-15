package theme

import "github.com/newoxanamerym/GoVex/pkg/styles"

// Example and Compare page component styles (migrated from examples.css).
var (
	Crumb = styles.Style{
		Display:    "flex",
		AlignItems: "center",
		Gap:        "6px",
		Color:      "var(--mute)",
		FontSize:   "16px",
		LineHeight: "24px",
		Rules: map[string]*styles.Style{
			" a":       {FontWeight: "600", TextDecoration: "none"},
			" a:hover": {TextDecoration: "underline", Extra: map[string]string{"text-underline-offset": "4px"}},
			" .ic":     {Width: "17px", Height: "17px"},
		},
	}

	Neighbours = styles.Style{
		Display: "none",
		Md:      &styles.Style{Display: "flex", FlexWrap: "wrap", Gap: "4px 32px"},
		Rules: map[string]*styles.Style{
			" .more": {FontWeight: "600"},
		},
	}

	Detail = styles.Style{
		Margin:     "8px 0 0",
		MaxWidth:   "760px",
		FontSize:   "18px",
		LineHeight: "28px",
		Md:         &styles.Style{FontSize: "20px", LineHeight: "31px"},
	}

	Stage = styles.Style{
		Padding: "20px",
		Border:  "1px solid var(--rule)",
		Radius:  "14px",
		Bg:      "var(--card)",
		Md:      &styles.Style{Padding: "36px"},
		Rules: map[string]*styles.Style{
			":has(.wall)": {Padding: "12px"},
		},
	}

	SourceBox = styles.Style{
		Overflow: "hidden",
		MinWidth: "0",
		Radius:   "14px",
		Bg:       "var(--code)",
		Rules: map[string]*styles.Style{
			" pre": {Padding: "18px 20px"},
		},
	}

	SourceBar = styles.Style{
		Display:        "flex",
		JustifyContent: "space-between",
		Extra:          map[string]string{"border-bottom": "1px solid #253047"},
	}

	SourceFiles = styles.Style{
		Display:  "flex",
		MinWidth: "0",
		Overflow: "auto",
		Extra:    map[string]string{"scrollbar-width": "none"},
		Rules: map[string]*styles.Style{
			" button":                      {Display: "flex", AlignItems: "center", Gap: "7px", FlexShrink: "0", Padding: "13px 14px 11px", Border: "0", Extra: map[string]string{"border-bottom": "2px solid transparent"}, Bg: "none", Color: "#b7c2d6", FontSize: "15px", LineHeight: "22px"},
			" button .ic":                  {Width: "17px", Height: "17px"},
			" button:hover":                {Color: white},
			` button[aria-pressed="true"]`: {Extra: map[string]string{"border-color": "var(--sun)"}, Color: white, FontWeight: "600"},
			" button:only-child":           {Cursor: "default"},
		},
	}
)
