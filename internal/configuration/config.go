package configuration

import (
	"errors"
	"fmt"
	"os"
	path2 "path"
	"zfs-file-history/internal/logging"

	"github.com/mitchellh/go-homedir"
	"github.com/spf13/viper"
)

type Configuration struct {
	Diff        DiffConfig        `json:"diff"`
	FileBrowser FileBrowserConfig `json:"fileBrowser"`
	Profiling   ProfilingConfig   `json:"profiling"`
	// RestoreSession restores the last session (folder, page, focus and dataset) when started in the same directory
	// again without a path, see ui.Start
	RestoreSession bool `json:"restoreSession"`
}

var CurrentConfig Configuration

// configFileGiven is whether InitConfig got the path of a config file (--config) instead of searching for one: a
// given file must exist, a searched one may be missing.
var configFileGiven bool

// InitConfig reads in config file and ENV variables if set.
func InitConfig(cfgFile string) {
	viper.SetConfigName("zfs-file-history")

	configFileGiven = cfgFile != ""
	if configFileGiven {
		// Use config file from the flag.
		viper.SetConfigFile(cfgFile)
	} else {
		// Find home directory.
		home, err := homedir.Dir()
		if err != nil {
			logging.Error("Path Error: Couldn't detect home directory: %v", err)
			os.Exit(1)
		}

		viper.AddConfigPath(".")
		viper.AddConfigPath(home)
		viper.AddConfigPath(path2.Join(home, ".config"))
		viper.AddConfigPath(path2.Join(home, ".config", "zfs-file-history"))
		viper.AddConfigPath("/etc/zfs-file-history/")
	}

	viper.AutomaticEnv() // read in environment variables that match

	setDefaultValues()
}

func setDefaultValues() {
	viper.SetDefault("Diff", DiffConfig{
		Mode:     DiffModeExternal,
		External: nil,
	})
	viper.SetDefault("Diff.Mode", DiffModeExternal)
	viper.SetDefault("Diff.External", nil)
	//viper.SetDefault("Diff.External.Path", "")
	//viper.SetDefault("Diff.External.Args", []string{})
	//viper.SetDefault("Diff.External.WrapInPager", false)

	viper.SetDefault("FileBrowser", FileBrowserConfig{
		Permissions:             FileBrowserPermissionsFormatSymbolic,
		Owner:                   FileBrowserOwnerFormatName,
		FilterOnDirectoryChange: FileBrowserFilterOnDirectoryChangeClear,
	})
	viper.SetDefault("FileBrowser.Permissions", FileBrowserPermissionsFormatSymbolic)
	viper.SetDefault("FileBrowser.Owner", FileBrowserOwnerFormatName)
	viper.SetDefault("FileBrowser.FilterOnDirectoryChange", FileBrowserFilterOnDirectoryChangeClear)

	viper.SetDefault("RestoreSession", true)

	viper.SetDefault("Profiling", ProfilingConfig{
		Enabled: false,
		Host:    "localhost",
		Port:    6060,
	})
	viper.SetDefault("Profiling.Host", "localhost")
	viper.SetDefault("Profiling.Port", 6060)
}

// DetectAndReadConfigFile reads the config file given with --config, or the first one found in the search paths of
// InitConfig, and returns its path. Finding none while searching is no error (the defaults are used), but a given file
// that is missing or a file that cannot be parsed is: starting with the defaults instead would hide the mistake.
func DetectAndReadConfigFile() (string, error) {
	err := readInConfig()
	if err != nil {
		var notFound viper.ConfigFileNotFoundError
		if configFileGiven || !errors.As(err, &notFound) {
			return viper.ConfigFileUsed(), fmt.Errorf("couldn't read the configuration file: %w", err)
		}
	}
	return viper.ConfigFileUsed(), nil
}

// readInConfig reads and parses the config file
func readInConfig() error {
	return viper.ReadInConfig()
}

// GetFilePath this is only populated _after_ readInConfig()
func GetFilePath() string {
	return viper.ConfigFileUsed()
}

func LoadConfig() {
	// load default configuration values
	err := viper.Unmarshal(&CurrentConfig)
	if err != nil {
		logging.Fatal("unable to decode into struct, %v", err)
	}
}
