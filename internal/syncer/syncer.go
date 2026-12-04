package syncer

import (
	"context"

	"github.com/devlpr-nitish/cmdscape-cli/internal/api"
	"github.com/devlpr-nitish/cmdscape-cli/internal/store"
)

type Summary struct {
	Stored     int
	Duplicates int
	Rejected   int
	Batches    int
	Remaining  int
}

func Flush(ctx context.Context, st *store.Store, client *api.Client, token string, batch, maxBatches int) (Summary, error) {
	var summary Summary
	if batch <= 0 {
		batch = 100
	}

	for {
		if maxBatches > 0 && summary.Batches >= maxBatches {
			break
		}

		pending, err := st.Pending(batch)
		if err != nil {
			return summary, err
		}
		if len(pending) == 0 {
			break
		}

		inputs := make([]api.CommandInput, 0, len(pending))
		for _, p := range pending {
			inputs = append(inputs, api.CommandInput{
				EventID:     p.EventID,
				CommandName: p.CommandName,
				Subcommand:  p.Subcommand,
				CommandText: p.CommandText,
				ExitCode:    p.ExitCode,
				ShellType:   p.ShellType,
				ExecutedAt:  p.ExecutedAt,
			})
		}

		result, err := client.IngestCommands(ctx, token, inputs)
		if err != nil {
			ids := make([]string, len(pending))
			for i, p := range pending {
				ids[i] = p.EventID
			}
			_ = st.MarkAttempts(ids)
			return summary, err
		}

		terminal := make([]string, 0, len(result.Results))
		for _, item := range result.Results {
			terminal = append(terminal, item.EventID)
			switch item.Status {
			case "stored":
				summary.Stored++
			case "duplicate":
				summary.Duplicates++
			case "rejected":
				summary.Rejected++
			}
		}

		if len(terminal) == 0 {
			break
		}
		if err := st.Delete(terminal); err != nil {
			return summary, err
		}

		summary.Batches++
		if len(pending) < batch {
			break
		}
	}

	if remaining, err := st.Count(); err == nil {
		summary.Remaining = remaining
	}
	return summary, nil
}
