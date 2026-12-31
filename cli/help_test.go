package cli

import (
	"bytes"
	"regexp"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

var ansiPattern = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func newHelpTree() *cobra.Command {
	root := &cobra.Command{
		Use:     "updo",
		Short:   "monitor website availability",
		Long:    "monitor website availability and response time.",
		Example: "  updo monitor https://example.com",
	}
	root.PersistentFlags().String("url", "", "target URL or IP address")
	root.PersistentFlags().Bool("no-color", false, "disable colored output")

	monitor := &cobra.Command{
		Use:   "monitor [url...]",
		Short: "monitor one or more URLs",
		Run:   func(_ *cobra.Command, _ []string) {},
	}
	monitor.Flags().String("prometheus-url", "", "Prometheus remote write endpoint URL")

	aws := &cobra.Command{Use: "aws", Short: "manage AWS Lambda probes"}
	deploy := &cobra.Command{
		Use:   "deploy",
		Short: "deploy Lambda functions",
		Run:   func(_ *cobra.Command, _ []string) {},
	}
	deploy.Flags().String("regions", "", "AWS regions to deploy to")
	aws.AddCommand(deploy)

	completion := &cobra.Command{
		Use:   "completion",
		Short: "Generate the autocompletion script for the specified shell",
		Run:   func(_ *cobra.Command, _ []string) {},
	}
	root.AddCommand(completion, aws, monitor)
	return root
}

func renderTestHelp(t *testing.T, cmd *cobra.Command, config HelpConfig) string {
	t.Helper()
	var out bytes.Buffer
	var errOut bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	if err := RenderHelp(cmd, config); err != nil {
		t.Fatalf("RenderHelp() error: %v", err)
	}
	if errOut.Len() != 0 {
		t.Fatalf("help wrote diagnostics to stderr: %q", errOut.String())
	}
	return out.String()
}

func TestRenderHelpGolden(t *testing.T) {
	clearColorEnvironment(t)
	cmd := &cobra.Command{Use: "updo", Short: "monitor websites"}
	cmd.Flags().Bool("no-color", false, "disable colored output")

	got := renderTestHelp(t, cmd, HelpConfig{
		NoColor: true,
		Groups:  []OptionGroup{{Title: "options", Flags: []string{"no-color", "help"}}},
	})
	want := "usage: updo [options]\n\n" +
		"monitor websites\n\n" +
		"options:\n" +
		"  --no-color   disable colored output\n" +
		"  -h, --help   show this help\n"
	if got != want {
		t.Fatalf("help output:\n%s\nwant:\n%s", got, want)
	}
}

func TestRenderHelpNormalizesGeneratedLongDescription(t *testing.T) {
	clearColorEnvironment(t)
	cmd := &cobra.Command{
		Use:  "completion",
		Long: "Generate the autocompletion script for the specified shell.\n\n",
	}

	got := renderTestHelp(t, cmd, HelpConfig{NoColor: true})
	if !strings.Contains(got, "\ngenerate the autocompletion script") {
		t.Fatalf("generated long description was not normalized:\n%s", got)
	}
	if strings.Contains(got, "\n\n\noptions:") {
		t.Fatalf("generated long description left extra blank lines:\n%s", got)
	}
}

func TestRenderHelpOrdersCommandsAndPreservesNames(t *testing.T) {
	clearColorEnvironment(t)
	root := newHelpTree()
	rootHelp := renderTestHelp(t, root, HelpConfig{
		Banner:       true,
		NoColor:      true,
		CommandOrder: []string{"monitor", "aws", "completion"},
		Groups:       []OptionGroup{{Title: "options", Flags: []string{"help", "no-color"}}},
	})

	monitorIndex := strings.Index(rootHelp, "  monitor [url...]")
	awsIndex := strings.Index(rootHelp, "  aws ")
	completionIndex := strings.Index(rootHelp, "  completion ")
	if monitorIndex < 0 || awsIndex < 0 || completionIndex < 0 || monitorIndex >= awsIndex || awsIndex >= completionIndex {
		t.Fatalf("commands are not in task order:\n%s", rootHelp)
	}
	if !strings.Contains(rootHelp, Bird) {
		t.Fatal("root help is missing the bird banner")
	}
	if !strings.Contains(rootHelp, "generate the autocompletion script") {
		t.Fatalf("generated Cobra description was not normalized:\n%s", rootHelp)
	}

	monitor := root.Commands()
	var monitorCmd *cobra.Command
	for _, candidate := range monitor {
		if candidate.Name() == "monitor" {
			monitorCmd = candidate
			break
		}
	}
	if monitorCmd == nil {
		t.Fatal("monitor command not found")
	}
	monitorHelp := renderTestHelp(t, monitorCmd, HelpConfig{
		NoColor: true,
		Groups:  []OptionGroup{{Title: "metrics options", Flags: []string{"prometheus-url"}}},
	})
	if !strings.Contains(monitorHelp, "Prometheus remote write endpoint URL") {
		t.Fatalf("proper name was changed:\n%s", monitorHelp)
	}
	if strings.Contains(monitorHelp, "prometheus remote write endpoint URL") {
		t.Fatalf("proper name was lowercased:\n%s", monitorHelp)
	}
}

func TestRenderHelpDoesNotMutateFlagVisibility(t *testing.T) {
	clearColorEnvironment(t)
	root := newHelpTree()
	rootConfig := HelpConfig{
		NoColor: true,
		Groups: []OptionGroup{
			{Title: "options", Flags: []string{"help", "no-color"}},
			{Title: "monitoring options", Flags: []string{"url"}},
		},
	}
	_ = renderTestHelp(t, root, rootConfig)

	var awsCmd *cobra.Command
	for _, candidate := range root.Commands() {
		if candidate.Name() == "aws" {
			awsCmd = candidate
			break
		}
	}
	if awsCmd == nil {
		t.Fatal("aws command not found")
	}
	awsHelp := renderTestHelp(t, awsCmd, HelpConfig{NoColor: true, LocalOnly: true})
	if strings.Contains(awsHelp, "--url") {
		t.Fatalf("AWS help includes monitoring flags:\n%s", awsHelp)
	}

	rootHelp := renderTestHelp(t, root, rootConfig)
	if !strings.Contains(rootHelp, "--url") {
		t.Fatalf("root flags disappeared after AWS help:\n%s", rootHelp)
	}
	if root.PersistentFlags().Lookup("url").Hidden {
		t.Fatal("RenderHelp mutated the url flag hidden state")
	}
}

func TestRenderHelpColoredOutputMatchesPlainText(t *testing.T) {
	clearColorEnvironment(t)
	plain := renderTestHelp(t, newHelpTree(), HelpConfig{
		NoColor:      true,
		CommandOrder: []string{"monitor", "aws", "completion"},
	})

	t.Setenv("FORCE_COLOR", "1")
	colored := renderTestHelp(t, newHelpTree(), HelpConfig{
		CommandOrder: []string{"monitor", "aws", "completion"},
	})
	if !strings.Contains(colored, "\x1b[") {
		t.Fatal("forced color output contains no ANSI sequences")
	}
	if got := ansiPattern.ReplaceAllString(colored, ""); got != plain {
		t.Fatalf("ANSI-stripped help differs from plain help:\n%s\nwant:\n%s", got, plain)
	}
}
