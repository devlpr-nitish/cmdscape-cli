package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/devlpr-nitish/cmdscape-cli/internal/api"
	"github.com/devlpr-nitish/cmdscape-cli/internal/config"
	"github.com/spf13/cobra"
)

var logoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Log out of Cmdscape and revoke this terminal's session",
	Args:  cobra.NoArgs,
	RunE:  runLogout,
}

func init() {
	rootCmd.AddCommand(logoutCmd)
}

func runLogout(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if cfg.Token == "" {
		fmt.Println("Not logged in.")
		return nil
	}

	baseURL := resolveAPIURL()
	client := api.New(baseURL)

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	logoutErr := client.Logout(ctx, cfg.Token)

	cfg.Token = ""
	cfg.User = nil
	cfg.Device = nil
	if err := config.Save(cfg); err != nil {
		return fmt.Errorf("failed to clear local session: %w", err)
	}

	if logoutErr != nil {
		fmt.Printf("Session cleared locally, but the server could not be reached. %v\n", logoutErr)
		return nil
	}

	fmt.Println("Logged out, thanks for using Cmdscape.")
	return nil
}
