package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/setup"
)

// SEERCAT-CUSTOM(config-path): an existing config next to the launch entrypoint
// takes precedence over /app/data and the panel's working directory. Leave the
// upstream first-install and container search paths intact when there is none.
func useAdjacentConfig(executable string) error {
	if strings.TrimSpace(os.Getenv("CONFIG_FILE")) != "" || strings.TrimSpace(os.Getenv("DATA_DIR")) != "" {
		return nil
	}
	dir := filepath.Dir(executable)
	path := filepath.Join(dir, setup.ConfigFileName)
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		info, err = os.Stat(path)
		if err != nil {
			return err
		}
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s is not a regular file", path)
	}
	if err := os.Setenv("DATA_DIR", dir); err != nil {
		return err
	}
	return os.Setenv("CONFIG_FILE", path)
}
