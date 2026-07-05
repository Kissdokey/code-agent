package permission

import (
	"bufio"
	"context"
	"io"
	"os"
	"strings"
)

// CLIApprover prompts on an interactive terminal for y/n approval.
//
// Output defaults to stdout (common for full-screen interactive CLIs and REPLs
// where the session is already terminal-bound). For pipe-safe batch CLIs,
// set Out to os.Stderr. See docker/cargo/sudo patterns for stderr prompts.
type CLIApprover struct {
	In  io.Reader
	Out io.Writer
	// DefaultAllow: empty input allows (Y/n). If false, empty denies (y/N).
	DefaultAllow bool
}

// NewCLIApprover returns an approver using stdin/stdout with default-allow (Y/n).
func NewCLIApprover() *CLIApprover {
	return &CLIApprover{
		In:           os.Stdin,
		Out:          os.Stdout,
		DefaultAllow: true,
	}
}

// Approve implements Approver.
func (c *CLIApprover) Approve(ctx context.Context, req Request) (bool, error) {
	in := c.In
	if in == nil {
		in = os.Stdin
	}
	out := c.Out
	if out == nil {
		out = os.Stdout
	}

	for _, line := range PromptLines(req) {
		if _, err := io.WriteString(out, line+"\n"); err != nil {
			return false, err
		}
	}
	prompt := "Allow? [Y/n]: "
	if !c.DefaultAllow {
		prompt = "Allow? [y/N]: "
	}
	if _, err := io.WriteString(out, prompt); err != nil {
		return false, err
	}

	type answer struct {
		text string
		err  error
	}
	ch := make(chan answer, 1)
	go func() {
		sc := bufio.NewScanner(in)
		if !sc.Scan() {
			if err := sc.Err(); err != nil {
				ch <- answer{"", err}
				return
			}
			ch <- answer{"", nil}
			return
		}
		ch <- answer{strings.TrimSpace(sc.Text()), nil}
	}()

	select {
	case <-ctx.Done():
		return false, ctx.Err()
	case a := <-ch:
		if a.err != nil {
			return false, a.err
		}
		return parseYesNo(a.text, c.DefaultAllow), nil
	}
}

func parseYesNo(input string, defaultAllow bool) bool {
	s := strings.ToLower(strings.TrimSpace(input))
	if s == "" {
		return defaultAllow
	}
	switch s {
	case "y", "yes":
		return true
	case "n", "no":
		return false
	default:
		return defaultAllow
	}
}
