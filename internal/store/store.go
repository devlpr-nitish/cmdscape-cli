package store

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/devlpr-nitish/cmdscape-cli/internal/config"
	_ "modernc.org/sqlite"
)

type PendingCommand struct {
	EventID     string
	CommandName string
	Subcommand  string
	CommandText string
	ExitCode    int
	ShellType   string
	ExecutedAt  time.Time
	CreatedAt   time.Time
	Attempts    int
}

type Store struct {
	db *sql.DB
}

func Open() (*Store, error) {
	dir, err := config.Dir()
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}

	path := filepath.Join(dir, "queue.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open queue: %w", err)
	}
	db.SetMaxOpenConns(1)

	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) migrate() error {
	pragmas := []string{
		"PRAGMA journal_mode=WAL",
		"PRAGMA busy_timeout=5000",
	}
	for _, pragma := range pragmas {
		if _, err := s.db.Exec(pragma); err != nil {
			return fmt.Errorf("configure queue: %w", err)
		}
	}

	_, err := s.db.Exec(`CREATE TABLE IF NOT EXISTS pending_commands (
		event_id TEXT PRIMARY KEY,
		command_name TEXT NOT NULL,
		subcommand TEXT NOT NULL DEFAULT '',
		command_text TEXT NOT NULL DEFAULT '',
		exit_code INTEGER NOT NULL,
		shell_type TEXT NOT NULL,
		executed_at TEXT NOT NULL,
		created_at TEXT NOT NULL,
		attempts INTEGER NOT NULL DEFAULT 0
	)`)
	if err != nil {
		return fmt.Errorf("migrate queue: %w", err)
	}
	return nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) Enqueue(c PendingCommand) error {
	if c.CreatedAt.IsZero() {
		c.CreatedAt = time.Now()
	}
	_, err := s.db.Exec(`INSERT OR IGNORE INTO pending_commands
		(event_id, command_name, subcommand, command_text, exit_code, shell_type, executed_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		c.EventID,
		c.CommandName,
		c.Subcommand,
		c.CommandText,
		c.ExitCode,
		c.ShellType,
		c.ExecutedAt.UTC().Format(time.RFC3339Nano),
		c.CreatedAt.UTC().Format(time.RFC3339Nano),
	)
	if err != nil {
		return fmt.Errorf("enqueue command: %w", err)
	}
	return nil
}

func (s *Store) Pending(limit int) ([]PendingCommand, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := s.db.Query(`SELECT event_id, command_name, subcommand, command_text,
		exit_code, shell_type, executed_at, created_at, attempts
		FROM pending_commands ORDER BY created_at ASC LIMIT ?`, limit)
	if err != nil {
		return nil, fmt.Errorf("read queue: %w", err)
	}
	defer rows.Close()

	var out []PendingCommand
	for rows.Next() {
		var c PendingCommand
		var executedAt, createdAt string
		if err := rows.Scan(
			&c.EventID, &c.CommandName, &c.Subcommand, &c.CommandText,
			&c.ExitCode, &c.ShellType, &executedAt, &createdAt, &c.Attempts,
		); err != nil {
			return nil, fmt.Errorf("scan queue: %w", err)
		}
		c.ExecutedAt, _ = time.Parse(time.RFC3339Nano, executedAt)
		c.CreatedAt, _ = time.Parse(time.RFC3339Nano, createdAt)
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) Delete(eventIDs []string) error {
	if len(eventIDs) == 0 {
		return nil
	}
	placeholders := make([]string, len(eventIDs))
	args := make([]any, len(eventIDs))
	for i, id := range eventIDs {
		placeholders[i] = "?"
		args[i] = id
	}
	query := "DELETE FROM pending_commands WHERE event_id IN (" + strings.Join(placeholders, ",") + ")"
	if _, err := s.db.Exec(query, args...); err != nil {
		return fmt.Errorf("delete synced commands: %w", err)
	}
	return nil
}

func (s *Store) MarkAttempts(eventIDs []string) error {
	if len(eventIDs) == 0 {
		return nil
	}
	placeholders := make([]string, len(eventIDs))
	args := make([]any, len(eventIDs))
	for i, id := range eventIDs {
		placeholders[i] = "?"
		args[i] = id
	}
	query := "UPDATE pending_commands SET attempts = attempts + 1 WHERE event_id IN (" + strings.Join(placeholders, ",") + ")"
	if _, err := s.db.Exec(query, args...); err != nil {
		return fmt.Errorf("update attempts: %w", err)
	}
	return nil
}

func (s *Store) Count() (int, error) {
	var n int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM pending_commands").Scan(&n); err != nil {
		return 0, fmt.Errorf("count queue: %w", err)
	}
	return n, nil
}
