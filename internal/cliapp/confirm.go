package cliapp

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/term"
)

// ConfirmDelete asks for interactive confirmation before a destructive operation.
// In TTY mode without --yes, it prompts "Delete <resource> <id>? [y/N]".
// In non-TTY mode without --yes, it returns an error requiring --yes.
func ConfirmDelete(stdout, stderr io.Writer, resource, id string, yes bool) error {
	if yes {
		return nil
	}
	// Non-TTY: require --yes flag.
	if f, ok := stdout.(*os.File); !ok || !term.IsTerminal(int(f.Fd())) {
		return &ValidationError{Message: "非交互模式下执行破坏性操作需要使用 --yes 参数"}
	}
	_, _ = fmt.Fprintf(stdout, "确认删除 %s %s? [y/N] ", resource, id)
	reader := bufio.NewReader(os.Stdin)
	ans, _ := reader.ReadString('\n')
	if !strings.HasPrefix(strings.TrimSpace(strings.ToLower(ans)), "y") {
		return fmt.Errorf("操作已取消")
	}
	return nil
}
