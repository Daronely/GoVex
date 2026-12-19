package runtime

import (
	"bytes"
	"fmt"
	"io"
	"testing"
)

type slotChildComp struct {
	ctx      *Context
	open     bool
	children Children
}

func (c *slotChildComp) SetChildren(ch Children) { c.children = ch }

func (c *slotChildComp) Render(w io.Writer) error {
	if _, err := fmt.Fprintf(w, `<div data-open="%v">`, c.open); err != nil {
		return err
	}
	if err := RenderChildren(w, c.children); err != nil {
		return err
	}
	_, err := io.WriteString(w, "</div>")
	return err
}

func TestRenderChildWithChildrenPreservesState(t *testing.T) {
	ctx := NewContext()
	count := 1
	var child *slotChildComp

	renderParent := func() string {
		ctx.BeginRender()
		var buf bytes.Buffer
		err := ctx.RenderChildWithChildren(&buf, "Card:#1", PropsSig("Title"), func(w io.Writer) error {
			_, err := fmt.Fprintf(w, "<span>%d</span>", count)
			return err
		}, func() Component {
			child = &slotChildComp{ctx: ctx, open: true}
			return child
		})
		if err != nil {
			t.Fatal(err)
		}
		ctx.EndRender()
		return buf.String()
	}

	if got := renderParent(); got != `<div data-open="true"><span>1</span></div>` {
		t.Fatalf("first render = %q", got)
	}

	// Mutate child state and re-render parent with updated children content.
	child.open = false
	count = 2
	if got := renderParent(); got != `<div data-open="false"><span>2</span></div>` {
		t.Fatalf("second render = %q (expected child state preserved and children updated)", got)
	}
}
