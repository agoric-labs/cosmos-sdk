// Package simapphome locates the shared SimApp home for tests in the SDK checkout.
package simapphome

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// InTest returns and creates build/.simapp in the SDK checkout during go test.
// Outside a test or an SDK checkout, it returns an empty path.
func InTest() (string, error) {
	if !testing.Testing() {
		return "", nil
	}

	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		mod, err := os.ReadFile(filepath.Join(dir, "go.mod"))
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		for line := range strings.Lines(string(mod)) {
			if strings.TrimSpace(line) == "module github.com/cosmos/cosmos-sdk" {
				home := filepath.Join(dir, "build", ".simapp")
				return home, os.MkdirAll(home, 0o700)
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", nil
		}
		dir = parent
	}
}
