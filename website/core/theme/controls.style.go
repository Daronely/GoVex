package theme

import "github.com/newoxanamerym/GoVex/pkg/styles"

// Shared action row and button styles.
var (
	Actions = styles.Style{
		Display:    "flex",
		FlexWrap:   "wrap",
		Gap:        "12px",
		PaddingTop: "6px",
	}

	Btn = styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		JustifyContent: "center",
		Gap:            "8px",
		MinHeight:      "50px",
		Padding:        "11px 22px",
		Border:         "1.5px solid var(--blue)",
		Radius:         "8px",
		Bg:             "var(--blue)",
		Color:          "#fff",
		FontWeight:     "700",
		FontSize:       "17px",
		LineHeight:     "24px",
		TextDecoration: "none",
		Transition:     "background-color 0.12s, border-color 0.12s",
		Hover:          &styles.Style{Bg: "var(--blue-hover)", BorderColor: "var(--blue-hover)"},
		Active:         &styles.Style{Bg: "var(--blue-press)", BorderColor: "var(--blue-press)"},
		Disabled: &styles.Style{
			Bg:          "var(--soft)",
			BorderColor: "var(--rule)",
			Color:       "var(--mute)",
			Cursor:      "not-allowed",
		},
		Rules: map[string]*styles.Style{
			"[data-gox-pending]": {Opacity: "0.7", Transition: "opacity 0.1s 0.15s"},
		},
	}

	BtnQuiet = Btn.Merge(styles.Style{
		Bg:          "none",
		BorderColor: "var(--control)",
		Color:       "var(--ink)",
		Hover:       &styles.Style{BorderColor: "var(--ink)", Bg: "var(--soft)"},
		Rules: map[string]*styles.Style{
			`[aria-pressed="true"]`: {
				Bg:          "var(--pick)",
				BorderColor: "var(--link)",
				Color:       "var(--link)",
			},
		},
	})

	BtnInk = Btn.Merge(styles.Style{
		BorderColor: "var(--navy)",
		Bg:          "var(--navy)",
		Hover:       &styles.Style{Bg: "#24304a", BorderColor: "#24304a"},
	})

	BtnInkLine = Btn.Merge(styles.Style{
		BorderColor: "var(--navy)",
		Bg:          "none",
		Color:       "var(--navy)",
		Hover:       &styles.Style{Bg: "rgba(11, 17, 32, 0.08)"},
	})

	Link = styles.Style{
		Padding:        "0",
		Border:         "0",
		Bg:             "none",
		Color:          "var(--link)",
		FontWeight:     "700",
		TextDecoration: "underline",
		Extra:          map[string]string{"text-underline-offset": "3px"},
	}

	Hint = styles.Style{
		Margin:     "0",
		Color:      "var(--mute)",
		FontSize:   "15px",
		LineHeight: "24px",
	}

	HintBad = Hint.Merge(styles.Style{
		Color:      "var(--bad)",
		FontWeight: "600",
	})

	Chips = styles.Style{
		Display:  "flex",
		Gap:      "8px",
		MaxWidth: "100%",
		Margin:   "0 -20px",
		Padding:  "4px 20px",
		Overflow: "auto",
		Extra:    map[string]string{"scrollbar-width": "none"},
		Md: &styles.Style{
			Margin:   "0",
			Padding:  "4px 0",
			FlexWrap: "wrap",
			Overflow: "visible",
		},
	}

	Chip = styles.Style{
		Display:    "flex",
		Gap:        "8px",
		FlexShrink: "0",
		Padding:    "7px 14px",
		Border:     "1px solid var(--control)",
		Radius:     "8px",
		Bg:         "var(--bg)",
		Color:      "var(--ink)",
		FontWeight: "600",
		FontSize:   "16px",
		LineHeight: "24px",
		Hover:      &styles.Style{BorderColor: "var(--ink)"},
		Rules: map[string]*styles.Style{
			" span":                      {FontWeight: "400", Color: "var(--mute)"},
			`[aria-pressed="true"]`:      {Bg: "var(--ink)", BorderColor: "var(--ink)", Color: "var(--bg)"},
			`[aria-pressed="true"] span`: {Color: "inherit"},
		},
	}
)
