package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/setup"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/require"
)

// SEERCAT-CUSTOM(config-path): exercise both lightweight supervisor reads and
// full worker bootstrap with a conflicting config in the working directory.
func TestAdjacentConfig(t *testing.T) {
	for _, key := range []string{"DATA_DIR", "CONFIG_FILE", "SERVER_HOST", "SERVER_PORT", "SKIP_SETUP", "SERVER_SHUTDOWN_TIMEOUT_SECONDS", "SERVER_SHUTDOWN_DRAIN_SECONDS"} {
		t.Setenv(key, "")
	}
	dir := t.TempDir()
	exe := filepath.Join(dir, "sub2api")
	path := filepath.Join(dir, "config.yaml")
	t.Chdir(t.TempDir())
	require.NoError(t, os.WriteFile("config.yaml", []byte("server:\n  port: 8001\n"), 0600))

	t.Run("no adjacent file keeps upstream fallback", func(t *testing.T) {
		require.NoError(t, useAdjacentConfig(exe))
		require.Empty(t, os.Getenv("CONFIG_FILE"))
		require.Empty(t, os.Getenv("DATA_DIR"))
	})
	require.NoError(t, os.WriteFile(path, []byte("server:\n  host: 127.0.0.1\n  port: 9987\n  shutdown_timeout_seconds: 60\n"), 0600))
	t.Run("explicit options win", func(t *testing.T) {
		override := t.TempDir()
		t.Setenv("DATA_DIR", override)
		require.NoError(t, useAdjacentConfig(exe))
		require.Equal(t, override, os.Getenv("DATA_DIR"))
		require.Empty(t, os.Getenv("CONFIG_FILE"))
		t.Setenv("DATA_DIR", "")
		file := filepath.Join(override, "custom.yaml")
		t.Setenv("CONFIG_FILE", file)
		require.NoError(t, useAdjacentConfig(exe))
		require.Equal(t, file, os.Getenv("CONFIG_FILE"))
		require.Empty(t, os.Getenv("DATA_DIR"))
		t.Setenv("DATA_DIR", t.TempDir())
		require.NoError(t, os.WriteFile(file, []byte("server:\n  port: 9001\n"), 0600))
		require.False(t, setup.NeedsSetup())
		require.Equal(t, setup.GetDataDir(), os.Getenv("DATA_DIR"))
		require.Equal(t, "0.0.0.0:9001", config.GetServerAddress())
	})
	t.Run("setup supervisor worker and reload agree", func(t *testing.T) {
		viper.Reset()
		t.Cleanup(viper.Reset)
		t.Setenv("DATA_DIR", "")
		t.Setenv("CONFIG_FILE", "")
		require.NoError(t, useAdjacentConfig(exe))
		require.Equal(t, path, os.Getenv("CONFIG_FILE"))
		require.Equal(t, path, setup.GetConfigFilePath())
		require.False(t, setup.NeedsSetup())
		require.Equal(t, "127.0.0.1:9987", config.GetServerAddress())
		require.Equal(t, 75*time.Second, config.GetServerShutdownHardTimeout())
		cfg, err := config.LoadForBootstrap()
		require.NoError(t, err)
		require.Equal(t, 9987, cfg.Server.Port)
		require.NoError(t, os.WriteFile(path, []byte("server:\n  host: 127.0.0.1\n  port: 9988\n"), 0600))
		require.NoError(t, useAdjacentConfig(filepath.Join(t.TempDir(), "sub2api")))
		require.Equal(t, "127.0.0.1:9988", config.GetServerAddress())
	})
	t.Run("invalid adjacent path cannot switch databases", func(t *testing.T) {
		require.NoError(t, os.Remove(path))
		require.NoError(t, os.Mkdir(path, 0700))
		require.Error(t, useAdjacentConfig(exe))
		require.NoError(t, os.Remove(path))
		require.NoError(t, os.Symlink(filepath.Join(dir, "missing.yaml"), path))
		require.Error(t, useAdjacentConfig(exe))
	})
}
