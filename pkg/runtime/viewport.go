package runtime

import "strings"

const (
	// BreakpointMobileMax is the exclusive upper width (in CSS pixels) for mobile viewports.
	BreakpointMobileMax = 768
	// BreakpointTabletMax is the exclusive upper width (in CSS pixels) for tablet viewports.
	BreakpointTabletMax = 1024
)

// Viewport describes the current browser viewport and device form factor.
// During initial SSR (before WebSocket handshake), Width and Height may be 0 while
// Mobile/Tablet/Desktop are inferred from HTTP User-Agent and Client Hints headers.
type Viewport struct {
	Width   int
	Height  int
	Touch   bool
	Mobile  bool
	Tablet  bool
	Desktop bool
	Known   bool // True once the browser has reported its actual dimensions
}

// IsMobile reports whether the viewport is phone-sized or a mobile device.
func (v Viewport) IsMobile() bool { return v.Mobile }

// IsTablet reports whether the viewport is tablet-sized.
func (v Viewport) IsTablet() bool { return v.Tablet }

// IsDesktop reports whether the viewport is desktop-sized.
func (v Viewport) IsDesktop() bool { return v.Desktop }

// Breakpoint returns "mobile", "tablet", or "desktop".
func (v Viewport) Breakpoint() string {
	switch {
	case v.Mobile:
		return "mobile"
	case v.Tablet:
		return "tablet"
	default:
		return "desktop"
	}
}

// ViewportFromSize constructs a Viewport from concrete browser dimensions and touch capability.
func ViewportFromSize(width, height int, touch bool) Viewport {
	if width < 0 {
		width = 0
	}
	if height < 0 {
		height = 0
	}
	return Viewport{
		Width:   width,
		Height:  height,
		Touch:   touch,
		Mobile:  width < BreakpointMobileMax,
		Tablet:  width >= BreakpointMobileMax && width < BreakpointTabletMax,
		Desktop: width >= BreakpointTabletMax,
		Known:   true,
	}
}

// ViewportFromUserAgent infers an initial SSR Viewport from HTTP User-Agent and Sec-CH-UA-Mobile headers.
func ViewportFromUserAgent(ua, chMobile string) Viewport {
	switch strings.TrimSpace(chMobile) {
	case "?1":
		return Viewport{Mobile: true, Touch: true}
	case "?0":
		return Viewport{Desktop: true}
	}
	lower := strings.ToLower(ua)
	switch {
	case strings.Contains(lower, "ipad"),
		strings.Contains(lower, "tablet"),
		strings.Contains(lower, "android") && !strings.Contains(lower, "mobile"):
		return Viewport{Tablet: true, Touch: true}
	case strings.Contains(lower, "mobi"),
		strings.Contains(lower, "iphone"),
		strings.Contains(lower, "ipod"),
		strings.Contains(lower, "android"):
		return Viewport{Mobile: true, Touch: true}
	default:
		return Viewport{Desktop: true}
	}
}

// Viewport returns the current viewport info and subscribes this render pass to viewport updates.
func (c *Context) Viewport() Viewport {
	if c == nil {
		return Viewport{Desktop: true}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.usesViewport = true
	if !c.viewport.Mobile && !c.viewport.Tablet && !c.viewport.Desktop {
		return Viewport{Desktop: true}
	}
	return c.viewport
}

// UsesViewport reports whether the most recent render pass called Viewport().
func (c *Context) UsesViewport() bool {
	if c == nil {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.usesViewport
}

// SetViewport updates the context's viewport and reports whether it changed.
func (c *Context) SetViewport(vp Viewport) bool {
	if c == nil {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.viewport == vp {
		return false
	}
	c.viewport = vp
	return true
}

// InitViewportFromHeaders seeds the initial SSR viewport from HTTP request headers
// if the browser has not yet reported exact dimensions.
func (c *Context) InitViewportFromHeaders(ua, chMobile string) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.viewport.Known {
		return
	}
	c.viewport = ViewportFromUserAgent(ua, chMobile)
}
