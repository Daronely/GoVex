package cli

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/newoxanamerym/GoVex/internal/modfile"
)

func TestParsePackageTarget(t *testing.T) {
	cases := []struct {
		raw     string
		kind    string
		source  string
		subpath string
		ver     string
	}{
		{
			raw:    "github.com/acme/vex-toast@v0.1.0",
			kind:   "forge",
			source: "github.com/acme/vex-toast",
			ver:    "v0.1.0",
		},
		{
			raw:     "https://github.com/acme/monorepo//packages/toast@v1.2.3",
			kind:    "forge",
			source:  "github.com/acme/monorepo",
			subpath: "packages/toast",
			ver:     "v1.2.3",
		},
		{
			raw:    "https://cdn.example.com/vex-toast-0.1.0.tar.gz",
			kind:   "archive",
			source: "https://cdn.example.com/vex-toast-0.1.0.tar.gz",
			ver:    "archive",
		},
		{
			raw:    "git@github.com:acme/private-pkg.git@v0.2.0",
			kind:   "git",
			source: "git@github.com:acme/private-pkg.git",
			ver:    "v0.2.0",
		},
		{
			raw:    "git@example.com:pkg.git",
			kind:   "git",
			source: "git@example.com:pkg.git",
		},
	}

	for _, tc := range cases {
		pt, err := parsePackageTarget(tc.raw)
		if err != nil {
			t.Fatalf("parsePackageTarget(%q) error: %v", tc.raw, err)
		}
		if pt.Kind != tc.kind || pt.Source != tc.source || pt.Subpath != tc.subpath || pt.Version != tc.ver {
			t.Fatalf("parsePackageTarget(%q) = %+v, want kind=%q source=%q subpath=%q ver=%q",
				tc.raw, pt, tc.kind, tc.source, tc.subpath, tc.ver)
		}
	}
}

func TestRunAddAndInstallFromHTTPArchive(t *testing.T) {
	archiveBytes := buildTestTarGz(t, map[string]string{
		"vex-toast-0.1.0/_mod.gox": `pkg {
    name  -> "vex-toast"
    entry -> "./index.gox"
}
map {
    components -> "./src/components/"
}
`,
		"vex-toast-0.1.0/index.gox": `mod vex_toast

from "components" export { Toast }
`,
		"vex-toast-0.1.0/src/components/Toast.gox": `mod components

export component Toast(msg string) {
    return <div>{msg}</div>
}
`,
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/gzip")
		_, _ = w.Write(archiveBytes)
	}))
	defer srv.Close()

	projDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(projDir, "go.mod"), []byte("module example.com/demo\n\ngo 1.24\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(projDir, "_mod.gox"), []byte("map {\n    root -> \"./core/App.gox\"\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(projDir, "core"), 0o755); err != nil {
		t.Fatal(err)
	}
	appGox := `mod app

from "toast" use { Toast }

export component App() {
    return <Toast msg="added via govex add" />
}
`
	if err := os.WriteFile(filepath.Join(projDir, "core", "App.gox"), []byte(appGox), 0o644); err != nil {
		t.Fatal(err)
	}

	archiveURL := srv.URL + "/vex-toast-0.1.0.tar.gz"
	if err := RunAdd([]string{archiveURL, "--as", "toast", projDir}); err != nil {
		t.Fatalf("RunAdd failed: %v", err)
	}

	mf, err := modfile.Load(projDir)
	if err != nil {
		t.Fatalf("modfile.Load failed: %v", err)
	}
	if target, ok := mf.Aliases["toast"]; !ok || !strings.Contains(target, ".gox/pkg/") {
		t.Fatalf("expected toast alias in _mod.gox, got %+v", mf.Aliases)
	}

	lf, err := modfile.LoadLock(projDir)
	if err != nil {
		t.Fatalf("modfile.LoadLock failed: %v", err)
	}
	lp, ok := lf.Packages["toast"]
	if !ok || lp.Source != archiveURL || !strings.HasPrefix(lp.Integrity, "sha256-") {
		t.Fatalf("unexpected lock entry: %+v", lp)
	}

	// Verify the added package compiles and builds cleanly end-to-end.
	b, err := NewBuilder(projDir)
	if err != nil {
		t.Fatalf("NewBuilder failed: %v", err)
	}
	if _, err := b.Check(); err != nil {
		t.Fatalf("Check failed: %v", err)
	}
	if _, err := b.Build(filepath.Join(projDir, "app-bin"), false); err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	// Delete .gox/pkg/ and verify `govex install` restores it from `_mod.lock`.
	if err := os.RemoveAll(filepath.Join(projDir, ".gox", "pkg")); err != nil {
		t.Fatal(err)
	}
	if err := RunInstall([]string{projDir}); err != nil {
		t.Fatalf("RunInstall failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(projDir, filepath.FromSlash(lp.Path), "index.gox")); err != nil {
		t.Fatalf("expected restored package index.gox: %v", err)
	}

	// Tamper integrity in _mod.lock and ensure RunInstall rejects it.
	if err := os.RemoveAll(filepath.Join(projDir, ".gox", "pkg")); err != nil {
		t.Fatal(err)
	}
	lp.Integrity = "sha256-deadbeef"
	lf.Packages["toast"] = lp
	if err := modfile.SaveLock(projDir, lf); err != nil {
		t.Fatal(err)
	}
	if err := RunInstall([]string{projDir}); err == nil || !strings.Contains(err.Error(), "integrity mismatch") {
		t.Fatalf("expected integrity mismatch error, got: %v", err)
	}
}

func buildTestTarGz(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for name, content := range files {
		hdr := &tar.Header{
			Name: name,
			Mode: 0o644,
			Size: int64(len(content)),
		}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// newTransitiveFixture serves a "card" archive whose _mod.lock depends on a
// "badge" archive, and returns a project directory with an App using card.
func newTransitiveFixture(t *testing.T) (projDir, cardURL, badgeURL string) {
	t.Helper()
	badgeArchive := buildTestTarGz(t, map[string]string{
		"vex-badge-0.1.0/_mod.gox": `pkg {
    name  -> "badge"
    entry -> "./index.gox"
}
map {
    components -> "./src/components/"
}
`,
		"vex-badge-0.1.0/index.gox": `mod vex_badge

from "components" export { Badge }
`,
		"vex-badge-0.1.0/src/components/Badge.gox": `mod components

export component Badge(label string) {
    return <span>{label}</span>
}
`,
	})

	var cardArchive []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/gzip")
		switch r.URL.Path {
		case "/vex-badge-0.1.0.tar.gz":
			_, _ = w.Write(badgeArchive)
		case "/vex-card-0.1.0.tar.gz":
			_, _ = w.Write(cardArchive)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	badgeURL = srv.URL + "/vex-badge-0.1.0.tar.gz"
	cardURL = srv.URL + "/vex-card-0.1.0.tar.gz"

	cardArchive = buildTestTarGz(t, map[string]string{
		"vex-card-0.1.0/_mod.gox": `pkg {
    name  -> "card"
    entry -> "./index.gox"
}
map {
    components -> "./src/components/"
    badge      -> "./.gox/pkg/placeholder/"
}
`,
		"vex-card-0.1.0/_mod.lock": `{
  "version": 1,
  "packages": {
    "badge": {
      "source": "` + badgeURL + `",
      "version": "archive",
      "integrity": "",
      "path": ".gox/pkg/placeholder"
    }
  }
}
`,
		"vex-card-0.1.0/index.gox": `mod vex_card

from "components" export { Card }
`,
		"vex-card-0.1.0/src/components/Card.gox": `mod components

from "badge" use { Badge }

export component Card(title string) {
    return (
        <section>
            <h2>{title}</h2>
            <Badge label="new" />
        </section>
    )
}
`,
	})

	projDir = t.TempDir()
	if err := os.WriteFile(filepath.Join(projDir, "go.mod"), []byte("module example.com/transitive\n\ngo 1.24\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(projDir, "_mod.gox"), []byte("map {\n    root -> \"./core/App.gox\"\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(projDir, "core"), 0o755); err != nil {
		t.Fatal(err)
	}
	appGox := `mod app

from "card" use { Card }

export component App() {
    return <Card title="Transitive" />
}
`
	if err := os.WriteFile(filepath.Join(projDir, "core", "App.gox"), []byte(appGox), 0o644); err != nil {
		t.Fatal(err)
	}
	return projDir, cardURL, badgeURL
}

func TestRunAddTransitiveDependenciesDeduplicated(t *testing.T) {
	projDir, cardURL, badgeURL := newTransitiveFixture(t)

	if err := RunAdd([]string{cardURL, "--as", "card", projDir}); err != nil {
		t.Fatalf("RunAdd(card) failed: %v", err)
	}

	// Root _mod.gox should only have `root` and `card` (no transitive `badge` leak).
	rootMF, err := modfile.Load(projDir)
	if err != nil {
		t.Fatalf("modfile.Load(root) failed: %v", err)
	}
	if _, leaked := rootMF.Aliases["badge"]; leaked {
		t.Fatalf("transitive alias 'badge' should not leak into root _mod.gox: %+v", rootMF.Aliases)
	}

	// Root _mod.lock should have both `card` (direct) and `badge` (transitive).
	lf, err := modfile.LoadLock(projDir)
	if err != nil {
		t.Fatalf("modfile.LoadLock failed: %v", err)
	}
	if !lf.Packages["badge"].Transitive || lf.Packages["card"].Transitive {
		t.Fatalf("unexpected transitive flags in _mod.lock: %+v", lf.Packages)
	}

	// Adding `badge` directly should reuse the same directory without duplicating `.gox/pkg/`.
	if err := RunAdd([]string{badgeURL, "--as", "badge", projDir}); err != nil {
		t.Fatalf("RunAdd(badge) failed: %v", err)
	}
	entries, err := os.ReadDir(filepath.Join(projDir, ".gox", "pkg"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		t.Fatalf("expected exactly 2 deduplicated package dirs in .gox/pkg/, got %d", len(entries))
	}
	lf, err = modfile.LoadLock(projDir)
	if err != nil {
		t.Fatal(err)
	}
	if lf.Packages["badge"].Transitive {
		t.Fatalf("expected direct RunAdd(badge) to promote badge to non-transitive: %+v", lf.Packages["badge"])
	}

	// End-to-end Check + Build with transitive dependency.
	b, err := NewBuilder(projDir)
	if err != nil {
		t.Fatalf("NewBuilder failed: %v", err)
	}
	if _, err := b.Check(); err != nil {
		t.Fatalf("Check failed: %v", err)
	}
	if _, err := b.Build(filepath.Join(projDir, "app-bin"), false); err != nil {
		t.Fatalf("Build failed: %v", err)
	}
}

func TestRunInstallRewritesTransitiveAliases(t *testing.T) {
	projDir, cardURL, _ := newTransitiveFixture(t)
	if err := RunAdd([]string{cardURL, "--as", "card", projDir}); err != nil {
		t.Fatalf("RunAdd(card) failed: %v", err)
	}
	lf, err := modfile.LoadLock(projDir)
	if err != nil {
		t.Fatal(err)
	}
	wantBadge := "../" + filepath.Base(lf.Packages["badge"].Path) + "/"

	// Simulate a fresh clone: only _mod.gox and _mod.lock survive.
	if err := os.RemoveAll(filepath.Join(projDir, ".gox")); err != nil {
		t.Fatal(err)
	}
	if err := RunInstall([]string{projDir}); err != nil {
		t.Fatalf("RunInstall failed: %v", err)
	}

	cardMF, err := modfile.Load(filepath.Join(projDir, filepath.FromSlash(lf.Packages["card"].Path)))
	if err != nil {
		t.Fatalf("modfile.Load(card) failed: %v", err)
	}
	if got := cardMF.Aliases["badge"]; got != wantBadge {
		t.Fatalf("card's badge alias after install = %q, want %q", got, wantBadge)
	}

	b, err := NewBuilder(projDir)
	if err != nil {
		t.Fatalf("NewBuilder failed: %v", err)
	}
	if _, err := b.Check(); err != nil {
		t.Fatalf("Check after install failed: %v", err)
	}
}

func TestSplitVersionSuffix(t *testing.T) {
	cases := []struct{ in, src, ver string }{
		{"github.com/acme/pkg@v1.0.0", "github.com/acme/pkg", "v1.0.0"},
		{"github.com/acme/pkg", "github.com/acme/pkg", ""},
		{"git@github.com:acme/pkg.git@v0.2.0", "git@github.com:acme/pkg.git", "v0.2.0"},
		{"git@example.com:pkg.git", "git@example.com:pkg.git", ""},
		{"git@example.com:pkg.git@v1.2.3", "git@example.com:pkg.git", "v1.2.3"},
		{"ssh://git@example.com/acme/pkg.git", "ssh://git@example.com/acme/pkg.git", ""},
		{"ssh://git@example.com/acme/pkg.git@v1", "ssh://git@example.com/acme/pkg.git", "v1"},
	}
	for _, tc := range cases {
		src, ver := splitVersionSuffix(tc.in)
		if src != tc.src || ver != tc.ver {
			t.Errorf("splitVersionSuffix(%q) = (%q, %q), want (%q, %q)", tc.in, src, ver, tc.src, tc.ver)
		}
	}
}

// newAddProject scaffolds a minimal GoVex project (no .gitignore) that RunAdd
// accepts: a valid manifest, entrypoint and go.mod.
func newAddProject(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/demo\n\ngo 1.24\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "_mod.gox"), []byte("map {\n    root -> \"./core/App.gox\"\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "core"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "core", "App.gox"), []byte("mod app\n\nexport component App() {\n    return <h1>demo</h1>\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestRunAddEnsuresGoxIgnored(t *testing.T) {
	archiveBytes := buildTestTarGz(t, map[string]string{
		"vex-toast-0.1.0/_mod.gox": `pkg {
    name  -> "vex-toast"
    entry -> "./index.gox"
}
`,
		"vex-toast-0.1.0/index.gox": "mod vex_toast\n",
	})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/gzip")
		_, _ = w.Write(archiveBytes)
	}))
	defer srv.Close()

	cases := []struct {
		name      string
		gitignore string // initial .gitignore content; empty string means no file
		want      string // expected .gitignore content after RunAdd
	}{
		{"creates .gitignore when absent", "", ".gox/\n"},
		{"appends to existing .gitignore", "dist/\n*.exe\n", "dist/\n*.exe\n.gox/\n"},
		{"appends after missing final newline", "dist/", "dist/\n.gox/\n"},
		{"leaves already ignored untouched", ".gox/\ndist/\n", ".gox/\ndist/\n"},
		{"accepts bare .gox entry", ".gox\n", ".gox\n"},
		{"accepts root-anchored entry", "/.gox/\n", "/.gox/\n"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			projDir := newAddProject(t)
			if tc.gitignore != "" {
				if err := os.WriteFile(filepath.Join(projDir, ".gitignore"), []byte(tc.gitignore), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if err := RunAdd([]string{srv.URL + "/vex-toast-0.1.0.tar.gz", "--as", "toast", projDir}); err != nil {
				t.Fatalf("RunAdd failed: %v", err)
			}
			got, err := os.ReadFile(filepath.Join(projDir, ".gitignore"))
			if err != nil {
				t.Fatalf("reading .gitignore after RunAdd: %v", err)
			}
			if string(got) != tc.want {
				t.Fatalf(".gitignore = %q, want %q", got, tc.want)
			}
		})
	}
}
