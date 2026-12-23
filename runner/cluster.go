package runner

import (
	"context"
	"sync"

	"github.com/pganalyze/collector/config"
	"github.com/pganalyze/collector/state"
	"github.com/pganalyze/collector/util"
)

// cluster keeps the monitored servers in line with the members of one
// configured database cluster.
type cluster struct {
	config config.ClusterConfig

	// Members keep running after the refresh that added them, so their work
	// can't use the context of that refresh
	runCtx context.Context

	discover func(ctx context.Context, cluster config.ClusterConfig, logger *util.Logger) ([]config.ClusterMember, error)
	// Called for a member that is added while the collector is already running
	checkStatus func(ctx context.Context, server *state.Server)
	start       func(ctx context.Context, server *state.Server)

	mutex   sync.Mutex
	members map[string]*clusterMember
}

type clusterMember struct {
	server *state.Server
	writer bool
	// Not set until the member's server is started
	stop context.CancelFunc
}

// refresh looks up the members of the cluster, and adds and removes servers
// in the set to match. If the lookup fails, the servers are left as they are.
//
// With start set, servers for new members are started right away. Otherwise
// they are started by a later call to startMembers.
func (c *cluster) refresh(ctx context.Context, serverSet *state.ServerSet, opts state.CollectionOpts, logger *util.Logger, start bool) error {
	logger = logger.WithPrefix(c.config.SectionName)

	discovered, err := c.discover(ctx, c.config, logger)

	c.mutex.Lock()
	defer c.mutex.Unlock()

	if err != nil {
		if len(c.members) == 0 {
			logger.PrintError("Could not look up cluster members: %s", err)
		} else {
			logger.PrintError("Could not look up cluster members, keeping the %d currently monitored: %s", len(c.members), err)
		}
		return err
	}

	discoveredIDs := make(map[string]bool)
	for _, member := range discovered {
		discoveredIDs[member.ID] = true
	}
	for id, member := range c.members {
		if discoveredIDs[id] {
			continue
		}
		if member.stop != nil {
			member.stop()
		}
		serverSet.Remove(member.server.Config.Identifier)
		shutdownServerConfig(c.runCtx, member.server.Config, logger)
		delete(c.members, id)
		logger.PrintInfo("Stopped monitoring %s, since it is no longer a member of the cluster", id)
	}

	for _, discoveredMember := range discovered {
		if member, exists := c.members[discoveredMember.ID]; exists {
			member.writer = discoveredMember.Writer
			if discoveredMember.LookupError != nil {
				logger.PrintWarning("Could not look up cluster member %s, continuing to monitor it: %s", discoveredMember.ID, discoveredMember.LookupError)
			}
			continue
		}
		if discoveredMember.LookupError != nil {
			logger.PrintWarning("Could not look up cluster member %s, not monitoring it for now: %s", discoveredMember.ID, discoveredMember.LookupError)
			continue
		}

		memberConfig := c.config.MemberConfig(discoveredMember)
		if existing := serverSet.Find(memberConfig.Identifier); existing != nil {
			logger.PrintWarning("Not monitoring cluster member %s, since it is already monitored by section %s", discoveredMember.ID, existing.Config.SectionName)
			continue
		}
		member := &clusterMember{
			server: state.MakeServer(initServerConfig(c.runCtx, memberConfig, logger), opts.TestRun),
			writer: discoveredMember.Writer,
		}
		// Collection picks up the server once it is in the set, and relies on
		// what starting the server sets up
		if start {
			c.checkStatus(ctx, member.server)
			c.startMember(member)
		}
		serverSet.Add(member.server)
		c.members[discoveredMember.ID] = member
		logger.PrintInfo("Monitoring cluster member %s", discoveredMember.ID)
	}

	return nil
}

func (c *cluster) startMember(member *clusterMember) {
	memberCtx, cancel := context.WithCancel(c.runCtx)
	member.stop = cancel
	c.start(memberCtx, member.server)
}

// startMembers starts the servers of all members that are not started yet.
func (c *cluster) startMembers() {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	for _, member := range c.members {
		if member.stop == nil {
			c.startMember(member)
		}
	}
}

func (c *cluster) memberCount() int {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	return len(c.members)
}

// writerServer returns the server of the cluster's writer, or nil if no writer
// is currently monitored.
func (c *cluster) writerServer() *state.Server {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	for _, member := range c.members {
		if member.writer {
			return member.server
		}
	}
	return nil
}

// shutdown releases the resources held by the configs of the members' servers.
func (c *cluster) shutdown(logger *util.Logger) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	for _, member := range c.members {
		shutdownServerConfig(c.runCtx, member.server.Config, logger)
	}
}

// refreshClusters refreshes all clusters, and returns whether that worked for
// all of them.
func refreshClusters(ctx context.Context, clusters []*cluster, serverSet *state.ServerSet, opts state.CollectionOpts, logger *util.Logger, start bool) bool {
	allSuccessful := true
	for _, c := range clusters {
		if err := c.refresh(ctx, serverSet, opts, logger, start); err != nil {
			allSuccessful = false
		}
	}
	return allSuccessful
}

// findServerForSection returns the server to use for a command that takes a
// config section name. For a cluster section this is the cluster's writer.
func findServerForSection(servers []*state.Server, clusters []*cluster, sectionName string) *state.Server {
	for _, c := range clusters {
		if c.config.SectionName == sectionName {
			return c.writerServer()
		}
	}

	var matchingServer *state.Server
	for _, server := range servers {
		if server.Config.SectionName == sectionName {
			matchingServer = server
		}
	}
	return matchingServer
}
