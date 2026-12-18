package control

import (
	"encoding/json"
	"errors"
	"net/netip"
	"path/filepath"
	"testing"

	"directmanager/internal/engine"
	"directmanager/internal/rules"
	"directmanager/internal/state"
	"directmanager/internal/wireguard"
)

type simulatedRuntime struct {
	running  bool
	failNext bool
	starts   int
}

func (s *simulatedRuntime) Status() engine.Status {
	return engine.Status{Running: s.running, TUN: s.running}
}
func (s *simulatedRuntime) Check([]byte) error { return nil }
func (s *simulatedRuntime) Start([]byte) error {
	s.starts++
	if s.failNext {
		s.failNext = false
		return errors.New("simulated start failure")
	}
	s.running = true
	return nil
}
func (s *simulatedRuntime) Stop() error { s.running = false; return nil }
func TestRollbackRestoresCommittedPolicy(t *testing.T) {
	db, err := state.Open(filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	runtime := &simulatedRuntime{}
	app, err := New(db, runtime)
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	plain, err := json.Marshal(wireguard.Keys{Private: "test"})
	if err != nil {
		t.Fatal(err)
	}
	secret, err := wireguard.Protect(plain)
	if err != nil {
		t.Fatal(err)
	}
	err = app.Change("fixture", false, func(d *state.Data) error {
		d.TunnelID = "fixture"
		d.Tunnels = append(d.Tunnels, state.Tunnel{ID: "fixture", DNS: []string{"10.0.0.1"}, Secret: secret})
		d.Geo["IR"] = state.Geo{Prefixes: []netip.Prefix{netip.MustParsePrefix("5.1.0.0/16")}}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if err = app.Command("start"); err != nil {
		t.Fatal(err)
	}
	runtime.failNext = true
	err = app.Change("update", true, func(d *state.Data) error { d.Default = rules.Direct; return nil })
	if err == nil {
		t.Fatal("failed activation must be reported")
	}
	stateAfter, status := app.Snapshot()
	persisted, e := db.Load()
	if e != nil || stateAfter.Default != rules.VPN || persisted.Default != rules.VPN || !status.Running || runtime.starts != 3 {
		t.Fatalf("rollback inconsistent: policy=%v persisted=%v starts=%v status=%v err=%v", stateAfter.Default, persisted.Default, runtime.starts, status, e)
	}
}
