package runtime

import "testing"

func TestViewportFromSizeBreakpoints(t *testing.T) {
	mob := ViewportFromSize(390, 844, true)
	if !mob.IsMobile() || mob.IsTablet() || mob.IsDesktop() || !mob.Touch || !mob.Known || mob.Breakpoint() != "mobile" {
		t.Fatalf("unexpected mobile viewport: %+v", mob)
	}

	tab := ViewportFromSize(768, 1024, true)
	if tab.IsMobile() || !tab.IsTablet() || tab.IsDesktop() || tab.Breakpoint() != "tablet" {
		t.Fatalf("unexpected tablet viewport: %+v", tab)
	}

	desk := ViewportFromSize(1440, 900, false)
	if desk.IsMobile() || desk.IsTablet() || !desk.IsDesktop() || desk.Touch || desk.Breakpoint() != "desktop" {
		t.Fatalf("unexpected desktop viewport: %+v", desk)
	}
}

func TestViewportFromUserAgent(t *testing.T) {
	if vp := ViewportFromUserAgent("Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X)", ""); !vp.IsMobile() || !vp.Touch || vp.Known {
		t.Fatalf("expected mobile SSR guess for iPhone, got %+v", vp)
	}
	if vp := ViewportFromUserAgent("Mozilla/5.0 (iPad; CPU OS 17_0 like Mac OS X)", ""); !vp.IsTablet() || !vp.Touch || vp.Known {
		t.Fatalf("expected tablet SSR guess for iPad, got %+v", vp)
	}
	if vp := ViewportFromUserAgent("Mozilla/5.0 (X11; Linux x86_64)", "?1"); !vp.IsMobile() {
		t.Fatalf("expected Sec-CH-UA-Mobile=?1 to select mobile, got %+v", vp)
	}
	if vp := ViewportFromUserAgent("Mozilla/5.0 (X11; Linux x86_64)", ""); !vp.IsDesktop() || vp.Touch {
		t.Fatalf("expected desktop SSR default, got %+v", vp)
	}
}

func TestContextViewportSubscriptionAndReset(t *testing.T) {
	ctx := NewContext()
	ctx.InitViewportFromHeaders("Mozilla/5.0 (iPhone)", "")

	ctx.BeginRender()
	if ctx.UsesViewport() {
		t.Fatal("expected UsesViewport=false before Viewport() is called")
	}
	vp := ctx.Viewport()
	if !vp.IsMobile() || !ctx.UsesViewport() {
		t.Fatalf("expected mobile viewport and UsesViewport=true, got %+v (uses=%v)", vp, ctx.UsesViewport())
	}

	if !ctx.SetViewport(ViewportFromSize(1280, 800, false)) {
		t.Fatal("expected SetViewport to report change")
	}
	if ctx.SetViewport(ViewportFromSize(1280, 800, false)) {
		t.Fatal("expected SetViewport with identical dimensions to report false")
	}
	if got := ctx.Viewport(); !got.IsDesktop() || got.Width != 1280 || got.Height != 800 {
		t.Fatalf("unexpected updated viewport: %+v", got)
	}

	// Navigating away to a render pass that does not read Viewport() clears UsesViewport.
	ctx.BeginRender()
	if ctx.UsesViewport() {
		t.Fatal("expected BeginRender to reset UsesViewport")
	}
}
