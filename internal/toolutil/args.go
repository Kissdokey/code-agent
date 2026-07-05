package toolutil

import (
	"encoding/json"
	"fmt"
	"strings"
)

// ParseArgs unmarshals tool arguments JSON into dest.
func ParseArgs(argsJSON string, dest any) error {
	if strings.TrimSpace(argsJSON) == "" {
		return fmt.Errorf("missing arguments")
	}
	if err := json.Unmarshal([]byte(argsJSON), dest); err != nil {
		return fmt.Errorf("invalid arguments JSON: %w", err)
	}
	return nil
}
