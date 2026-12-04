package api

import (
	"context"
	"time"
)

type CommandInput struct {
	EventID     string    `json:"event_id"`
	CommandName string    `json:"command_name"`
	Subcommand  string    `json:"subcommand,omitempty"`
	CommandText string    `json:"command_text,omitempty"`
	ExitCode    int       `json:"exit_code"`
	ShellType   string    `json:"shell_type"`
	ExecutedAt  time.Time `json:"executed_at"`
}

type IngestItemResult struct {
	EventID string `json:"event_id"`
	Status  string `json:"status"`
	Reason  string `json:"reason,omitempty"`
}

type IngestResult struct {
	Received   int                `json:"received"`
	Stored     int                `json:"stored"`
	Duplicates int                `json:"duplicates"`
	Rejected   int                `json:"rejected"`
	Results    []IngestItemResult `json:"results"`
}

type ingestRequest struct {
	Commands []CommandInput `json:"commands"`
}

func (c *Client) IngestCommands(ctx context.Context, token string, commands []CommandInput) (*IngestResult, error) {
	var out IngestResult
	if err := c.do(ctx, "POST", "/api/v1/commands", token, ingestRequest{Commands: commands}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
