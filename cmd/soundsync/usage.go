package main

import (
	"errors"
	"fmt"
	"strings"

	"github.com/CharlyCeballos/soundsync/internal/i18n"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// Cobra's own argument and flag errors are English only and can quote Go
// internals ("strconv.ParseInt: ..."); these replacements follow --lang.

// noArgs rejects positional arguments, like cobra.NoArgs.
func noArgs(cmd *cobra.Command, args []string) error {
	if len(args) > 0 {
		return fmt.Errorf(i18n.T("%q takes no arguments (got %q)"), cmd.CommandPath(), args[0])
	}
	return nil
}

// needPlaylist requires at least one playlist, like cobra.MinimumNArgs(1).
func needPlaylist(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf(i18n.T("name at least one playlist: %s"), cmd.UseLine())
	}
	return nil
}

// flagError rewrites pflag's parse errors; others pass through unchanged.
func flagError(_ *cobra.Command, err error) error {
	var invalid *pflag.InvalidValueError
	var noValue *pflag.ValueRequiredError
	var unknown *pflag.NotExistError
	var syntax *pflag.InvalidSyntaxError
	switch {
	case errors.As(err, &invalid):
		return fmt.Errorf(i18n.T("invalid value %q for --%s"), invalid.GetValue(), invalid.GetFlag().Name)
	case errors.As(err, &noValue):
		return fmt.Errorf(i18n.T("--%s needs a value"), noValue.GetFlag().Name)
	case errors.As(err, &unknown):
		dashes := "--"
		if unknown.GetSpecifiedShortnames() != "" {
			dashes = "-"
		}
		return fmt.Errorf(i18n.T("unknown option %s"), dashes+unknown.GetSpecifiedName())
	case errors.As(err, &syntax):
		return fmt.Errorf(i18n.T("invalid option syntax: %s"), syntax.GetSpecifiedFlag())
	}
	return err
}

// listCommands is the body of the root and of each command group: alone it
// shows the help; with a word Cobra did not match it fails (exit 1) with a
// translated error, where Cobra would print the help and exit 0.
func listCommands(a *app) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			return cmd.Help()
		}
		return unknownCommand(cmd, args[0], a.inShell)
	}
}

// unknownCommand names the way to the list of commands, which differs
// inside the shell, and suggests a close match for typos.
func unknownCommand(cmd *cobra.Command, name string, inShell bool) error {
	hint := fmt.Sprintf(i18n.T("run '%s' to see the commands"), cmd.CommandPath()+" --help")
	if inShell {
		group := strings.TrimPrefix(cmd.CommandPath(), cmd.Root().Name()) // "" or " youtube"
		hint = fmt.Sprintf(i18n.T("type '%s' to see the commands"), "help"+group)
	}
	err := fmt.Errorf(i18n.T("unknown command %q; %s"), name, hint)
	if cmd.SuggestionsMinimumDistance <= 0 {
		cmd.SuggestionsMinimumDistance = 2 // Cobra's default, applied only on its own error path
	}
	if s := cmd.SuggestionsFor(name); len(s) > 0 {
		err = fmt.Errorf(i18n.T("%w (did you mean %q?)"), err, s[0])
	}
	return err
}
