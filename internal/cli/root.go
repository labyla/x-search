package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	xsearch "github.com/labyla/x-search"
	"github.com/spf13/cobra"
)

type rootOptions struct {
	configPath string
}

func init() {
	cobra.EnableCommandSorting = false
}

func Execute() {
	Command := NewRootCommand(os.Stdout, os.Stderr, os.Args[1:])
	if err := Command.Execute(); err != nil {
		_ = writeError(os.Stderr, err)
		os.Exit(1)
	}
}

func NewRootCommand(stdout io.Writer, stderr io.Writer, args []string) *cobra.Command {
	Options := rootOptions{}
	if DefaultConfigPath, err := defaultConfigPath(); err == nil {
		Options.configPath = DefaultConfigPath
	}

	Command := &cobra.Command{
		Use:           "xsearch",
		Short:         "Search Twitter/X posts and users",
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}
	Command.SetOut(stdout)
	Command.SetErr(stderr)
	Command.SetArgs(args)
	Command.PersistentFlags().StringVar(&Options.configPath, "config", Options.configPath, "config file path")

	Command.AddCommand(
		newConfigCommand(&Options),
		newAuthCommand(&Options),
		newGetPostCommand(&Options),
		newSearchPostsCommand(&Options),
		newSearchUsersCommand(&Options),
	)
	setJSONHelp(Command)
	return Command
}

func readCommandConfig(options *rootOptions) (Config, error) {
	if strings.TrimSpace(options.configPath) == "" {
		return Config{}, errors.New("config path is empty")
	}
	return readConfig(options.configPath)
}

func commandClient(cmd *cobra.Command, options *rootOptions) (*xsearch.Client, error) {
	Config, err := readCommandConfig(options)
	if err != nil {
		return nil, err
	}
	return newClient(cmd.Context(), Config)
}

func newConfigCommand(options *rootOptions) *cobra.Command {
	Command := &cobra.Command{
		Use:   "config",
		Short: "Manage xsearch configuration",
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}
	Command.AddCommand(
		newConfigInitCommand(options),
		newConfigShowCommand(options),
		newConfigSetCommand(options),
	)
	return Command
}

func newConfigInitCommand(options *rootOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Create a default config file",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if _, err := os.Stat(options.configPath); err == nil {
				return fmt.Errorf("config already exists at %s", options.configPath)
			} else if !errors.Is(err, os.ErrNotExist) {
				return err
			}

			Config := defaultConfig()
			if err := writeConfig(options.configPath, Config); err != nil {
				return err
			}
			return writeSuccess(cmd.OutOrStdout(), map[string]any{
				"path":   options.configPath,
				"config": showConfig(Config),
			})
		},
	}
}

func newConfigShowCommand(options *rootOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "show",
		Short: "Show current configuration",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			Config, err := readCommandConfig(options)
			if err != nil {
				return err
			}
			return writeSuccess(cmd.OutOrStdout(), map[string]any{
				"path":   options.configPath,
				"config": showConfig(Config),
			})
		},
	}
}

func newConfigSetCommand(options *rootOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "set <key> <value>",
		Short: "Set a configuration value",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			Config, err := readCommandConfig(options)
			if err != nil {
				return err
			}
			if err := setConfigValue(&Config, args[0], args[1]); err != nil {
				return err
			}
			if err := writeConfig(options.configPath, Config); err != nil {
				return err
			}
			return writeSuccess(cmd.OutOrStdout(), map[string]any{
				"path": options.configPath,
				"key":  strings.ToLower(strings.TrimSpace(args[0])),
			})
		},
	}
}

func newAuthCommand(options *rootOptions) *cobra.Command {
	Command := &cobra.Command{
		Use:   "auth",
		Short: "Inspect authentication configuration",
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}
	Command.AddCommand(
		newAuthStatusCommand(options),
		newAuthImportCookiesCommand(options),
	)
	return Command
}

func newAuthStatusCommand(options *rootOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show whether auth material is configured",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			Config, err := readCommandConfig(options)
			if err != nil {
				return err
			}
			CookiesSet := strings.TrimSpace(Config.Auth.Cookies) != ""
			return writeSuccess(cmd.OutOrStdout(), map[string]any{
				"configured":  CookiesSet,
				"cookies_set": CookiesSet,
				"path":        options.configPath,
			})
		},
	}
}

func newAuthImportCookiesCommand(options *rootOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "import-cookies <path>",
		Short: "Import cookies from a file or stdin",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if _, err := os.Stat(options.configPath); err != nil {
				if isConfigNotFound(err) {
					return configNotFoundError(options.configPath)
				}
				return err
			}

			Config, err := readCommandConfig(options)
			if err != nil {
				return err
			}

			CookieHeader, Count, Source, err := importCookies(args[0], cmd.InOrStdin())
			if err != nil {
				return err
			}

			Config.Auth.Cookies = CookieHeader
			if err := writeConfig(options.configPath, Config); err != nil {
				return err
			}
			return writeSuccess(cmd.OutOrStdout(), map[string]any{
				"imported": true,
				"source":   Source,
				"cookies":  "[redacted]",
				"count":    Count,
			})
		},
	}
}

func newGetPostCommand(options *rootOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "get-post <post_id>",
		Short: "Get a post by ID",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			Client, err := commandClient(cmd, options)
			if err != nil {
				return err
			}

			Tweet, err := Client.GetTweetById(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			return writeSuccess(cmd.OutOrStdout(), map[string]any{
				"post": Tweet,
			})
		},
	}
}

func newSearchPostsCommand(options *rootOptions) *cobra.Command {
	var Cursor string

	Command := &cobra.Command{
		Use:   "search-posts <query>",
		Short: "Search posts",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			Client, err := commandClient(cmd, options)
			if err != nil {
				return err
			}

			Result, err := Client.SearchTweets(cmd.Context(), xsearch.SearchTweetsParam{
				Variables: xsearch.SearchTweetsVariables{
					Query:   xsearch.Query(args[0]),
					Count:   20,
					Cursor:  xsearch.Cursor(Cursor),
					Product: xsearch.PRODUCT_LATEST,
				},
				Features: xsearch.FEATURES_DEFAULT,
			})
			if err != nil {
				return err
			}
			return writeSuccess(cmd.OutOrStdout(), map[string]any{
				"posts":         Result.Tweets,
				"cursor_top":    Result.CursorTop,
				"cursor_bottom": Result.CursorBottom,
			})
		},
	}
	Command.Flags().StringVar(&Cursor, "cursor", "", "pagination cursor returned by a previous search")
	return Command
}

func newSearchUsersCommand(options *rootOptions) *cobra.Command {
	var Cursor string

	Command := &cobra.Command{
		Use:   "search-users <query>",
		Short: "Search users",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			Client, err := commandClient(cmd, options)
			if err != nil {
				return err
			}

			Result, err := Client.SearchUsers(cmd.Context(), xsearch.SearchUsersParam{
				Variables: xsearch.SearchUsersVariables{
					Query:   xsearch.Query(args[0]),
					Count:   20,
					Cursor:  xsearch.Cursor(Cursor),
					Product: xsearch.PRODUCT_PEOPLE,
				},
				Features: xsearch.FEATURES_DEFAULT,
			})
			if err != nil {
				return err
			}
			return writeSuccess(cmd.OutOrStdout(), map[string]any{
				"users":         Result.Users,
				"cursor_top":    Result.CursorTop,
				"cursor_bottom": Result.CursorBottom,
			})
		},
	}
	Command.Flags().StringVar(&Cursor, "cursor", "", "pagination cursor returned by a previous search")
	return Command
}
