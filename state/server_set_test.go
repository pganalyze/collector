package state

import (
	"slices"
	"sync"
	"testing"

	"github.com/pganalyze/collector/config"
)

func makeTestServer(systemID string) *Server {
	return MakeServer(config.ServerConfig{
		SectionName: systemID,
		Identifier:  config.ServerIdentifier{SystemID: systemID},
	}, false)
}

func systemIDs(servers []*Server) []string {
	ids := make([]string, 0, len(servers))
	for _, server := range servers {
		ids = append(ids, server.Config.Identifier.SystemID)
	}
	return ids
}

func TestServerSetCurrent(t *testing.T) {
	input := []*Server{makeTestServer("a"), makeTestServer("b")}
	set := NewServerSet(input)

	if got := systemIDs(set.Current()); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("Current() = %v, want [a b]", got)
	}

	input[0] = makeTestServer("c")
	if got := systemIDs(set.Current()); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("Current() after modifying the input slice = %v, want [a b]", got)
	}
}

func TestServerSetFind(t *testing.T) {
	b := makeTestServer("b")
	set := NewServerSet([]*Server{makeTestServer("a"), b})

	if got := set.Find(config.ServerIdentifier{SystemID: "b"}); got != b {
		t.Errorf("Find(b) = %v, want server b", got)
	}
	if got := set.Find(config.ServerIdentifier{SystemID: "missing"}); got != nil {
		t.Errorf("Find(missing) = %v, want nil", got)
	}
}

func TestServerSetAdd(t *testing.T) {
	a := makeTestServer("a")
	set := NewServerSet([]*Server{a})
	before := set.Current()

	if !set.Add(makeTestServer("b")) {
		t.Errorf("Add(b) = false, want true")
	}
	if got := systemIDs(set.Current()); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("Current() after Add(b) = %v, want [a b]", got)
	}
	if got := systemIDs(before); !slices.Equal(got, []string{"a"}) {
		t.Errorf("earlier Current() result after Add(b) = %v, want [a]", got)
	}

	if set.Add(makeTestServer("a")) {
		t.Errorf("Add(a) with a already present = true, want false")
	}
	if got := set.Find(config.ServerIdentifier{SystemID: "a"}); got != a {
		t.Errorf("Find(a) after rejected Add = %v, want the original server", got)
	}
}

func TestServerSetRemove(t *testing.T) {
	a := makeTestServer("a")
	set := NewServerSet([]*Server{a, makeTestServer("b"), makeTestServer("c")})
	before := set.Current()

	if got := set.Remove(config.ServerIdentifier{SystemID: "a"}); got != a {
		t.Errorf("Remove(a) = %v, want server a", got)
	}
	if got := systemIDs(set.Current()); !slices.Equal(got, []string{"b", "c"}) {
		t.Errorf("Current() after Remove(a) = %v, want [b c]", got)
	}
	if got := systemIDs(before); !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Errorf("earlier Current() result after Remove(a) = %v, want [a b c]", got)
	}

	if got := set.Remove(config.ServerIdentifier{SystemID: "a"}); got != nil {
		t.Errorf("Remove(a) with a already removed = %v, want nil", got)
	}
}

// Meant to be run with the race detector
func TestServerSetConcurrentUse(t *testing.T) {
	set := NewServerSet([]*Server{makeTestServer("a")})
	b := makeTestServer("b")

	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				set.Add(b)
				set.Remove(b.Config.Identifier)
			}
		}()
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				for _, server := range set.Current() {
					_ = server.Config.SectionName
				}
			}
		}()
	}
	wg.Wait()
}
