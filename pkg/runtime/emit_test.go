package runtime

import "testing"

func TestContextEmitAndPop(t *testing.T) {
	ctx := NewContext()
	dirtyCalls := 0
	ctx.OnDirty = func() { dirtyCalls++ }

	// Empty names are ignored.
	ctx.Emit("", "ignored")
	if dirtyCalls != 0 || len(ctx.PopEmittedEvents()) != 0 {
		t.Fatalf("expected empty event name to be ignored")
	}

	ctx.Emit("toast", map[string]string{"text": "Saved"})
	ctx.Emit("download", "/file/123")
	if dirtyCalls != 2 {
		t.Fatalf("expected 2 OnDirty calls, got %d", dirtyCalls)
	}

	got := ctx.PopEmittedEvents()
	if len(got) != 2 || got[0].Name != "toast" || got[1].Name != "download" || got[1].Payload != "/file/123" {
		t.Fatalf("unexpected popped events: %+v", got)
	}
	if rem := ctx.PopEmittedEvents(); len(rem) != 0 {
		t.Fatalf("expected queue to be drained after PopEmittedEvents, got %+v", rem)
	}
}

func TestContextClientEffectLifecycle(t *testing.T) {
	ctx := NewContext()
	ctx.BeginRender()
	ctx.ClientEffect(`window.addEventListener("keydown", fn); return () => window.removeEventListener("keydown", fn);`)
	ctx.ClientEffectKey("pwa", `window.addEventListener("beforeinstallprompt", p);`)

	fx := ctx.Effects()
	if len(fx) != 2 || fx[0].Key != "#fx:0" || fx[1].Key != "#fx:pwa" {
		t.Fatalf("unexpected effects: %+v", fx)
	}

	ctx.BeginRender()
	if rem := ctx.Effects(); len(rem) != 0 {
		t.Fatalf("expected BeginRender to reset effects, got %+v", rem)
	}
}
