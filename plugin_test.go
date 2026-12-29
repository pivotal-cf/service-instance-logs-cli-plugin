package main

import (
	"testing"

	"github.com/pivotal-cf/service-instance-logs-cli-plugin/format"
)

func TestLogActionMessageConnecting(t *testing.T) {
	want := "Connecting to logs for service instance " + format.Bold(format.Cyan("missing-service"))
	if got := logActionMessage("missing-service", false); got != want {
		t.Errorf("logActionMessage() = %q, want %q", got, want)
	}
}

func TestLogActionMessageRecent(t *testing.T) {
	want := "Retrieving logs for service instance " + format.Bold(format.Cyan("my-service"))
	if got := logActionMessage("my-service", true); got != want {
		t.Errorf("logActionMessage() = %q, want %q", got, want)
	}
}
