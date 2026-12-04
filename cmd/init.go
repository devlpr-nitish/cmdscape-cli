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
_cmdscape_preexec() { CMDSCAPE_LAST_CMD="$1"; }
_cmdscape_precmd() {
  local exit_code=$?
  if [[ -n "$CMDSCAPE_LAST_CMD" ]]; then
    command cmdscape record --exit-code "$exit_code" --shell zsh -- "$CMDSCAPE_LAST_CMD" >/dev/null 2>&1 &!
    CMDSCAPE_LAST_CMD=""
  fi
}
autoload -Uz add-zsh-hook
add-zsh-hook preexec _cmdscape_preexec
add-zsh-hook precmd _cmdscape_precmd`

const bashSnippet = `# Cmdscape shell integration
_cmdscape_preexec() {
  [[ "$BASH_COMMAND" == "$PROMPT_COMMAND" ]] && return
  CMDSCAPE_LAST_CMD="$BASH_COMMAND"
}
trap '_cmdscape_preexec' DEBUG
_cmdscape_precmd() {
  local exit_code=$?
  if [[ -n "$CMDSCAPE_LAST_CMD" ]]; then
    command cmdscape record --exit-code "$exit_code" --shell bash -- "$CMDSCAPE_LAST_CMD" >/dev/null 2>&1 &
    CMDSCAPE_LAST_CMD=""
  fi
}
PROMPT_COMMAND="_cmdscape_precmd${PROMPT_COMMAND:+; $PROMPT_COMMAND}"`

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

	var snippet, rcName string
	switch shellName {
	case "zsh":
		snippet, rcName = zshSnippet, ".zshrc"
	case "bash":
		snippet, rcName = bashSnippet, ".bashrc"
	default:
		return fmt.Errorf("unsupported shell %q (supported: zsh, bash)", shellName)
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	rcPath := filepath.Join(home, rcName)

	if !initWrite {
		fmt.Printf("Add this to %s, or run `cmdscape init %s --write`:\n\n%s\n", rcPath, shellName, snippet)
		return nil
	}

	existing, err := os.ReadFile(rcPath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if strings.Contains(string(existing), initBeginMarker) {
		fmt.Printf("Cmdscape integration already present in %s.\n", rcPath)
		return nil
	}

	block := "\n" + initBeginMarker + "\n" + snippet + "\n" + initEndMarker + "\n"
	f, err := os.OpenFile(rcPath, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.WriteString(block); err != nil {
		return err
	}

	fmt.Printf("Added Cmdscape integration to %s. Restart your shell or run `source %s`.\n", rcPath, rcPath)
	return nil
}
