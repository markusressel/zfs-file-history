package logging

import (
	"os"
	"path/filepath"
	"testing"
	"zfs-file-history/internal/testutil"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// useLogFile makes the log a file in a temporary folder and returns its path.
func useLogFile(t *testing.T) string {
	root := t.TempDir()
	path := filepath.Join(root, LoggingFileName)
	testutil.Replace(t, &logRootPath, root)
	testutil.Replace(t, &logFilePath, path)
	return path
}

// Regression: --verbose did nothing, Debug messages were always written to the log.
func TestDebug_OnlyWrittenWhenEnabled(t *testing.T) {
	path := useLogFile(t)
	testutil.Replace(t, &debugEnabled, false)

	Debug("hidden %d", 1)
	_, err := os.Stat(path)
	assert.ErrorIs(t, err, os.ErrNotExist, "nothing is written without --verbose")

	testutil.Replace(t, &debugEnabled, true)
	Debug("shown %d", 2)
	content, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Contains(t, string(content), "shown 2")
	assert.NotContains(t, string(content), "hidden 1")
}

func TestInfo_AlwaysWritten(t *testing.T) {
	path := useLogFile(t)
	testutil.Replace(t, &debugEnabled, false)

	Info("info %d", 3)
	content, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Contains(t, string(content), "info 3")
}
