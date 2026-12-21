package runtime

// Dark reports whether dark mode is currently active for this session/context.
// Calling Dark() also opts the session into receiving the browser's initial
// dark-mode preference (from localStorage or prefers-color-scheme).
func (c *Context) Dark() bool {
	if c == nil {
		return false
	}
	c.mu.Lock()
	c.usesDark = true
	dark := c.dark
	c.mu.Unlock()
	return dark
}

// SetDark sets dark mode on the active context and synchronizes `body.dark` in
// the browser. By default, the preference is persisted in localStorage; pass
// `false` as the optional second argument (`ctx.SetDark(true, false)`) to apply
// it for the current session only without writing to localStorage.
func (c *Context) SetDark(dark bool, persist ...bool) {
	if c == nil {
		return
	}
	save := true
	if len(persist) > 0 {
		save = persist[0]
	}
	c.mu.Lock()
	c.dark = dark
	c.darkSet = true
	c.darkPersist = save
	c.usesDark = true
	onDirty := c.OnDirty
	if c.batchDepth > 0 {
		c.batchDirty = true
		onDirty = nil
	}
	c.mu.Unlock()
	if onDirty != nil {
		onDirty()
	}
}

// ToggleDark flips dark mode on the active context and returns the new state.
// Pass `false` as an optional argument (`ctx.ToggleDark(false)`) to skip
// persisting the choice in localStorage.
func (c *Context) ToggleDark(persist ...bool) bool {
	if c == nil {
		return false
	}
	c.mu.Lock()
	next := !c.dark
	c.mu.Unlock()
	c.SetDark(next, persist...)
	return next
}

// UsesDark reports whether any rendered component read ctx.Dark() or called SetDark.
func (c *Context) UsesDark() bool {
	if c == nil {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.usesDark
}

// DarkState returns the current dark mode value, whether SetDark was explicitly
// called on the server, and whether browser persistence is enabled.
func (c *Context) DarkState() (dark, set, persist bool) {
	if c == nil {
		return false, false, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.dark, c.darkSet, c.darkPersist
}

// SyncClientDark applies the browser's initial dark-mode preference when the
// server has not explicitly overridden it with SetDark/ToggleDark.
func (c *Context) SyncClientDark(dark bool) bool {
	if c == nil {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.darkSet || c.dark == dark {
		return false
	}
	c.dark = dark
	return true
}
