package engine

import (
	"errors"
	"fmt"
	"net"
	"testing"
	"time"

	"netfuse/internal/nics"
)

// An adapter that is unplugged and plugged back in keeps its name but can get a new interface index.
// The slot must follow it, or every pinned dial and counter read would use the dead index.
func TestUpdateRefreshesInterfaceIndex(t *testing.T) {
	nic := func(idx int) nics.Nic {
		return nics.Nic{Name: "usb0", Index: idx, IP: net.IPv4(10, 0, 0, 2), Weight: 1}
	}
	s := NewScheduler([]nics.Nic{nic(4)})
	sl := s.AcquireFor(Fam4, nil) // an open flow keeps the slot alive while the adapter is gone
	if sl == nil || sl.Index() != 4 {
		t.Fatalf("slot = %v, want index 4", sl)
	}
	s.Update(nil)
	s.Update([]nics.Nic{nic(9)})
	if got := sl.Index(); got != 9 {
		t.Fatalf("index after replug = %d, want 9", got)
	}
}

type flakyListener struct {
	net.Listener
	calls int
}

func (l *flakyListener) Accept() (net.Conn, error) {
	l.calls++
	if l.calls == 1 {
		return nil, errors.New("accept tcp: too many open files")
	}
	return nil, net.ErrClosed
}

// A transient accept error must not stop the proxy; only a closed listener does.
func TestServeSocks5SurvivesTransientAcceptError(t *testing.T) {
	l := &flakyListener{}
	err := ServeSocks5(l, NewBalancer(NewScheduler(nil)))
	if !errors.Is(err, net.ErrClosed) {
		t.Fatalf("err = %v, want net.ErrClosed", err)
	}
	if l.calls != 2 {
		t.Fatalf("Accept called %d times, want 2 (retry after the transient error)", l.calls)
	}
}

func tcpPair(t *testing.T) (a, b *net.TCPConn) {
	t.Helper()
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	ch := make(chan *net.TCPConn, 1)
	go func() { c, _ := ln.Accept(); tc, _ := c.(*net.TCPConn); ch <- tc }()
	c, err := net.Dial("tcp4", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return c.(*net.TCPConn), <-ch
}

// The client finishes sending and the server never answers its half-close: Relay must still end.
func TestRelayHalfCloseIsBounded(t *testing.T) {
	old := halfCloseIdleNs.Swap(int64(200 * time.Millisecond))
	defer halfCloseIdleNs.Store(old)

	s := NewScheduler([]nics.Nic{{Name: "a", Index: 0, IP: net.IPv4(127, 0, 0, 2), Weight: 1}})
	sl := s.AcquireFor(Fam4, nil)
	clientApp, clientRelay := tcpPair(t)
	upstreamRelay, upstreamSrv := tcpPair(t)
	t.Cleanup(func() { upstreamSrv.Close() })

	done := make(chan struct{})
	go func() { Relay(clientRelay, upstreamRelay, sl, Fam4, s); close(done) }()
	clientApp.CloseWrite()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("Relay still open long after the half-close; idle timeout missing")
	}
}

// Caps for unknown adapter names are bounded; a known adapter can always be capped.
func TestSetLimitBoundsUnknownNames(t *testing.T) {
	s := NewScheduler([]nics.Nic{{Name: "eth0", IP: net.IPv4(10, 0, 0, 2), Weight: 1}})
	for i := 0; i < 500; i++ {
		s.SetLimit(fmt.Sprintf("fake%d", i), 5)
	}
	if n := len(s.Limits()); n > maxLimits {
		t.Fatalf("%d caps kept, want at most %d", n, maxLimits)
	}
	s.SetLimit("eth0", 7)
	if s.Limits()["eth0"] != 7 {
		t.Fatal("cap for a known adapter was refused")
	}
}

// A replugged tether that gets the same address back must be probed again at once.
func TestReplugResetsProbeState(t *testing.T) {
	nic := func(idx int) nics.Nic {
		return nics.Nic{Name: "usb0", Index: idx, IP: net.IPv4(10, 0, 0, 2), Weight: 1}
	}
	s := NewScheduler([]nics.Nic{nic(4)})
	sl := s.AcquireFor(Fam4, nil)
	s.SetState(sl, Fam4, false)
	s.Update([]nics.Nic{nic(9)})
	if got := s.Snapshot()[0].State; got != "checking" {
		t.Fatalf("state after replug = %q, want checking", got)
	}
}

// One failed probe must not take a working link down; two in a row do.
func TestProbeNeedsTwoFailures(t *testing.T) {
	s := NewScheduler([]nics.Nic{{Name: "usb0", Index: 4, IP: net.IPv4(10, 0, 0, 2), Weight: 1}})
	sl := s.AcquireFor(Fam4, nil)
	for _, step := range []struct {
		up   bool
		want string
	}{{true, "up"}, {false, "up"}, {true, "up"}, {false, "up"}, {false, "no internet"}} {
		s.probeResult(sl, Fam4, step.up)
		if got := s.Snapshot()[0].State; got != step.want {
			t.Fatalf("after probe up=%v: state %q, want %q", step.up, got, step.want)
		}
	}
}
