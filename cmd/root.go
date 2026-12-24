// Copyright © 2017 Teppei Fukuda
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
// THE SOFTWARE.

package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/knqyf263/pet/config"
	"github.com/knqyf263/pet/path"
	"github.com/spf13/cobra"
)

var (
	configFile string
	version    = "dev"
)

// RootCmd represents the base command when called without any subcommands.
// Running `pet` directly launches the Yazi-style interactive TUI.
// Passing positional arguments (e.g. `pet pio run` or `p docker`) opens the TUI pre-filtered.
var RootCmd = &cobra.Command{
	Use:           "pet [query...]",
	Short:         "Simple command-line snippet manager.",
	Long:          `pet - Simple command-line snippet manager. Run without subcommands to launch the interactive TUI, or pass a query (e.g. 'pet docker ps') to filter immediately.`,
	Args:          cobra.ArbitraryArgs,
	SilenceErrors: true,
	SilenceUsage:  true,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		if shouldSkipInitConfig(cmd) {
			return nil
		}
		return initConfig()
	},
	RunE: runTUI,
}

// Execute adds all child commands to the root command sets flags appropriately.
func Execute() {
	if err := RootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	RootCmd.AddCommand(versionCmd)

	RootCmd.PersistentFlags().StringVar(&configFile, "config", "", "config file (default is $HOME/.config/pet/config.toml)")
	RootCmd.PersistentFlags().BoolVarP(&config.Flag.Debug, "debug", "", false, "debug mode")
	RootCmd.PersistentFlags().StringVar(&tuiCmdFile, "cmd-file", "", "write selected command to `file` instead of executing in a subshell (used by 'pet init' wrapper)")

	// Root-level flags forwarded when launching TUI directly via `pet` or `p`
	RootCmd.Flags().StringVarP(&config.Flag.Query, "query", "q", "", "Initial search query")
	RootCmd.Flags().StringVarP(&config.Flag.FilterTag, "tag", "t", "", "Initial tag filter")
	RootCmd.Flags().BoolVarP(&config.Flag.Silent, "silent", "s", false, "Suppress command header before executing")
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version number",
	Long:  `Print the version number`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("pet version %s\n", version)
	},
}

// shouldSkipInitConfig returns true for pure/read-only commands that do not
// require loading or creating config.toml (so they work in read-only environments).
func shouldSkipInitConfig(cmd *cobra.Command) bool {
	if cmd == nil {
		return false
	}
	switch cmd.Name() {
	case "version", "init", "help", "completion", "__complete", "__completeNoDesc":
		return true
	}
	for p := cmd.Parent(); p != nil; p = p.Parent() {
		if p.Name() == "completion" {
			return true
		}
	}
	return false
}

// initConfig reads in config file and ENV variables if set.
func initConfig() error {
	cfgPath := configFile
	if cfgPath == "" {
		dir, err := config.GetDefaultConfigDir()
		if err != nil {
			return err
		}
		cfgPath = filepath.Join(dir, "config.toml")
	}

	absPath, err := path.NewAbsolutePath(cfgPath)
	if err != nil {
		return err
	}

	return config.Conf.Load(absPath)
}
