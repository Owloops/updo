package root

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func commandAtPath(path string) *cobra.Command {
	parts := strings.Split(path, " ")
	root := &cobra.Command{Use: parts[0]}
	current := root
	for _, part := range parts[1:] {
		child := &cobra.Command{Use: part}
		current.AddCommand(child)
		current = child
	}
	return current
}

func TestHelpConfigForScopes(t *testing.T) {
	rootConfig := helpConfigFor(commandAtPath("updo"))
	if !rootConfig.Banner {
		t.Fatal("root help does not enable the banner")
	}
	if got, want := strings.Join(rootConfig.CommandOrder, ","), "monitor,aws,completion"; got != want {
		t.Fatalf("root command order = %q, want %q", got, want)
	}

	monitorConfig := helpConfigFor(commandAtPath("updo monitor"))
	if got := len(monitorConfig.Groups); got != 6 {
		t.Fatalf("monitor option groups = %d, want 6", got)
	}

	awsConfig := helpConfigFor(commandAtPath("updo aws"))
	if got, want := strings.Join(awsConfig.CommandOrder, ","), "deploy,destroy,list"; got != want {
		t.Fatalf("AWS command order = %q, want %q", got, want)
	}
	for _, group := range awsConfig.Groups {
		for _, flag := range group.Flags {
			switch flag {
			case "url", "config", "refresh", "timeout", "simple", "log", "regions":
				t.Errorf("AWS help includes monitoring flag %q", flag)
			}
		}
	}

	deployConfig := helpConfigFor(commandAtPath("updo aws deploy"))
	if got := deployConfig.Defaults["regions"]; got != "13 supported regions" {
		t.Fatalf("deploy regions default = %q, want %q", got, "13 supported regions")
	}
}

func TestHasMonitoringFlags(t *testing.T) {
	cmd := &cobra.Command{Use: "updo"}
	cmd.Flags().Bool("help", false, "")
	cmd.Flags().Bool("version", false, "")
	cmd.Flags().Bool("no-color", false, "")
	cmd.Flags().String("url", "", "")

	if HasMonitoringFlags(cmd) {
		t.Fatal("command without changed flags was treated as monitoring")
	}
	for _, name := range []string{"help", "version", "no-color"} {
		if err := cmd.Flags().Set(name, "true"); err != nil {
			t.Fatalf("set %s: %v", name, err)
		}
	}
	if HasMonitoringFlags(cmd) {
		t.Fatal("help, version, or no-color was treated as a monitoring flag")
	}
	if err := cmd.Flags().Set("url", "https://example.com"); err != nil {
		t.Fatalf("set url: %v", err)
	}
	if !HasMonitoringFlags(cmd) {
		t.Fatal("changed monitoring flag was not detected")
	}
}
