package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/devlpr-nitish/cmdscape-cli/internal/shell"
	"github.com/spf13/cobra"
)

const (
	initBeginMarker = "# >>> cmdscape initialize >>>"
	initEndMarker   = "# <<< cmdscape initialize <<<"
)

const zshSnippet = `# Cmdscape shell integration
CMDSCAPE_BIN="$(command -v cmdscape 2>/dev/null || echo __CMDSCAPE_FALLBACK__)"
_cmdscape_preexec() { CMDSCAPE_LAST_CMD="$1"; }
_cmdscape_precmd() {
  local exit_code=$?
  if [[ -n "$CMDSCAPE_LAST_CMD" ]]; then
    "$CMDSCAPE_BIN" record --exit-code "$exit_code" --shell zsh -- "$CMDSCAPE_LAST_CMD" >/dev/null 2>&1 &!
    CMDSCAPE_LAST_CMD=""
  fi
}
autoload -Uz add-zsh-hook
add-zsh-hook preexec _cmdscape_preexec
add-zsh-hook precmd _cmdscape_precmd`

const bashSnippet = `# Cmdscape shell integration
CMDSCAPE_BIN="$(command -v cmdscape 2>/dev/null || echo __CMDSCAPE_FALLBACK__)"
_cmdscape_preexec() {
  [[ "$BASH_COMMAND" == "$PROMPT_COMMAND" ]] && return
  CMDSCAPE_LAST_CMD="$BASH_COMMAND"
}
trap '_cmdscape_preexec' DEBUG
_cmdscape_precmd() {
  local exit_code=$?
  if [[ -n "$CMDSCAPE_LAST_CMD" ]]; then
    "$CMDSCAPE_BIN" record --exit-code "$exit_code" --shell bash -- "$CMDSCAPE_LAST_CMD" >/dev/null 2>&1 &
    CMDSCAPE_LAST_CMD=""
  fi
}
PROMPT_COMMAND="_cmdscape_precmd${PROMPT_COMMAND:+; $PROMPT_COMMAND}"`

const snippetFallbackToken = "__CMDSCAPE_FALLBACK__"

var initWrite bool

var initCmd = &cobra.Command{
	Use:   "init [zsh|bash]",
	Short: "Set up shell integration to capture executed commands",
	Args:  cobra.MaximumNArgs(1),
	RunE:  runInit,
}

func init() {
	initCmd.Flags().BoolVar(&initWrite, "write", false, "append the integration to your shell rc file")
	rootCmd.AddCommand(initCmd)
}

func runInit(cmd *cobra.Command, args []string) error {
	shellName := ""
	if len(args) > 0 {
		shellName = strings.ToLower(args[0])
	} else {
		shellName = shell.ShellType()
	}

	snippet, rcPath, err := integrationFor(shellName)
	if err != nil {
		return err
	}

	if !initWrite {
		fmt.Printf("Add this to %s, or run `cmdscape init %s --write`:\n\n%s\n", rcPath, shellName, snippet)
		return nil
	}

	rcPath, added, err := installIntegration(shellName)
	if err != nil {
		return err
	}
	if !added {
		fmt.Printf("Cmdscape integration already present in %s.\n", rcPath)
		return nil
	}

	fmt.Printf("Added Cmdscape integration to %s. Restart your shell or run `source %s`.\n", rcPath, rcPath)
	return nil
}

func integrationFor(shellName string) (snippet, rcPath string, err error) {
	var rcName string
	switch shellName {
	case "zsh":
		snippet, rcName = zshSnippet, ".zshrc"
	case "bash":
		snippet, rcName = bashSnippet, ".bashrc"
	default:
		return "", "", fmt.Errorf("unsupported shell %q (supported: zsh, bash)", shellName)
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", "", err
	}
	snippet = strings.ReplaceAll(snippet, snippetFallbackToken, shellQuote(executablePath()))
	return snippet, filepath.Join(home, rcName), nil
}

func executablePath() string {
	if exe, err := os.Executable(); err == nil {
		return exe
	}
	return "cmdscape"
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func installIntegration(shellName string) (rcPath string, added bool, err error) {
	snippet, rcPath, err := integrationFor(shellName)
	if err != nil {
		return "", false, err
	}

	existing, err := os.ReadFile(rcPath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return rcPath, false, err
	}
	if strings.Contains(string(existing), initBeginMarker) {
		if _, _, err := removeIntegration(shellName); err != nil {
			return rcPath, false, err
		}
	}

	block := "\n" + initBeginMarker + "\n" + snippet + "\n" + initEndMarker + "\n"
	f, err := os.OpenFile(rcPath, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o644)
	if err != nil {
		return rcPath, false, err
	}
	defer f.Close()
	if _, err := f.WriteString(block); err != nil {
		return rcPath, false, err
	}
	return rcPath, true, nil
}

func removeIntegration(shellName string) (rcPath string, removed bool, err error) {
	_, rcPath, err = integrationFor(shellName)
	if err != nil {
		return "", false, err
	}

	data, err := os.ReadFile(rcPath)
	if errors.Is(err, os.ErrNotExist) {
		return rcPath, false, nil
	}
	if err != nil {
		return rcPath, false, err
	}

	content := string(data)
	begin := strings.Index(content, initBeginMarker)
	if begin < 0 {
		return rcPath, false, nil
	}
	end := strings.Index(content, initEndMarker)
	if end < 0 || end < begin {
		return rcPath, false, nil
	}
	end += len(initEndMarker)

	start := begin
	if start > 0 && content[start-1] == '\n' {
		start--
	}
	trimmed := content[:start] + content[end:]
	trimmed = strings.TrimRight(trimmed, "\n") + "\n"

	if err := os.WriteFile(rcPath, []byte(trimmed), 0o644); err != nil {
		return rcPath, false, err
	}
	return rcPath, true, nil
}
