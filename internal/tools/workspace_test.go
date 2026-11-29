package tools

import (
	"strings"
	"testing"
)

func TestResolvePath(t *testing.T) {
	root := t.TempDir()

	ok, err := resolvePath(root, "sub/file.txt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasPrefix(ok, root) {
		t.Errorf("resolved %q outside root %q", ok, root)
	}

	if _, err := resolvePath(root, "../escape.txt"); err == nil {
		t.Error("expected error for path escaping root")
	}
	if _, err := resolvePath(root, "/etc/passwd"); err == nil {
		t.Error("expected error for absolute path outside root")
	}
}
