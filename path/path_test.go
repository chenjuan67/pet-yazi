package path

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExpandPathWithEmptyInputErrors(t *testing.T) {
	test_path := ""

	_, err := expandPath(test_path)
	if err == nil {
		t.Error("Expected error, but got nil")
	}
}

func TestExpandPathRelativeUsesCwdNotHome(t *testing.T) {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}

	cases := []string{
		"./config.toml",
		"foo/bar.toml",
		"single",
	}
	for _, tc := range cases {
		got, err := expandPath(tc)
		if err != nil {
			t.Fatalf("expandPath(%q) unexpected error: %v", tc, err)
		}
		want := filepath.Join(cwd, tc)
		if got != want {
			t.Errorf("expandPath(%q) = %q, want %q", tc, got, want)
		}
	}
}

func TestAbsolutePathSetPropagatesError(t *testing.T) {
	p, err := NewAbsolutePath("/tmp/example")
	if err != nil {
		t.Fatalf("NewAbsolutePath: %v", err)
	}
	if err := p.Set(""); err == nil {
		t.Fatal("expected Set(\"\") to return error, got nil")
	}
	if p.Get() != "/tmp/example" {
		t.Errorf("expected path to remain unchanged, got %q", p.Get())
	}
}

func TestWriteFileAtomic(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "snippet.toml")
	if err := WriteFileAtomic(target, []byte("first"), 0o600); err != nil {
		t.Fatalf("WriteFileAtomic first: %v", err)
	}
	if err := WriteFileAtomic(target, []byte("second"), 0o600); err != nil {
		t.Fatalf("WriteFileAtomic second: %v", err)
	}
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if string(got) != "second" {
		t.Fatalf("got %q, want %q", string(got), "second")
	}
	info, err := os.Stat(target)
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("perm = %o, want 0600", info.Mode().Perm())
	}
}
