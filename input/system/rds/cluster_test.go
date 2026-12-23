package rds

import (
	"errors"
	"io"
	"log"
	"slices"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	rdstypes "github.com/aws/aws-sdk-go-v2/service/rds/types"
	"github.com/pganalyze/collector/config"
	"github.com/pganalyze/collector/util"
)

var testLogger = &util.Logger{Destination: log.New(io.Discard, "", 0)}

func testInstance(status string, host string) *rdstypes.DBInstance {
	instance := &rdstypes.DBInstance{DBInstanceStatus: aws.String(status)}
	if host != "" {
		instance.Endpoint = &rdstypes.Endpoint{Address: aws.String(host), Port: aws.Int32(5432)}
	}
	return instance
}

func TestClusterMembers(t *testing.T) {
	cluster := &rdstypes.DBCluster{DBClusterMembers: []rdstypes.DBClusterMember{
		{DBInstanceIdentifier: aws.String("writer"), IsClusterWriter: aws.Bool(true)},
		{DBInstanceIdentifier: aws.String("reader"), IsClusterWriter: aws.Bool(false)},
		{DBInstanceIdentifier: aws.String("rebooting"), IsClusterWriter: aws.Bool(false)},
		{DBInstanceIdentifier: aws.String("new"), IsClusterWriter: aws.Bool(false)},
		{DBInstanceIdentifier: aws.String("old"), IsClusterWriter: aws.Bool(false)},
		{DBInstanceIdentifier: aws.String("no-endpoint"), IsClusterWriter: aws.Bool(false)},
	}}
	instances := map[string]*rdstypes.DBInstance{
		"writer":      testInstance("available", "writer.example.com"),
		"reader":      testInstance("available", "reader.example.com"),
		"rebooting":   testInstance("rebooting", "rebooting.example.com"),
		"new":         testInstance("creating", ""),
		"old":         testInstance("deleting", "old.example.com"),
		"no-endpoint": testInstance("available", ""),
	}
	getInstance := func(instanceID string) (*rdstypes.DBInstance, error) {
		return instances[instanceID], nil
	}

	got, err := clusterMembers(cluster, false, testLogger, getInstance)
	if err != nil {
		t.Fatalf("clusterMembers() failed: %s", err)
	}
	want := []config.ClusterMember{
		{ID: "writer", Host: "writer.example.com", Port: 5432, Writer: true},
		{ID: "reader", Host: "reader.example.com", Port: 5432},
		{ID: "rebooting", Host: "rebooting.example.com", Port: 5432},
	}
	if !slices.Equal(got, want) {
		t.Errorf("clusterMembers() = %+v, want %+v", got, want)
	}

	got, err = clusterMembers(cluster, true, testLogger, getInstance)
	if err != nil {
		t.Fatalf("clusterMembers() for readers only failed: %s", err)
	}
	if !slices.Equal(got, want[1:]) {
		t.Errorf("clusterMembers() for readers only = %+v, want %+v", got, want[1:])
	}
}

func TestClusterMembersWithoutInstances(t *testing.T) {
	got, err := clusterMembers(&rdstypes.DBCluster{}, false, testLogger, func(string) (*rdstypes.DBInstance, error) {
		return nil, errors.New("unexpected lookup")
	})
	if err != nil || len(got) != 0 {
		t.Errorf("clusterMembers() = %+v, %v, want no members and no error", got, err)
	}
}

func TestClusterMembersLookupError(t *testing.T) {
	cluster := &rdstypes.DBCluster{DBClusterMembers: []rdstypes.DBClusterMember{
		{DBInstanceIdentifier: aws.String("writer"), IsClusterWriter: aws.Bool(true)},
		{DBInstanceIdentifier: aws.String("reader"), IsClusterWriter: aws.Bool(false)},
	}}
	lookupErr := errors.New("not found")
	got, err := clusterMembers(cluster, false, testLogger, func(instanceID string) (*rdstypes.DBInstance, error) {
		if instanceID == "reader" {
			return nil, lookupErr
		}
		return testInstance("available", instanceID+".example.com"), nil
	})
	if err != nil {
		t.Fatalf("clusterMembers() failed for a single failed lookup: %s", err)
	}
	if len(got) != 2 || got[0].ID != "writer" || got[0].Host != "writer.example.com" || got[1].ID != "reader" || got[1].Host != "" {
		t.Errorf("clusterMembers() = %+v, want the writer with its host and the reader without one", got)
	}
}

func TestClusterMembersAllLookupsFail(t *testing.T) {
	cluster := &rdstypes.DBCluster{DBClusterMembers: []rdstypes.DBClusterMember{
		{DBInstanceIdentifier: aws.String("writer"), IsClusterWriter: aws.Bool(true)},
		{DBInstanceIdentifier: aws.String("reader"), IsClusterWriter: aws.Bool(false)},
	}}
	lookupErr := errors.New("access denied")
	got, err := clusterMembers(cluster, false, testLogger, func(string) (*rdstypes.DBInstance, error) {
		return nil, lookupErr
	})
	if !errors.Is(err, lookupErr) {
		t.Errorf("clusterMembers() error = %v, want it to wrap %v", err, lookupErr)
	}
	if got != nil {
		t.Errorf("clusterMembers() = %+v, want no members", got)
	}
}
