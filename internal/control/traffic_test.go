package control

import (
	"directmanager/internal/engine"
	"directmanager/internal/state"
	"path/filepath"
	"testing"
	"time"
)

type trafficRuntime struct {
	simulatedRuntime
	counters engine.TrafficCounters
}

func (r *trafficRuntime) Traffic() engine.TrafficCounters { return r.counters }
func TestTrafficSamplesPersistAndAccumulate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.db")
	db, err := state.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	runtime := &trafficRuntime{}
	app, err := New(db, runtime)
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, 1, 1, 12, 0, 0, 0, time.Local)
	app.sampleTraffic(start)
	runtime.counters = engine.TrafficCounters{DirectUpload: 100, DirectDownload: 200, VPNUpload: 300, VPNDownload: 400}
	app.sampleTraffic(start.Add(time.Second))
	stats, err := app.Statistics()
	if err != nil {
		t.Fatal(err)
	}
	if stats.Total != 1000 || stats.Direct != 300 || stats.VPN != 700 || stats.Upload != 400 || stats.Download != 600 {
		t.Fatalf("unexpected stats: %+v", stats)
	}
	runtime.counters.VPNDownload += 50
	app.sampleTraffic(start.Add(24 * time.Hour))
	if err = app.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = state.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	history, err := db.TrafficHistory()
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 2 || history[0].VPNDownload != 50 || history[1].VPNDownload != 400 {
		t.Fatalf("unexpected history: %+v", history)
	}
}
