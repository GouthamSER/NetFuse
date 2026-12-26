package engine

import (
	"net"
	"testing"
	"time"

	"netfuse/internal/nics"
)

func TestBackupOnlyUsedWhenPrimaryDown(t *testing.T) {
	s := NewScheduler([]nics.Nic{
		{Name: "wifi", Index: 1, IP: net.IPv4(10, 0, 0, 2), Weight: 1},
		{Name: "phone", Index: 2, IP: net.IPv4(10, 0, 1, 2), Weight: 1},
	})
	s.SetBackup("phone", true)
	for range 10 {
		if sl := s.AcquireFor(Fam4, nil); sl.Name != "wifi" {
			t.Fatalf("got %s, want wifi", sl.Name)
		}
	}
	wifi := s.slots[0]
	s.SetState(wifi, Fam4, false)
	if sl := s.AcquireFor(Fam4, nil); sl.Name != "phone" {
		t.Fatalf("wifi down: got %s, want phone", sl.Name)
	}
	s.SetState(wifi, Fam4, true)
	if sl := s.AcquireFor(Fam4, nil); sl.Name != "wifi" {
		t.Fatalf("wifi back: got %s, want wifi", sl.Name)
	}
}

// An idle backup carries nothing, so it must not stop the others from being auto-weighted.
func TestBackupDoesNotBlockAutoWeight(t *testing.T) {
	s := NewScheduler([]nics.Nic{
		{Name: "wifi", Index: 1, IP: net.IPv4(10, 0, 0, 2), Weight: 1},
		{Name: "lan", Index: 2, IP: net.IPv4(10, 0, 1, 2), Weight: 1},
		{Name: "phone", Index: 3, IP: net.IPv4(10, 0, 2, 2), Weight: 1},
	})
	s.SetAuto(true)
	s.SetBackup("phone", true)
	s.slots[0].bytesIn[Fam4].Store(4_000_000)
	s.slots[1].bytesIn[Fam4].Store(1_000_000)
	s.Tick(time.Second)
	if a, b := s.slots[0].weight[Fam4], s.slots[1].weight[Fam4]; a != 1 || b != 0.25 {
		t.Fatalf("weights = %v, %v, want 1, 0.25", a, b)
	}
}
