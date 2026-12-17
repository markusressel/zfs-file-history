package configuration

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mitchellh/go-homedir"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// useEmptySearchPaths makes the search paths of InitConfig empty folders, so a test never reads the configuration of
// the developer from the working directory or the home folder.
func useEmptySearchPaths(t *testing.T) string {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Chdir(t.TempDir())
	// homedir caches the home folder of the first call.
	homedir.Reset()
	t.Cleanup(homedir.Reset)
	return home
}

func TestInitConfigAndDefaults(t *testing.T) {
	useEmptySearchPaths(t)
	viper.Reset()
	InitConfig("")

	assert.Equal(t, DiffModeExternal, DiffMode(viper.GetString("Diff.Mode")))
	assert.Equal(t, string(FileBrowserPermissionsFormatSymbolic), viper.GetString("FileBrowser.Permissions"))
	assert.Equal(t, string(FileBrowserOwnerFormatName), viper.GetString("FileBrowser.Owner"))
	assert.Equal(t, string(FileBrowserFilterOnDirectoryChangeClear), viper.GetString("FileBrowser.FilterOnDirectoryChange"))
	assert.Equal(t, "localhost", viper.GetString("Profiling.Host"))
	assert.Equal(t, 6060, viper.GetInt("Profiling.Port"))

	LoadConfig()
	assert.Equal(t, DiffModeExternal, CurrentConfig.Diff.Mode)
	assert.Equal(t, FileBrowserPermissionsFormatSymbolic, CurrentConfig.FileBrowser.Permissions)
	assert.Equal(t, FileBrowserOwnerFormatName, CurrentConfig.FileBrowser.Owner)
	assert.True(t, CurrentConfig.RestoreSession)
}

func TestInitConfigWithCustomFile(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "custom.yaml")
	configContent := `
restoreSession: false
diff:
  mode: internal
fileBrowser:
  permissions: octal
  owner: id
  filterOnDirectoryChange: clear
profiling:
  enabled: true
  host: 0.0.0.0
  port: 8080
`
	err := os.WriteFile(configPath, []byte(configContent), 0644)
	assert.NoError(t, err)

	viper.Reset()
	InitConfig(configPath)

	detectedPath, err := DetectAndReadConfigFile()
	assert.NoError(t, err)
	assert.Equal(t, configPath, detectedPath)
	assert.Equal(t, configPath, GetFilePath())

	LoadConfig()
	assert.Equal(t, DiffModeInternal, CurrentConfig.Diff.Mode)
	assert.Equal(t, FileBrowserPermissionsFormatOctal, CurrentConfig.FileBrowser.Permissions)
	assert.Equal(t, FileBrowserOwnerFormatID, CurrentConfig.FileBrowser.Owner)
	assert.Equal(t, FileBrowserFilterOnDirectoryChangeClear, CurrentConfig.FileBrowser.FilterOnDirectoryChange)
	assert.True(t, CurrentConfig.Profiling.Enabled)
	assert.Equal(t, "0.0.0.0", CurrentConfig.Profiling.Host)
	assert.Equal(t, 8080, CurrentConfig.Profiling.Port)
	assert.False(t, CurrentConfig.RestoreSession)
}

func TestDetectAndReadConfigFile_NoneFoundWhileSearching(t *testing.T) {
	useEmptySearchPaths(t)
	viper.Reset()
	InitConfig("")

	path, err := DetectAndReadConfigFile()
	assert.NoError(t, err, "without a config file, the defaults are used")
	assert.Empty(t, path)
}

func TestDetectAndReadConfigFile_FoundWhileSearching(t *testing.T) {
	home := useEmptySearchPaths(t)
	configPath := filepath.Join(home, ".config", "zfs-file-history.yaml")
	require.NoError(t, os.MkdirAll(filepath.Dir(configPath), 0755))
	require.NoError(t, os.WriteFile(configPath, []byte("restoreSession: false\n"), 0644))
	viper.Reset()
	InitConfig("")

	path, err := DetectAndReadConfigFile()
	require.NoError(t, err)
	assert.Equal(t, configPath, path)
	LoadConfig()
	assert.False(t, CurrentConfig.RestoreSession)
}

// Regression: a config file that could not be parsed was ignored, and the application started with the defaults.
func TestDetectAndReadConfigFile_BrokenYaml(t *testing.T) {
	for _, given := range []bool{true, false} {
		t.Run(map[bool]string{true: "given", false: "searched"}[given], func(t *testing.T) {
			home := useEmptySearchPaths(t)
			configPath := filepath.Join(home, "zfs-file-history.yaml")
			require.NoError(t, os.WriteFile(configPath, []byte("diff:\n  mode: [internal\n"), 0644))
			viper.Reset()
			if given {
				InitConfig(configPath)
			} else {
				InitConfig("")
			}

			_, err := DetectAndReadConfigFile()
			assert.Error(t, err)
		})
	}
}

// Regression: a config file given with --config that does not exist was ignored, and the defaults were used.
func TestDetectAndReadConfigFile_GivenFileMissing(t *testing.T) {
	home := useEmptySearchPaths(t)
	viper.Reset()
	InitConfig(filepath.Join(home, "missing.yaml"))

	_, err := DetectAndReadConfigFile()
	assert.Error(t, err)
}

func TestFileBrowserConfig_KeepsFilterOnDirectoryChange(t *testing.T) {
	cfgKeep := FileBrowserConfig{
		FilterOnDirectoryChange: FileBrowserFilterOnDirectoryChangeKeep,
	}
	assert.True(t, cfgKeep.KeepsFilterOnDirectoryChange())

	cfgEmpty := FileBrowserConfig{}
	assert.False(t, cfgEmpty.KeepsFilterOnDirectoryChange(), "clear is the default")

	cfgClear := FileBrowserConfig{
		FilterOnDirectoryChange: FileBrowserFilterOnDirectoryChangeClear,
	}
	assert.False(t, cfgClear.KeepsFilterOnDirectoryChange())
}
