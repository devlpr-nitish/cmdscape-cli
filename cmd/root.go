package cmd

import (
	"os"
	"strings"

	"github.com/devlpr-nitish/cmdscape-cli/internal/config"
	"github.com/spf13/cobra"
)

const Version = "0.1.0"

var apiURLFlag string

var rootCmd = &cobra.Command{
	Use:           "cmdscape",
	Short:         "Track your terminal activity with Cmdscape",
	Version:       Version,
	SilenceUsage:  true,
	SilenceErrors: true,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Stderr.WriteString("Error: " + err.Error() + "\n")
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&apiURLFlag, "api-url", "", "Cmdscape API base URL (default "+config.DefaultAPIURL+")")
}

func resolveAPIURL() string {
	if apiURLFlag != "" {
		return strings.TrimRight(apiURLFlag, "/")
	}
	if env := strings.TrimSpace(os.Getenv("CMDSCAPE_API_URL")); env != "" {
		return strings.TrimRight(env, "/")
	}
	if cfg, err := config.Load(); err == nil && cfg.APIURL != "" {
		return strings.TrimRight(cfg.APIURL, "/")
	}
	return config.DefaultAPIURL
}
