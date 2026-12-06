package cmd

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/devlpr-nitish/cmdscape-cli/internal/api"
	"github.com/devlpr-nitish/cmdscape-cli/internal/config"
	"github.com/devlpr-nitish/cmdscape-cli/internal/prompt"
	"github.com/devlpr-nitish/cmdscape-cli/internal/service"
	"github.com/devlpr-nitish/cmdscape-cli/internal/shell"
	"github.com/spf13/cobra"
)

var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "Log in to Cmdscape from this terminal",
	Args:  cobra.NoArgs,
	RunE:  runLogin,
}

func init() {
	rootCmd.AddCommand(loginCmd)
}

func runLogin(cmd *cobra.Command, args []string) error {
	baseURL := resolveAPIURL()
	client := api.New(baseURL)
	p := prompt.New()

	identifier, err := p.Line("Email or username: ")
	if err != nil {
		return fmt.Errorf("read identifier: %w", err)
	}
	if identifier == "" {
		return errors.New("email or username is required")
	}

	password, err := p.Secret("Password: ")
	if err != nil {
		return fmt.Errorf("read password: %w", err)
	}
	if password == "" {
		return errors.New("password is required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	data, err := client.Login(ctx, identifier, password, shell.DeviceName(), shell.ShellType())
	if err != nil {
		return err
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	cfg.APIURL = baseURL
	cfg.Token = data.Token
	cfg.User = &config.User{
		ID:       data.User.ID,
		Username: data.User.Username,
		Email:    data.User.Email,
	}
	cfg.Device = &config.Device{
		ID:         data.Device.ID,
		DeviceName: data.Device.DeviceName,
		ShellType:  data.Device.ShellType,
	}

	if err := config.Save(cfg); err != nil {
		return fmt.Errorf("login succeeded but failed to save session: %w", err)
	}

	fmt.Printf("Logged in as @%s (device: %s, shell: %s)\n",
		data.User.Username, data.Device.DeviceName, data.Device.ShellType)

	setupAutomaticSync()

	return nil
}

// setupAutomaticSync installs the shell hook that records commands and the
// background agent that drains the offline queue. Failures are non-fatal: the
// user is still logged in and can sync manually.
func setupAutomaticSync() {
	shellName := shell.ShellType()
	if rcPath, added, err := installIntegration(shellName); err != nil {
		debugf("install shell integration: %v", err)
	} else if added {
		fmt.Printf("Enabled command capture in %s. Restart your shell or run `source %s`.\n", rcPath, rcPath)
	}

	if err := service.Install(); err != nil {
		debugf("install background sync agent: %v", err)
	} else {
		fmt.Println("Background sync agent installed; queued commands will upload automatically.")
	}
}
