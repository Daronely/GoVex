package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCompileGoxAndCheckParallel(t *testing.T) {
	dir := t.TempDir()
	copyExampleDir(t, filepath.Join(detectGoXRepoRoot(), "examples", "studio"), dir)

	b, err := NewBuilder(dir)
	if err != nil {
		t.Fatal(err)
	}
	checked, err := b.Check()
	if err != nil {
		t.Fatalf("Check failed: %v", err)
	}
	if checked == 0 {
		t.Fatal("expected Check to validate at least one .gox file")
	}

	compiled, skipped, _, err := b.CompileGox()
	if err != nil {
		t.Fatalf("CompileGox failed: %v", err)
	}
	if compiled != checked || skipped != 0 {
		t.Fatalf("expected compiled=%d skipped=0, got compiled=%d skipped=%d", checked, compiled, skipped)
	}

	// Second pass with unchanged sources must skip every file.
	compiled2, skipped2, _, err := b.CompileGox()
	if err != nil {
		t.Fatalf("second CompileGox failed: %v", err)
	}
	if compiled2 != 0 || skipped2 != checked {
		t.Fatalf("expected compiled=0 skipped=%d, got compiled=%d skipped=%d", checked, compiled2, skipped2)
	}
}

func TestExtractEmbeddedSDKSkipsUnchanged(t *testing.T) {
	dir := t.TempDir()
	copyExampleDir(t, filepath.Join(detectGoXRepoRoot(), "examples", "hello"), dir)

	b, err := NewBuilder(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.extractEmbeddedSDK(); err != nil {
		t.Fatalf("first extractEmbeddedSDK: %v", err)
	}

	stampPath := filepath.Join(b.WorkDir, "_sdk", ".sdk-stamp")
	stampData, err := os.ReadFile(stampPath)
	if err != nil || len(stampData) == 0 {
		t.Fatalf("expected non-empty .sdk-stamp, err=%v", err)
	}

	// Marker file inside _sdk/pkg should remain untouched when stamp matches,
	// proving extractEmbeddedSDK skipped walking/rewriting unchanged files.
	runtimeFile := filepath.Join(b.WorkDir, "_sdk", "pkg", "runtime", "runtime.go")
	if err := os.WriteFile(runtimeFile, []byte("// sentinel"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := b.extractEmbeddedSDK(); err != nil {
		t.Fatalf("second extractEmbeddedSDK: %v", err)
	}
	got, err := os.ReadFile(runtimeFile)
	if err != nil || string(got) != "// sentinel" {
		t.Fatalf("expected unchanged stamp to skip rewriting _sdk files, got %q (err=%v)", string(got), err)
	}

	// Removing .sdk-stamp forces re-extraction and restores the real file.
	if err := os.Remove(stampPath); err != nil {
		t.Fatal(err)
	}
	if err := b.extractEmbeddedSDK(); err != nil {
		t.Fatalf("third extractEmbeddedSDK: %v", err)
	}
	restored, err := os.ReadFile(runtimeFile)
	if err != nil || string(restored) == "// sentinel" {
		t.Fatalf("expected missing stamp to restore runtime.go, got %q (err=%v)", string(restored), err)
	}
}
