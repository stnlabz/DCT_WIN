package main

import (
	"crypto/sha256"
	"os"
	"path/filepath"
	"testing"
)

func TestArchiveKind(t *testing.T) {
	tests := map[string]string{
		"app.zip":     "zip",
		"app.tar.gz":  "gzip",
		"app.tar.bz2": "bz2",
		"app.bin":     "artifact",
	}

	for in, want := range tests {
		if got := archiveKind(in); got != want {
			t.Fatalf("archiveKind(%q)=%q want %q", in, got, want)
		}
	}
}

func TestHashFileSHA256(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.txt")

	if err := os.WriteFile(path, []byte("abc"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := hashFile(path, sha256.New())
	if err != nil {
		t.Fatal(err)
	}

	want := "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
	if got != want {
		t.Fatalf("got %s want %s", got, want)
	}
}

func TestMoveDirFallbackShape(t *testing.T) {
	src := filepath.Join(t.TempDir(), "src")
	dst := filepath.Join(t.TempDir(), "dst")

	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "hello.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := moveDir(src, dst); err != nil {
		t.Fatal(err)
	}

	if exists(src) {
		t.Fatal("source still exists")
	}
	if _, err := os.Stat(filepath.Join(dst, "hello.txt")); err != nil {
		t.Fatal(err)
	}
}
