package config

import (
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pganalyze/collector/util"
)

func readTestConfig(t *testing.T, content string) (Config, error) {
	t.Helper()
	filename := filepath.Join(t.TempDir(), "collector.conf")
	if err := os.WriteFile(filename, []byte(content), 0600); err != nil {
		t.Fatalf("could not write config file: %s", err)
	}
	return Read(false, &util.Logger{Destination: log.New(io.Discard, "", 0)}, filename)
}

const clusterTestConfig = `
[pganalyze]
api_key = test

[instance]
db_host = member1.abc123.us-east-1.rds.amazonaws.com
db_name = app

[by_endpoint]
db_host = mycluster.cluster-abc123.us-east-1.rds.amazonaws.com
db_name = app
discover_cluster_members = true

[by_id]
aws_db_cluster_id = mycluster
aws_region = us-east-1
db_name = app
discover_cluster_members = true

[by_url]
db_url = postgres://user:p%40ss@mycluster.cluster-abc123.us-east-1.rds.amazonaws.com:5433/app?sslmode=require
discover_cluster_members = true
`

func TestClusterMemberConfig(t *testing.T) {
	conf, err := readTestConfig(t, clusterTestConfig)
	if err != nil {
		t.Fatalf("Read() failed: %s", err)
	}
	if len(conf.Servers) != 1 || len(conf.Clusters) != 3 {
		t.Fatalf("Read() returned %d servers and %d clusters, want 1 and 3", len(conf.Servers), len(conf.Clusters))
	}
	instance := conf.Servers[0]
	member := ClusterMember{ID: "member1", Host: "member1.abc123.us-east-1.rds.amazonaws.com", Port: 5432}

	for _, cluster := range conf.Clusters {
		if cluster.SystemType != "amazon_rds" {
			t.Errorf("%s: SystemType = %q, want amazon_rds", cluster.SectionName, cluster.SystemType)
		}
		got := cluster.MemberConfig(member)
		if got.Identifier != instance.Identifier {
			t.Errorf("%s: member identifier = %+v, want the same as for a server section: %+v", cluster.SectionName, got.Identifier, instance.Identifier)
		}
		if want := cluster.SectionName + "/member1"; got.SectionName != want {
			t.Errorf("%s: member section name = %q, want %q", cluster.SectionName, got.SectionName, want)
		}
		if got.GetDbHost() != member.Host || got.GetDbPort() != member.Port {
			t.Errorf("%s: member host and port = %s:%d, want %s:%d", cluster.SectionName, got.GetDbHost(), got.GetDbPort(), member.Host, member.Port)
		}
		if got.AwsDbInstanceID != "member1" {
			t.Errorf("%s: member AwsDbInstanceID = %q, want member1", cluster.SectionName, got.AwsDbInstanceID)
		}
		if got.DiscoverClusterMembers {
			t.Errorf("%s: member has DiscoverClusterMembers set", cluster.SectionName)
		}
	}

	other := conf.Clusters[0].MemberConfig(ClusterMember{ID: "member2", Host: "member2.abc123.us-east-1.rds.amazonaws.com", Port: 5432})
	if other.Identifier == instance.Identifier {
		t.Errorf("members member1 and member2 have the same identifier: %+v", other.Identifier)
	}
}

func TestClusterMemberConfigKeepsURLSettings(t *testing.T) {
	conf, err := readTestConfig(t, clusterTestConfig)
	if err != nil {
		t.Fatalf("Read() failed: %s", err)
	}
	byURL := conf.Clusters[2]

	got := byURL.MemberConfig(ClusterMember{ID: "member1", Host: "member1.abc123.us-east-1.rds.amazonaws.com", Port: 5432})
	if want := "postgres://user:p%40ss@member1.abc123.us-east-1.rds.amazonaws.com:5432/app?sslmode=require"; got.DbURL != want {
		t.Errorf("member db_url = %q, want %q", got.DbURL, want)
	}

	got = byURL.MemberConfig(ClusterMember{ID: "member1", Host: "member1.abc123.us-east-1.rds.amazonaws.com"})
	if got.GetDbPort() != 5433 {
		t.Errorf("member port without a discovered port = %d, want the configured 5433", got.GetDbPort())
	}
}

func TestClusterConfigErrors(t *testing.T) {
	tests := []struct {
		name    string
		section string
		wantErr string
	}{
		{"no cluster", "db_host = localhost", "requires aws_db_cluster_id"},
		{"instance endpoint", "db_host = member1.abc123.us-east-1.rds.amazonaws.com\naws_db_cluster_id = mycluster", "can't be combined with aws_db_instance_id"},
		{"system ID", "aws_db_cluster_id = mycluster\napi_system_id = custom", "can't be combined with api_system_id"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := readTestConfig(t, "[pganalyze]\napi_key = test\n\n[cluster]\ndb_name = app\ndiscover_cluster_members = true\n"+test.section+"\n")
			if err == nil || !strings.Contains(err.Error(), test.wantErr) || !strings.Contains(err.Error(), "Section cluster") {
				t.Errorf("Read() error = %v, want one for section cluster containing %q", err, test.wantErr)
			}
		})
	}
}
