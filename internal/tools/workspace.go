// Package tools implements the small set of filesystem and shell tools the
// agent loop can offer to the model, all confined to a workspace root.
package tools

import (
	"fmt"
	"path/filepath"
	"strings"
)

// resolvePath turns a model-supplied path (relative or absolute) into an
// absolute path inside root, rejecting anything that would escape it via
// ".." or an absolute path elsewhere.
func resolvePath(root, path string) (string, error) {
	if filepath.IsAbs(path) {
		return "", fmt.Errorf("absolute paths are not allowed: %q", path)
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return "", fmt.Errorf("resolving workspace root: %w", err)
	}
	joined := filepath.Join(absRoot, path)
	cleaned := filepath.Clean(joined)

	if cleaned != absRoot && !strings.HasPrefix(cleaned, absRoot+string(filepath.Separator)) {
		return "", fmt.Errorf("path %q escapes workspace root", path)
	}
	return cleaned, nil
}
