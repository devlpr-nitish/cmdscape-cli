package cmd

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/devlpr-nitish/cmdscape-cli/internal/api"
	"github.com/devlpr-nitish/cmdscape-cli/internal/capture"
	"github.com/devlpr-nitish/cmdscape-cli/internal/config"
	"github.com/devlpr-nitish/cmdscape-cli/internal/privacy"
	"github.com/devlpr-nitish/cmdscape-cli/internal/shell"
	"github.com/devlpr-nitish/cmdscape-cli/internal/store"
	"github.com/devlpr-nitish/cmdscape-cli/internal/syncer"
	"github.com/spf13/cobra"
)

var (
	recordExitCode   int
	recordShell      string
	recordExecutedAt string
)

var recordCmd = &cobra.Command{
	Use:    "record [--exit-code N] [--shell TYPE] -- <command>",
	Short:  "Record an executed command (used by shell integration)",
	Hidden: true,
	Args:   cobra.ArbitraryArgs,
	RunE:   runRecord,
}

func init() {
	recordCmd.Flags().IntVar(&recordExitCode, "exit-code", 0, "exit code of the executed command")
	recordCmd.Flags().StringVar(&recordShell, "shell", "", "shell type (zsh, bash, fish)")
	recordCmd.Flags().StringVar(&recordExecutedAt, "executed-at", "", "execution time in RFC3339 (defaults to now)")
	rootCmd.AddCommand(recordCmd)
}

func runRecord(cmd *cobra.Command, args []string) error {
	text := strings.TrimSpace(strings.Join(args, " "))
	if text == "" {
		return nil
	}

	cfg, err := config.Load()
	if err != nil || cfg.Token == "" {
		return nil
	}

	name, subcommand := capture.Parse(text)
	if name == "" {
		return nil
	}

	commandText := text
	if privacy.ContainsSensitive(commandText) {
		commandText = ""
	}

	shellType := recordShell
	if shellType == "" {
		shellType = shell.ShellType()
	}

	executedAt := time.Now()
	if recordExecutedAt != "" {
		if parsed, err := time.Parse(time.RFC3339, recordExecutedAt); err == nil {
			executedAt = parsed
		}
	}

	st, err := store.Open()
	if err != nil {
		debugf("open queue: %v", err)
		return nil
	}
	defer st.Close()

	err = st.Enqueue(store.PendingCommand{
		EventID:     capture.NewEventID(),
		CommandName: name,
		Subcommand:  subcommand,
		CommandText: commandText,
		ExitCode:    recordExitCode,
		ShellType:   shellType,
		ExecutedAt:  executedAt,
	})
	if err != nil {
		debugf("enqueue command: %v", err)
		return nil
	}

	client := api.New(resolveAPIURL())
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if _, err := syncer.Flush(ctx, st, client, cfg.Token, 50, 1); err != nil {
		debugf("immediate sync: %v", err)
	}
	return nil
}

func debugf(format string, args ...any) {
	if os.Getenv("CMDSCAPE_DEBUG") != "" {
		fmt.Fprintf(os.Stderr, "cmdscape: "+format+"\n", args...)
	}
}
