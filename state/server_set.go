package state

import (
	"slices"
	"sync"

	"github.com/pganalyze/collector/config"
)

// ServerSet holds the servers that are currently being monitored.
//
// Servers can be added and removed while collection is running, so callers
// should call Current for each unit of work instead of keeping an earlier
// result around.
type ServerSet struct {
	mutex sync.RWMutex
	// Replaced (never modified in place) on every change, so that slices
	// handed out by Current stay valid without holding the mutex
	servers []*Server
}

func NewServerSet(servers []*Server) *ServerSet {
	return &ServerSet{servers: slices.Clone(servers)}
}

// Current returns the servers in the set at the time of the call. The result
// is not affected by later changes to the set, and must not be modified.
func (s *ServerSet) Current() []*Server {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	return s.servers
}

// Find returns the server with the given identifier, or nil if there is none.
func (s *ServerSet) Find(identifier config.ServerIdentifier) *Server {
	servers := s.Current()
	idx := slices.IndexFunc(servers, func(server *Server) bool {
		return server.Config.Identifier == identifier
	})
	if idx == -1 {
		return nil
	}
	return servers[idx]
}

// Add adds a server to the set. It returns false, and leaves the set
// unchanged, if the set already has a server with the same identifier.
func (s *ServerSet) Add(server *Server) bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if slices.ContainsFunc(s.servers, func(existing *Server) bool {
		return existing.Config.Identifier == server.Config.Identifier
	}) {
		return false
	}
	s.servers = append(slices.Clone(s.servers), server)
	return true
}

// Remove removes the server with the given identifier from the set and
// returns it, or returns nil if there is none.
func (s *ServerSet) Remove(identifier config.ServerIdentifier) *Server {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	idx := slices.IndexFunc(s.servers, func(server *Server) bool {
		return server.Config.Identifier == identifier
	})
	if idx == -1 {
		return nil
	}
	removed := s.servers[idx]
	s.servers = slices.Delete(slices.Clone(s.servers), idx, idx+1)
	return removed
}
