package destroy

import (
	"strings"
	"testing"
)

func TestDestroyExamplesUseAWSCommandPath(t *testing.T) {
	if !strings.Contains(DestroyCmd.Example, "updo aws destroy") {
		t.Fatalf("destroy examples do not use the AWS command path:\n%s", DestroyCmd.Example)
	}
	if strings.Contains(DestroyCmd.Example, "updo destroy") {
		t.Fatalf("destroy examples contain the old invalid command path:\n%s", DestroyCmd.Example)
	}
}

func TestExecutionHint(t *testing.T) {
	got := executionHint([]string{"us-east-1", "eu-west-1"}, "production")
	want := "run 'updo aws destroy --regions us-east-1,eu-west-1 --profile production' to execute the destroy"
	if got != want {
		t.Fatalf("executionHint() = %q, want %q", got, want)
	}
}
