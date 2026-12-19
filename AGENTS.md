# AGENTS.md

This is a GoVex project: `.gox` files (Go + HTML-like JSX) compiled by `govex` into plain Go and built into one binary.
The full framework reference for AI assistants is `website/public/llms.txt` (served at https://govex-website.onrender.com/llms.txt). Read it before writing `.gox` code.

## Workflow

1. Edit `.gox` / `.go` files.
2. Run `govex check` and fix every error and warning.
3. Run `govex fmt` and `go vet ./...`.
4. Run `govex dev` to try it, `govex build -o app` to ship.

## Rules that prevent most mistakes

- Anything computed from `state` or a `flow` must be a `derived` declaration, not `:=` (that runs once at mount; warning W033).
- A component only accepts `<Card>...</Card>` children (otherwise E034) if it declares `children runtime.Children` (e.g. `children runtime.Children = nil` with `import "govex/runtime"`) and renders `{children}`.
- `import` is for Go packages only. GoX components and CSS go through `from "<alias>" use ...` and the aliases in `_mod.gox`.
- Every `<button>` needs `type`, every `<img>` an `alt`, every form field a label.
- Do not change `state` from your own goroutine: use `ctx.Update(func() { ... })`.
- Top-level `func`/`type`/`var` names must be unique across all `.gox` files sharing the same `mod`.
- Put shared styles and business logic in plain Go packages (`core/theme`, `core/store`), not inline in components.
- Do not add a `require` for GoVex in `go.mod`.
- Every handler argument comes from the browser: validate it on the server.
