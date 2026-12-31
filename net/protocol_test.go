package net

import "testing"

func TestAutoDetectProtocolWithErrorRejectsInvalidURL(t *testing.T) {
	const input = "://bad"
	if _, err := AutoDetectProtocolWithError(input); err == nil {
		t.Fatal("AutoDetectProtocolWithError() accepted an invalid URL")
	}
	if got := AutoDetectProtocol(input); got != input {
		t.Fatalf("compatibility wrapper returned %q, want original input %q", got, input)
	}
}
