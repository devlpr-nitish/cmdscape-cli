package cmd

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/devlpr-nitish/cmdscape-cli/internal/api"
	"github.com/devlpr-nitish/cmdscape-cli/internal/config"
	"github.com/devlpr-nitish/cmdscape-cli/internal/store"
	"github.com/devlpr-nitish/cmdscape-cli/internal/syncer"
	"github.com/spf13/cobra"
)

var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Send queued terminal commands to Cmdscape",
	Args:  cobra.NoArgs,
	RunE:  runSync,
}

func init() {
	rootCmd.AddCommand(syncCmd)
}

func runSync(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if cfg.Token == "" {
		return errors.New("not logged in; run `cmdscape login` first")
	}

	st, err := store.Open()
	if err != nil {
		return err
	}
	defer st.Close()

	client := api.New(resolveAPIURL())
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	summary, err := syncer.Flush(ctx, st, client, cfg.Token, 100, 0)
	if err != nil {
		return fmt.Errorf("sync failed (%d stored, %d pending): %w", summary.Stored, summary.Remaining, err)
	}

	if summary.Stored+summary.Duplicates+summary.Rejected == 0 {
		fmt.Println("Nothing to sync.")
		return nil
	}

	fmt.Printf("Synced %d commands (%d duplicates, %d rejected). %d pending.\n",
		summary.Stored, summary.Duplicates, summary.Rejected, summary.Remaining)
	return nil
}
