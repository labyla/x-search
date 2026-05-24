package cli

import (
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

type helpResponse struct {
	OK   bool     `json:"ok"`
	Help helpData `json:"help"`
}

type helpData struct {
	Use        string        `json:"use"`
	Short      string        `json:"short,omitempty"`
	Long       string        `json:"long,omitempty"`
	Commands   []commandHelp `json:"commands,omitempty"`
	Flags      []flagHelp    `json:"flags,omitempty"`
	Inherited  []flagHelp    `json:"inherited_flags,omitempty"`
	Examples   string        `json:"examples,omitempty"`
	SuggestFor []string      `json:"suggest_for,omitempty"`
}

type commandHelp struct {
	Name  string `json:"name"`
	Use   string `json:"use"`
	Short string `json:"short,omitempty"`
}

type flagHelp struct {
	Name      string `json:"name"`
	Shorthand string `json:"shorthand,omitempty"`
	Usage     string `json:"usage"`
	Default   string `json:"default,omitempty"`
}

func setJSONHelp(command *cobra.Command) {
	command.SetHelpFunc(func(cmd *cobra.Command, args []string) {
		_ = writeJSON(cmd.OutOrStdout(), buildHelp(cmd))
	})
	for _, Child := range command.Commands() {
		setJSONHelp(Child)
	}
}

func buildHelp(command *cobra.Command) helpResponse {
	Help := helpData{
		Use:        command.UseLine(),
		Short:      command.Short,
		Long:       strings.TrimSpace(command.Long),
		Examples:   strings.TrimSpace(command.Example),
		SuggestFor: command.SuggestFor,
	}

	for _, Child := range command.Commands() {
		if Child.IsAvailableCommand() || Child.Name() == "help" {
			Help.Commands = append(Help.Commands, commandHelp{
				Name:  Child.Name(),
				Use:   Child.UseLine(),
				Short: Child.Short,
			})
		}
	}

	command.LocalFlags().VisitAll(func(Flag *pflag.Flag) {
		Help.Flags = append(Help.Flags, newFlagHelp(Flag))
	})
	command.InheritedFlags().VisitAll(func(Flag *pflag.Flag) {
		Help.Inherited = append(Help.Inherited, newFlagHelp(Flag))
	})

	return helpResponse{
		OK:   true,
		Help: Help,
	}
}

func newFlagHelp(Flag *pflag.Flag) flagHelp {
	return flagHelp{
		Name:      Flag.Name,
		Shorthand: Flag.Shorthand,
		Usage:     Flag.Usage,
		Default:   Flag.DefValue,
	}
}
