package runner

import (
	"slices"
	"testing"
	"time"

	"github.com/pganalyze/collector/config"
	"github.com/pganalyze/collector/state"
)

func TestLogTestTimeout(t *testing.T) {
	tests := []struct {
		name string
		cfg  config.ServerConfig
		want time.Duration
	}{
		{name: "default when unset", cfg: config.ServerConfig{}, want: 10 * time.Second},
		{name: "self_hosted uses default", cfg: config.ServerConfig{SystemType: "self_hosted"}, want: 10 * time.Second},
		{name: "supabase gets a longer default", cfg: config.ServerConfig{SystemType: "supabase"}, want: 30 * time.Second},
		{name: "explicit override wins", cfg: config.ServerConfig{LogTestTimeoutSecs: 45}, want: 45 * time.Second},
		{name: "explicit override wins over supabase default", cfg: config.ServerConfig{SystemType: "supabase", LogTestTimeoutSecs: 11}, want: 11 * time.Second},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := logTestTimeout(tt.cfg); got != tt.want {
				t.Errorf("logTestTimeout() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestLogDownloadServers(t *testing.T) {
	makeServer := func(sectionName string, cfg config.ServerConfig) *state.Server {
		cfg.SectionName = sectionName
		return state.MakeServer(cfg, false)
	}
	servers := []*state.Server{
		makeServer("default interval", config.ServerConfig{AwsDbInstanceID: "a", LogDownloadInterval: config.MinLogDownloadInterval}),
		makeServer("no log download", config.ServerConfig{LogDownloadInterval: config.MinLogDownloadInterval}),
		makeServer("longer interval", config.ServerConfig{AwsDbInstanceID: "b", LogDownloadInterval: config.MaxLogDownloadInterval}),
		makeServer("default interval 2", config.ServerConfig{LogPgReadFile: true, LogDownloadInterval: config.MinLogDownloadInterval}),
	}

	sectionNames := func(servers []*state.Server) []string {
		var names []string
		for _, server := range servers {
			names = append(names, server.Config.SectionName)
		}
		return names
	}

	got := sectionNames(logDownloadServers(servers, servers[0].Config.LogDownloadIntervalDuration()))
	if want := []string{"default interval", "default interval 2"}; !slices.Equal(got, want) {
		t.Errorf("logDownloadServers() for the default interval = %v, want %v", got, want)
	}

	got = sectionNames(logDownloadServers(servers, servers[2].Config.LogDownloadIntervalDuration()))
	if want := []string{"longer interval"}; !slices.Equal(got, want) {
		t.Errorf("logDownloadServers() for the longer interval = %v, want %v", got, want)
	}
}
