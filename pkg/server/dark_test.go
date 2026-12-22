package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	goxrt "github.com/newoxanamerym/GoVex/pkg/runtime"
)

func TestClientJSIncludesDarkModeSync(t *testing.T) {
	app := New("test", func(ctx *goxrt.Context) goxrt.Component { return nil })
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/_gox/client.js", nil))
	body := rec.Body.String()
	for _, want := range []string{`applyDark(msg.dark)`, `syncInitialDark(`, `hasSavedDark()`, `gox-dark`} {
		if !strings.Contains(body, want) {
			t.Fatalf("expected %q in /_gox/client.js", want)
		}
	}
}

func TestToggleDarkRespectsSyncedClientPreferenceWithoutRenderRead(t *testing.T) {
	ctx := goxrt.NewContext()
	// Simulate a component that only calls ctx.ToggleDark() on click without reading ctx.Dark() in render.
	if ctx.UsesDark() {
		t.Fatal("expected UsesDark() == false before Dark()/SetDark()")
	}
	if !ctx.SyncClientDark(true) {
		t.Fatal("expected SyncClientDark(true) to apply browser preference")
	}
	if got := ctx.ToggleDark(); got {
		t.Fatalf("expected ToggleDark() after SyncClientDark(true) to switch to false, got %v", got)
	}
	dark, set, persist := ctx.DarkState()
	if dark || !set || !persist {
		t.Fatalf("unexpected DarkState after toggle: dark=%v set=%v persist=%v", dark, set, persist)
	}
}
