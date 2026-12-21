package runtime

import "testing"

func TestContextDarkMode(t *testing.T) {
	ctx := NewContext()
	if ctx.Dark() {
		t.Fatal("expected initial Dark() == false")
	}
	if !ctx.UsesDark() {
		t.Fatal("expected Dark() call to mark UsesDark() == true")
	}

	// Browser initial preference syncs when server has not explicitly set dark mode.
	if !ctx.SyncClientDark(true) {
		t.Fatal("expected SyncClientDark(true) to apply and report change")
	}
	if !ctx.Dark() {
		t.Fatal("expected Dark() == true after SyncClientDark(true)")
	}
	if ctx.SyncClientDark(true) {
		t.Fatal("expected duplicate SyncClientDark(true) to report no change")
	}

	// ToggleDark defaults to persist=true and flips state.
	dirty := 0
	ctx.OnDirty = func() { dirty++ }
	if got := ctx.ToggleDark(); got {
		t.Fatal("expected ToggleDark() from true -> false")
	}
	dark, set, persist := ctx.DarkState()
	if dark || !set || !persist {
		t.Fatalf("DarkState() = (%v, %v, %v), want (false, true, true)", dark, set, persist)
	}
	if dirty != 1 {
		t.Fatalf("expected OnDirty called once, got %d", dirty)
	}

	// Optional second argument false disables localStorage persistence.
	ctx.SetDark(true, false)
	dark, set, persist = ctx.DarkState()
	if !dark || !set || persist {
		t.Fatalf("DarkState() = (%v, %v, %v), want (true, true, false)", dark, set, persist)
	}

	// Once server explicitly called SetDark, SyncClientDark must not override it.
	if ctx.SyncClientDark(false) {
		t.Fatal("expected SyncClientDark to be ignored after explicit SetDark")
	}
	if !ctx.Dark() {
		t.Fatal("expected Dark() to remain true")
	}
}
