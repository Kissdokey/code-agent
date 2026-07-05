package toolutil

import (
	"fmt"
	"path/filepath"
	"strings"
)

// Resolve maps a user path to an absolute path inside workspace.
func Resolve(workspace, userPath string) (string, error) {
	ws, err := filepath.Abs(workspace)
	if err != nil {
		return "", fmt.Errorf("workspace: %w", err)
	}
	ws = filepath.Clean(ws)

	p := strings.TrimSpace(userPath)
	if p == "" || p == "." {
		return ws, nil
	}

	var abs string
	if filepath.IsAbs(p) {
		abs = filepath.Clean(p)
	} else {
		abs = filepath.Clean(filepath.Join(ws, p))
	}

	if err := validateInside(ws, abs); err != nil {
		return "", err
	}
	return abs, nil
}

func validateInside(workspace, abs string) error {
	rel, err := filepath.Rel(workspace, abs)
	if err != nil {
		return fmt.Errorf("path outside workspace: %s", abs)
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("path escapes workspace: %s", abs)
	}
	return nil
}

// TruncateBytes truncates s to max bytes with a suffix marker.
func TruncateBytes(s string, max int) string {
	if len(s) <= max {
		return s
	}
	if max <= len("[truncated]") {
		return s[:max]
	}
	return s[:max-len("[truncated]")] + "[truncated]"
}
