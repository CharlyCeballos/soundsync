package main

import (
	"strings"

	"github.com/CharlyCeballos/soundsync/internal/i18n"

	"github.com/spf13/cobra"
)

// applyLangFlag applies --lang before newRootCmd builds the command tree, so
// --help output uses the requested language too (todo R.5). Invalid values
// are ignored here so Cobra's PersistentPreRunE reports them as usual.
func applyLangFlag(args []string) {
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			return
		}
		if v, ok := strings.CutPrefix(arg, "--lang="); ok {
			_ = i18n.Set(v)
			continue
		}
		if arg == "--lang" && i+1 < len(args) {
			i++
			_ = i18n.Set(args[i])
		}
	}
}

func newRootCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:          "soundsync",
		Short:        i18n.T("Copy Spotify playlists to YouTube"),
		Long:         i18n.T("Soundsync copies your Spotify playlists to YouTube playlists (visible in YouTube Music).\nTokens stay in memory and are never written to disk."),
		SilenceUsage: true,
		// Runnable so an unknown command reaches unknownCommand instead of
		// Cobra's English-only message.
		Args:                       cobra.ArbitraryArgs,
		SuggestionsMinimumDistance: 2, // Cobra's own default, applied only on its error path
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return cmd.Help()
			}
			return unknownCommand(cmd, args[0], a.inShell)
		},
	}
	cmd.SetFlagErrorFunc(flagError)
	// Default to the current value: the shell rebuilds this tree for every
	// line, and a fixed ".env" default would undo a custom --env-file.
	cmd.PersistentFlags().StringVar(&a.envFile, "env-file", a.envFile, i18n.T("path to the local .env file with your OAuth client IDs"))
	// Empty default: the language chosen earlier (system default, or a
	// previous --lang in the shell) stays until --lang says otherwise.
	var lang string
	cmd.PersistentFlags().StringVar(&lang, "lang", "", i18n.T("language: es or en (default: the system's, else es)"))
	cmd.PersistentPreRunE = func(*cobra.Command, []string) error {
		if lang == "" {
			return nil
		}
		return i18n.Set(lang)
	}
	cmd.AddCommand(
		newVersionCmd(),
		newConfigCmd(a),
		newLoginCmd(a),
		newSpotifyCmd(a),
		newYouTubeCmd(a),
		newShellCmd(a),
	)
	return cmd
}
