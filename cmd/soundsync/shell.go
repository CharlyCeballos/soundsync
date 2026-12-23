package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"strings"

	"github.com/CharlyCeballos/soundsync/internal/i18n"
	"github.com/CharlyCeballos/soundsync/internal/update"

	"github.com/spf13/cobra"
)

const shellPrompt = "soundsync> "

func newShellCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "shell",
		Short: i18n.T("Run several commands with one login per service (tokens kept in memory until exit)"),
		Args:  noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runShell(cmd.Context(), a, cmd.InOrStdin(), cmd.OutOrStdout(), cmd.ErrOrStderr())
		},
	}
}

// runShell reads commands line by line and runs them against the same app,
// so logins happen once per service. Google access is revoked by the caller
// (main) when the shell ends, also when a termination signal cancels ctx.
func runShell(ctx context.Context, a *app, in io.Reader, out, errOut io.Writer) error {
	fmt.Fprintln(out, i18n.T("Soundsync shell. Each service asks for a browser login on first use;"))
	fmt.Fprintln(out, i18n.T("tokens stay in memory until you type 'exit'. Type 'help' for commands."))
	checkForUpdate(a.baseCtx, out, http.DefaultClient, update.LatestURL, version)

	// Nobody reads this channel. While it is registered, a Ctrl+C that no one
	// else is waiting for cannot end the process before Google is revoked.
	unattended := make(chan os.Signal, 1)
	signal.Notify(unattended, os.Interrupt)
	defer signal.Stop(unattended)

	// Single-goroutine line reader so cancelling a confirmation with Ctrl+C
	// never races on bufio.Scanner (todo R.9).
	lr := newLineReader(in)
	defer lr.close()
	prevReadLine := a.readLineCtxFn
	a.readLineCtxFn = lr.next
	a.inShell = true
	defer func() { a.readLineCtxFn = prevReadLine; a.inShell = false }()

	for {
		line, err := readCommand(ctx, lr, out)
		if err != nil {
			fmt.Fprintln(out)
			if errors.Is(err, io.EOF) || errors.Is(err, context.Canceled) {
				return nil // Ctrl+Z/Ctrl+D, or a termination signal (main revokes)
			}
			return err
		}
		args, err := splitArgs(line)
		switch {
		case err != nil:
			fmt.Fprintf(errOut, i18n.T("Error: %v\n"), err)
		case len(args) == 0:
		case args[0] == "exit" || args[0] == "quit":
			return nil
		case args[0] == "shell":
			fmt.Fprintln(errOut, i18n.T("Error: already in the shell"))
		default:
			runLine(ctx, a, args, in, out, errOut)
		}
	}
}

// runLine runs one command typed in the shell. Cobra has already printed any
// error; the shell keeps going.
func runLine(ctx context.Context, a *app, args []string, in io.Reader, out, errOut io.Writer) {
	applyLangFlag(args)
	root := newRootCmd(a)
	root.SetArgs(args)
	root.SetIn(in)
	root.SetOut(out)
	root.SetErr(errOut)
	_ = root.ExecuteContext(ctx)
}

// readCommand prompts for the next line. Ctrl+C here only reminds the user how
// to leave; while a command runs it cancels that command (see command()). Each
// listens only during its turn, and signal.Stop waits for the delivery to end,
// so the Ctrl+C that cancelled a command never reaches the prompt (todo I.19).
func readCommand(ctx context.Context, lr *lineReader, out io.Writer) (string, error) {
	for {
		promptCtx, stop := signal.NotifyContext(ctx, os.Interrupt)
		fmt.Fprint(out, shellPrompt)
		line, err := lr.next(promptCtx)
		stop()
		if !errors.Is(err, context.Canceled) || ctx.Err() != nil {
			return line, err
		}
		fmt.Fprint(out, i18n.T("\n(type 'exit' to quit)\n"))
	}
}

type scanLine struct {
	text string
	err  error
}

// lineReader drives one bufio.Scanner from a single goroutine on demand, so
// callers can abandon a wait on ctx.Done() without starting a concurrent Scan.
type lineReader struct {
	req     chan struct{}
	res     chan scanLine
	done    chan struct{}
	pending bool
}

func newLineReader(in io.Reader) *lineReader {
	lr := &lineReader{
		req:  make(chan struct{}, 1),
		res:  make(chan scanLine, 1),
		done: make(chan struct{}),
	}
	sc := bufio.NewScanner(in)
	go func() {
		for {
			select {
			case <-lr.done:
				return
			case <-lr.req:
				if sc.Scan() {
					lr.res <- scanLine{text: sc.Text()}
				} else if err := sc.Err(); err != nil {
					lr.res <- scanLine{err: err}
				} else {
					lr.res <- scanLine{err: io.EOF}
				}
			}
		}
	}()
	return lr
}

func (lr *lineReader) next(ctx context.Context) (string, error) {
	if ctx != nil && ctx.Err() != nil {
		return "", ctx.Err()
	}
	if !lr.pending {
		lr.req <- struct{}{}
		lr.pending = true
	}
	if ctx == nil || ctx.Done() == nil {
		r := <-lr.res
		lr.pending = false
		return r.text, r.err
	}
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case r := <-lr.res:
		lr.pending = false
		return r.text, r.err
	}
}

func (lr *lineReader) close() { close(lr.done) }

// splitArgs splits a command line on spaces, honouring "double" and
// 'single' quotes so playlist names with spaces stay one argument.
func splitArgs(line string) ([]string, error) {
	var args []string
	var cur strings.Builder
	var quote rune
	inArg := false
	for _, r := range line {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				cur.WriteRune(r)
			}
		case r == '"' || r == '\'':
			quote = r
			inArg = true
		case r == ' ' || r == '\t':
			if inArg {
				args = append(args, cur.String())
				cur.Reset()
				inArg = false
			}
		default:
			cur.WriteRune(r)
			inArg = true
		}
	}
	if quote != 0 {
		return nil, errors.New(i18n.T("unclosed quote"))
	}
	if inArg {
		args = append(args, cur.String())
	}
	return args, nil
}
