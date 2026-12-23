package main

import (
	"slices"
	"testing"

	flag "github.com/ogier/pflag"
)

func TestLogTestChildArgs(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want []string
	}{
		{name: "nothing to pass on", args: []string{"--test"}, want: nil},
		{name: "explicit config file", args: []string{"--test", "--config=/etc/custom.conf"}, want: []string{"--config=/etc/custom.conf"}},
		{name: "tested section", args: []string{"--test", "--test-section=prod-db"}, want: []string{"--test-section=prod-db"}},
		{name: "verbosity", args: []string{"--test", "-v", "--very-verbose"}, want: []string{"--verbose=true", "--very-verbose=true"}},
		{name: "log format", args: []string{"--test", "--json-logs", "--no-log-timestamps"}, want: []string{"--json-logs=true", "--no-log-timestamps=true"}},
		{name: "syslog", args: []string{"--test", "--syslog"}, want: []string{"--syslog=true"}},
		{name: "other flags are left out", args: []string{"--dry-run", "--no-reload", "--statefile=/tmp/state", "--test-section=prod-db"}, want: []string{"--test-section=prod-db"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			flags := flag.NewFlagSet("pganalyze-collector", flag.ContinueOnError)
			for _, name := range []string{"test", "dry-run", "no-reload", "syslog", "very-verbose", "json-logs", "no-log-timestamps"} {
				flags.Bool(name, false, "")
			}
			flags.BoolP("verbose", "v", false, "")
			for _, name := range []string{"config", "test-section", "statefile"} {
				flags.String(name, "", "")
			}
			if err := flags.Parse(tt.args); err != nil {
				t.Fatalf("could not parse %v: %s", tt.args, err)
			}
			if got := logTestChildArgs(flags); !slices.Equal(got, tt.want) {
				t.Errorf("logTestChildArgs() = %v, want %v", got, tt.want)
			}
		})
	}
}
