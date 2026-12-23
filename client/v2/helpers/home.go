package helpers

import (
	"os"
	"path/filepath"
	"strings"
)

// EnvPrefix is the prefix for environment variables that are used by the CLI.
// It should match the one used for viper in the CLI.
var EnvPrefix = ""

// GetNodeHomeDirectory resolves --home or the CLI home environment variable,
// then falls back to the named directory under the user's home.
func GetNodeHomeDirectory(name string) (string, error) {
	return GetNodeHomeDirectoryWithFallback(name, nil)
}

// GetNodeHomeDirectoryWithFallback checks explicit home overrides first. If none
// are set, it calls fallback when provided. An empty fallback path selects the
// named directory under the user's home.
func GetNodeHomeDirectoryWithFallback(name string, fallback func() (string, error)) (string, error) {
	// get the home directory from the flag
	args := os.Args
	for i := 0; i < len(args); i++ {
		if args[i] == "--home" && i+1 < len(args) {
			return filepath.Clean(args[i+1]), nil
		} else if strings.HasPrefix(args[i], "--home=") {
			return filepath.Clean(args[i][7:]), nil
		}
	}

	// get the home directory from the environment variable
	// to not clash with the $HOME system variable, when no prefix is set
	// we check the NODE_HOME environment variable
	homeDir, envHome := "", "HOME"
	if len(EnvPrefix) > 0 {
		homeDir = os.Getenv(EnvPrefix + "_" + envHome)
	} else {
		homeDir = os.Getenv("NODE_" + envHome)
	}
	if homeDir != "" {
		return filepath.Clean(homeDir), nil
	}

	if fallback != nil {
		path, err := fallback()
		if err != nil || path != "" {
			return path, err
		}
	}

	// get user home directory
	userHomeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(userHomeDir, name), nil
}
