package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/devlpr-nitish/cmdscape-cli/internal/api"
	"github.com/devlpr-nitish/cmdscape-cli/internal/config"
	"github.com/devlpr-nitish/cmdscape-cli/internal/store"
	"github.com/devlpr-nitish/cmdscape-cli/internal/syncer"
	"github.com/spf13/cobra"
)

var (
	syncWatch    bool
	syncInterval int
)

var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Send queued terminal commands to Cmdscape",
	Args:  cobra.NoArgs,
	RunE:  runSync,
}

func init() {
	syncCmd.Flags().BoolVar(&syncWatch, "watch", false, "run continuously and flush the queue in the background")
	syncCmd.Flags().IntVar(&syncInterval, "interval", 60, "seconds between sync attempts in watch mode")
	rootCmd.AddCommand(syncCmd)
}

func runSync(cmd *cobra.Command, args []string) error {
	if syncWatch {
		return runSyncWatch()
	}
	return runSyncOnce()
}

func runSyncOnce() error {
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

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	summary, err := flushQueue(ctx, cfg, st, 100, 0)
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

func runSyncWatch() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	interval := time.Duration(syncInterval) * time.Second
	if interval <= 0 {
		interval = 60 * time.Second
	}

	st, err := store.Open()
	if err != nil {
		return err
	}
	defer st.Close()

	for {
		flushQuietly(ctx, st)

		select {
		case <-ctx.Done():
			return nil
		case <-time.After(interval):
		}
	}
}

func flushQuietly(ctx context.Context, st *store.Store) {
	cfg, err := config.Load()
	if err != nil || cfg.Token == "" {
		return
	}

	runCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	summary, err := flushQueue(runCtx, cfg, st, 100, 0)
	if err != nil {
		debugf("background sync: %v", err)
		return
	}
	if summary.Stored+summary.Duplicates+summary.Rejected > 0 {
		debugf("background sync: stored=%d duplicates=%d rejected=%d remaining=%d",
			summary.Stored, summary.Duplicates, summary.Rejected, summary.Remaining)
	}
}

func flushQueue(ctx context.Context, cfg *config.Config, st *store.Store, batch, maxBatches int) (syncer.Summary, error) {
	client := api.New(resolveAPIURL())
	return syncer.Flush(ctx, st, client, cfg.Token, batch, maxBatches)
}
