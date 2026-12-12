package runner

import (
	"context"
	"errors"
	"io"
	"log"
	"slices"
	"testing"

	"github.com/pganalyze/collector/config"
	"github.com/pganalyze/collector/state"
	"github.com/pganalyze/collector/util"
)

type testCluster struct {
	*cluster
	serverSet *state.ServerSet
	logger    *util.Logger

	// What the next refresh will discover
	members     []config.ClusterMember
	discoverErr error

	checked []string
	// Members that were already in the server set when they were started
	startedInSet []string
	// Contexts that members were started with, by section name
	started map[string]context.Context
}

func newTestCluster() *testCluster {
	tc := &testCluster{
		serverSet: state.NewServerSet(nil),
		logger:    &util.Logger{Destination: log.New(io.Discard, "", 0)},
		started:   make(map[string]context.Context),
	}
	tc.cluster = &cluster{
		config: config.ClusterConfig{
			SectionName: "cluster",
			SystemType:  "amazon_rds",
			Template:    config.ServerConfig{AwsDbClusterID: "cluster", AwsRegion: "us-east-1"},
		},
		runCtx: context.Background(),
		discover: func(context.Context, config.ClusterConfig, *util.Logger) ([]config.ClusterMember, error) {
			return tc.members, tc.discoverErr
		},
		checkStatus: func(_ context.Context, server *state.Server) {
			tc.checked = append(tc.checked, server.Config.SectionName)
		},
		start: func(ctx context.Context, server *state.Server) {
			if tc.serverSet.Find(server.Config.Identifier) != nil {
				tc.startedInSet = append(tc.startedInSet, server.Config.SectionName)
			}
			tc.started[server.Config.SectionName] = ctx
		},
		members: make(map[string]*clusterMember),
	}
	return tc
}

func (tc *testCluster) refresh(t *testing.T, start bool) error {
	t.Helper()
	return tc.cluster.refresh(context.Background(), tc.serverSet, state.CollectionOpts{}, tc.logger, start)
}

func (tc *testCluster) sectionNames() []string {
	var names []string
	for _, server := range tc.serverSet.Current() {
		names = append(names, server.Config.SectionName)
	}
	slices.Sort(names)
	return names
}

func testMember(id string, writer bool) config.ClusterMember {
	return config.ClusterMember{ID: id, Host: id + ".example.com", Port: 5432, Writer: writer}
}

func TestClusterRefreshAddsAndRemovesMembers(t *testing.T) {
	tc := newTestCluster()
	tc.members = []config.ClusterMember{testMember("a", true), testMember("b", false)}
	if err := tc.refresh(t, true); err != nil {
		t.Fatalf("refresh failed: %s", err)
	}
	if got, want := tc.sectionNames(), []string{"cluster/a", "cluster/b"}; !slices.Equal(got, want) {
		t.Errorf("servers after first refresh = %v, want %v", got, want)
	}
	if got, want := tc.checked, []string{"cluster/a", "cluster/b"}; !slices.Equal(got, want) {
		t.Errorf("status checked for %v, want %v", got, want)
	}
	server := tc.serverSet.Current()[0]
	if got, want := server.Config.GetDbHost(), "a.example.com"; got != want {
		t.Errorf("host of member a = %q, want %q", got, want)
	}
	if got, want := server.Config.AwsDbInstanceID, "a"; got != want {
		t.Errorf("instance ID of member a = %q, want %q", got, want)
	}

	tc.members = []config.ClusterMember{testMember("b", false), testMember("c", false)}
	if err := tc.refresh(t, true); err != nil {
		t.Fatalf("refresh failed: %s", err)
	}
	if got, want := tc.sectionNames(), []string{"cluster/b", "cluster/c"}; !slices.Equal(got, want) {
		t.Errorf("servers after second refresh = %v, want %v", got, want)
	}
	if tc.started["cluster/a"].Err() == nil {
		t.Errorf("member a was removed, but its context is not canceled")
	}
	if tc.started["cluster/b"].Err() != nil {
		t.Errorf("member b is still in the cluster, but its context is canceled")
	}
	if got, want := tc.checked, []string{"cluster/a", "cluster/b", "cluster/c"}; !slices.Equal(got, want) {
		t.Errorf("status checked for %v, want %v (member b only once)", got, want)
	}
}

// Collection picks up servers from the set, and relies on them being started
func TestClusterRefreshStartsMemberBeforeAddingIt(t *testing.T) {
	tc := newTestCluster()
	tc.members = []config.ClusterMember{testMember("a", true)}
	if err := tc.refresh(t, true); err != nil {
		t.Fatalf("refresh failed: %s", err)
	}
	if len(tc.started) != 1 {
		t.Fatalf("refresh started %d servers, want 1", len(tc.started))
	}
	if len(tc.startedInSet) != 0 {
		t.Errorf("members %v were in the server set before they were started", tc.startedInSet)
	}
	if got, want := tc.sectionNames(), []string{"cluster/a"}; !slices.Equal(got, want) {
		t.Errorf("servers after refresh = %v, want %v", got, want)
	}
}

func TestClusterRefreshKeepsServerOfExistingMember(t *testing.T) {
	tc := newTestCluster()
	tc.members = []config.ClusterMember{testMember("a", true)}
	tc.refresh(t, true)
	before := tc.serverSet.Current()[0]

	tc.refresh(t, true)
	if after := tc.serverSet.Current()[0]; after != before {
		t.Errorf("member a got a new server on the second refresh")
	}
}

func TestClusterRefreshErrorKeepsMembers(t *testing.T) {
	tc := newTestCluster()
	tc.members = []config.ClusterMember{testMember("a", true), testMember("b", false)}
	tc.refresh(t, true)

	tc.members = nil
	tc.discoverErr = errors.New("throttled")
	if err := tc.refresh(t, true); !errors.Is(err, tc.discoverErr) {
		t.Errorf("refresh error = %v, want %v", err, tc.discoverErr)
	}
	if got, want := tc.sectionNames(), []string{"cluster/a", "cluster/b"}; !slices.Equal(got, want) {
		t.Errorf("servers after failed refresh = %v, want %v", got, want)
	}
	if tc.started["cluster/a"].Err() != nil || tc.started["cluster/b"].Err() != nil {
		t.Errorf("members were stopped by a failed refresh")
	}
}

func TestClusterRefreshWithFailedMemberLookup(t *testing.T) {
	tc := newTestCluster()
	tc.members = []config.ClusterMember{testMember("a", true), testMember("b", false)}
	tc.refresh(t, true)

	lookupErr := errors.New("not found")
	tc.members = []config.ClusterMember{
		testMember("a", true),
		{ID: "b", LookupError: lookupErr},
		{ID: "c", LookupError: lookupErr},
	}
	if err := tc.refresh(t, true); err != nil {
		t.Fatalf("refresh failed: %s", err)
	}
	if got, want := tc.sectionNames(), []string{"cluster/a", "cluster/b"}; !slices.Equal(got, want) {
		t.Errorf("servers = %v, want %v (b kept, c not added)", got, want)
	}
	if tc.started["cluster/b"].Err() != nil {
		t.Errorf("member b was stopped because its lookup failed")
	}

	tc.members = []config.ClusterMember{testMember("a", true), testMember("b", false), testMember("c", false)}
	tc.refresh(t, true)
	if got, want := tc.sectionNames(), []string{"cluster/a", "cluster/b", "cluster/c"}; !slices.Equal(got, want) {
		t.Errorf("servers after the lookup works again = %v, want %v", got, want)
	}
}

func TestClusterRefreshWithoutMembersRemovesAll(t *testing.T) {
	tc := newTestCluster()
	tc.members = []config.ClusterMember{testMember("a", true), testMember("b", false)}
	tc.refresh(t, true)

	tc.members = nil
	if err := tc.refresh(t, true); err != nil {
		t.Fatalf("refresh failed: %s", err)
	}
	if got := tc.sectionNames(); len(got) != 0 {
		t.Errorf("servers after refresh without members = %v, want none", got)
	}
	if tc.memberCount() != 0 {
		t.Errorf("memberCount() = %d, want 0", tc.memberCount())
	}
}

func TestClusterRefreshSkipsMemberMonitoredElsewhere(t *testing.T) {
	tc := newTestCluster()
	configured := state.MakeServer(tc.config.MemberConfig(testMember("a", true)), false)
	configured.Config.SectionName = "configured"
	tc.serverSet.Add(configured)

	tc.members = []config.ClusterMember{testMember("a", true), testMember("b", false)}
	tc.refresh(t, true)
	if got, want := tc.sectionNames(), []string{"cluster/b", "configured"}; !slices.Equal(got, want) {
		t.Errorf("servers = %v, want %v", got, want)
	}

	// The cluster must not remove a server it did not add
	tc.members = nil
	tc.refresh(t, true)
	if got, want := tc.sectionNames(), []string{"configured"}; !slices.Equal(got, want) {
		t.Errorf("servers after refresh without members = %v, want %v", got, want)
	}
}

func TestClusterStartMembers(t *testing.T) {
	tc := newTestCluster()
	tc.members = []config.ClusterMember{testMember("a", true), testMember("b", false)}
	tc.refresh(t, false)
	if len(tc.started) != 0 || len(tc.checked) != 0 {
		t.Fatalf("refresh without start: started %d and checked %d servers, want none", len(tc.started), len(tc.checked))
	}

	tc.startMembers()
	if len(tc.started) != 2 {
		t.Fatalf("startMembers() started %d servers, want 2", len(tc.started))
	}
	contextOfA := tc.started["cluster/a"]

	tc.startMembers()
	if tc.started["cluster/a"] != contextOfA {
		t.Errorf("second startMembers() started member a again")
	}

	tc.members = []config.ClusterMember{testMember("b", false)}
	tc.refresh(t, true)
	if contextOfA.Err() == nil {
		t.Errorf("member a was removed, but its context is not canceled")
	}
}

func TestFindServerForSection(t *testing.T) {
	tc := newTestCluster()
	tc.members = []config.ClusterMember{testMember("a", false), testMember("b", true)}
	tc.refresh(t, false)
	configured := state.MakeServer(config.ServerConfig{SectionName: "configured"}, false)
	servers := append(tc.serverSet.Current(), configured)
	clusters := []*cluster{tc.cluster}

	if got := findServerForSection(servers, clusters, "configured"); got != configured {
		t.Errorf("findServerForSection(configured) = %v, want the configured server", got)
	}
	if got := findServerForSection(servers, clusters, "cluster"); got == nil || got.Config.SectionName != "cluster/b" {
		t.Errorf("findServerForSection(cluster) = %v, want the writer (cluster/b)", got)
	}
	if got := findServerForSection(servers, clusters, "missing"); got != nil {
		t.Errorf("findServerForSection(missing) = %v, want nil", got)
	}

	// After a failover, the new writer is used
	tc.members = []config.ClusterMember{testMember("a", true), testMember("b", false)}
	tc.refresh(t, false)
	if got := findServerForSection(servers, clusters, "cluster"); got == nil || got.Config.SectionName != "cluster/a" {
		t.Errorf("findServerForSection(cluster) after failover = %v, want cluster/a", got)
	}
}
