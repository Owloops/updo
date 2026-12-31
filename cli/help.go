package cli

import (
	"fmt"
	"sort"
	"strings"
	"unicode"

	"github.com/mattn/go-runewidth"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

type OptionGroup struct {
	Title string
	Flags []string
}

type HelpConfig struct {
	Banner          bool
	NoColor         bool
	LocalOnly       bool
	AdditionalFlags []string
	CommandOrder    []string
	Groups          []OptionGroup
	ValueNames      map[string]string
	Defaults        map[string]string
	Footer          string
}

func RenderHelp(cmd *cobra.Command, config HelpConfig) error {
	cmd.InitDefaultHelpFlag()
	cmd.InitDefaultVersionFlag()
	cmd.InitDefaultHelpCmd()

	output := NewOutput(cmd.OutOrStdout(), cmd.ErrOrStderr(), Options{NoColor: config.NoColor})
	sections := make([]string, 0, 6)

	if config.Banner {
		sections = append(sections, output.Sprint(RoleAccent, Bird))
	}

	sections = append(sections, output.Sprint(RoleCommand, "usage:")+" "+usageLine(cmd))

	description := cmd.Long
	if description == "" {
		description = cmd.Short
	}
	if description != "" {
		sections = append(sections, commandDescription(strings.TrimRight(description, "\n")))
	}

	if commands := renderCommands(cmd, output, config.CommandOrder); commands != "" {
		sections = append(sections, commands)
	}
	if options := renderOptions(cmd, output, config); options != "" {
		sections = append(sections, options)
	}
	if cmd.Example != "" {
		sections = append(sections, output.Sprint(RoleMuted, "examples:")+"\n"+strings.TrimRight(cmd.Example, "\n"))
	}
	if config.Footer != "" {
		sections = append(sections, output.Sprint(RoleMuted, strings.TrimRight(config.Footer, "\n")))
	}

	_, err := fmt.Fprintln(output.Out, strings.Join(sections, "\n\n"))
	return err
}

func usageLine(cmd *cobra.Command) string {
	args := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(cmd.Use), cmd.Name()))
	args = strings.ReplaceAll(args, "[flags]", "")
	args = strings.ReplaceAll(args, "[options]", "")
	args = strings.TrimSpace(args)

	if cmd.HasSubCommands() && (args == "" || args == "[command]") {
		args = "<command>"
	}
	if args == "" {
		return cmd.CommandPath() + " [options]"
	}
	return cmd.CommandPath() + " " + args + " [options]"
}

func renderCommands(cmd *cobra.Command, output *Output, commandOrder []string) string {
	commands := make([]*cobra.Command, 0)
	for _, subcommand := range cmd.Commands() {
		if subcommand.Name() == "help" || subcommand.Hidden || !subcommand.IsAvailableCommand() {
			continue
		}
		commands = append(commands, subcommand)
	}
	if len(commands) == 0 {
		return ""
	}
	if len(commandOrder) > 0 {
		order := make(map[string]int, len(commandOrder))
		for index, name := range commandOrder {
			order[name] = index
		}
		sort.SliceStable(commands, func(i, j int) bool {
			iOrder, iListed := order[commands[i].Name()]
			jOrder, jListed := order[commands[j].Name()]
			if iListed != jListed {
				return iListed
			}
			return iListed && iOrder < jOrder
		})
	}

	type row struct {
		name        string
		args        string
		description string
		label       string
	}
	rows := make([]row, 0, len(commands))
	maxWidth := 0
	for _, subcommand := range commands {
		args := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(subcommand.Use), subcommand.Name()))
		args = strings.ReplaceAll(args, "[flags]", "")
		args = strings.TrimSpace(args)
		label := subcommand.Name()
		if args != "" {
			label += " " + args
		}
		maxWidth = max(maxWidth, runewidth.StringWidth(label))
		rows = append(rows, row{
			name:        subcommand.Name(),
			args:        args,
			description: commandDescription(subcommand.Short),
			label:       label,
		})
	}

	var builder strings.Builder
	builder.WriteString(output.Sprint(RoleMuted, "commands:"))
	for _, row := range rows {
		builder.WriteString("\n  ")
		builder.WriteString(output.Sprint(RoleCommand, row.name))
		if row.args != "" {
			builder.WriteString(" " + row.args)
		}
		builder.WriteString(strings.Repeat(" ", maxWidth-runewidth.StringWidth(row.label)+3))
		builder.WriteString(row.description)
	}
	return builder.String()
}

func renderOptions(cmd *cobra.Command, output *Output, config HelpConfig) string {
	flags := make(map[string]*pflag.Flag)
	flagSet := cmd.Flags()
	if config.LocalOnly {
		flagSet = cmd.LocalFlags()
	}
	flagSet.VisitAll(func(flag *pflag.Flag) {
		flags[flag.Name] = flag
	})
	for _, name := range config.AdditionalFlags {
		if flag := cmd.Flags().Lookup(name); flag != nil {
			flags[name] = flag
		}
	}

	groups := config.Groups
	if len(groups) == 0 {
		names := make([]string, 0, len(flags))
		for name := range flags {
			names = append(names, name)
		}
		sort.Strings(names)
		groups = []OptionGroup{{Title: "options", Flags: names}}
	}

	rendered := make([]string, 0, len(groups))
	for _, group := range groups {
		flagsForGroup := make([]*pflag.Flag, 0, len(group.Flags))
		for _, name := range group.Flags {
			flag, ok := flags[name]
			if !ok || flag.Hidden || flag.Deprecated != "" {
				continue
			}
			flagsForGroup = append(flagsForGroup, flag)
		}
		if len(flagsForGroup) == 0 {
			continue
		}
		rendered = append(rendered, renderOptionGroup(group.Title, flagsForGroup, output, config))
	}
	return strings.Join(rendered, "\n\n")
}

func renderOptionGroup(title string, flags []*pflag.Flag, output *Output, config HelpConfig) string {
	labels := make(map[string]string, len(flags))
	maxWidth := 0
	for _, flag := range flags {
		label := flagLabel(flag, config.ValueNames)
		labels[flag.Name] = label
		maxWidth = max(maxWidth, runewidth.StringWidth(label))
	}

	var builder strings.Builder
	builder.WriteString(output.Sprint(RoleMuted, title+":"))
	for _, flag := range flags {
		label := labels[flag.Name]
		builder.WriteString("\n  ")
		builder.WriteString(output.Sprint(RoleOption, label))
		builder.WriteString(strings.Repeat(" ", maxWidth-runewidth.StringWidth(label)+3))
		builder.WriteString(flagDescription(flag, config.Defaults))
	}
	return builder.String()
}

func flagLabel(flag *pflag.Flag, valueNames map[string]string) string {
	label := ""
	if flag.Shorthand != "" {
		label = "-" + flag.Shorthand + ", "
	}
	label += "--" + flag.Name
	if flag.NoOptDefVal != "" {
		return label
	}

	valueName := valueNames[flag.Name]
	if valueName == "" {
		switch flag.Value.Type() {
		case "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64", "float32", "float64":
			valueName = "n"
		case "stringSlice", "stringArray":
			valueName = "values"
		default:
			valueName = "value"
		}
	}
	return label + " <" + valueName + ">"
}

func flagDescription(flag *pflag.Flag, defaults map[string]string) string {
	usage := flag.Usage
	switch flag.Name {
	case "help":
		usage = "show this help"
	case "version":
		usage = "show version"
	}

	if value, ok := defaults[flag.Name]; ok && value != "" {
		return usage + " (default: " + value + ")"
	}
	value := strings.TrimSpace(flag.DefValue)
	switch value {
	case "", "false", "0", "[]", "null", "<nil>":
		return usage
	}
	if len(value) > 60 {
		return usage
	}
	return usage + " (default: " + value + ")"
}

func commandDescription(description string) string {
	if strings.HasPrefix(description, "Generate") || strings.HasPrefix(description, "Help") {
		return lowerFirst(description)
	}
	return description
}

func lowerFirst(text string) string {
	runes := []rune(text)
	if len(runes) > 1 && unicode.IsUpper(runes[0]) && unicode.IsLower(runes[1]) {
		runes[0] = unicode.ToLower(runes[0])
	}
	return string(runes)
}
