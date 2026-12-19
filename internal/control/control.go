package control

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/netip"
	"slices"
	"sync"
	"time"

	"directmanager/internal/engine"
	"directmanager/internal/geoip"
	"directmanager/internal/rules"
	"directmanager/internal/state"
)

type Runtime interface {
	Status() engine.Status
	Check([]byte) error
	Start([]byte) error
	Stop() error
}
type App struct {
	mu                             sync.Mutex
	update                         sync.Mutex
	db                             *state.Store
	data                           state.Data
	engine                         Runtime
	revision                       chan struct{}
	wantRouting                    bool
	trafficLast                    engine.TrafficCounters
	trafficAt                      time.Time
	trafficUpload, trafficDownload float64
	trafficErr                     error
}

func New(db *state.Store, runtime Runtime) (*App, error) {
	d, e := db.Load()
	if e != nil {
		return nil, e
	}
	return &App{db: db, data: d, engine: runtime, revision: make(chan struct{})}, nil
}
func copyData(d state.Data) state.Data {
	d.Rules = slices.Clone(d.Rules)
	d.Tunnels = slices.Clone(d.Tunnels)
	d.Events = slices.Clone(d.Events)
	index := make(map[string]state.Geo, len(d.Geo))
	for k, v := range d.Geo {
		index[k] = v
	}
	d.Geo = index
	return d
}
func (a *App) Snapshot() (state.Data, engine.Status) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return copyData(a.data), a.engine.Status()
}
func (a *App) Changes() <-chan struct{} {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.revision
}
func (a *App) changed() { close(a.revision); a.revision = make(chan struct{}) }
func (a *App) save(next state.Data, message string) error {
	next.Events = append(next.Events, state.Event{At: time.Now().UTC(), Message: message})
	if len(next.Events) > 1000 {
		next.Events = slices.Clone(next.Events[len(next.Events)-1000:])
	}
	if err := a.db.Save(next); err != nil {
		slog.Error("configuration persistence failed")
		return errors.New("Could not save local state")
	}
	a.data = next
	a.changed()
	slog.Info(message)
	return nil
}
func (a *App) Change(message string, network bool, mutate func(*state.Data) error) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	next := copyData(a.data)
	if err := mutate(&next); err != nil {
		return err
	}
	if !network || !a.engine.Status().Running {
		return a.save(next, message)
	}
	return a.replace(next, message, false)
}
func (a *App) replace(next state.Data, message string, force bool) error {
	candidate, err := engine.Plan(next)
	if err != nil {
		return err
	}
	defer clear(candidate)
	previous, err := engine.Plan(a.data)
	if err != nil {
		return err
	}
	defer clear(previous)
	if !force && bytes.Equal(candidate, previous) {
		return a.save(next, message)
	}
	if err = a.engine.Check(candidate); err != nil {
		return err
	}
	if err = a.engine.Stop(); err != nil {
		a.changed()
		return err
	}
	err = a.engine.Start(candidate)
	if err == nil {
		err = a.save(next, message)
	}
	if err == nil {
		return nil
	}
	_ = a.engine.Stop()
	if restore := a.engine.Start(previous); restore != nil {
		_ = a.save(a.data, "Routing update failed and the previous engine could not restart")
		a.changed()
		return fmt.Errorf("%w. Previous engine could not restart", err)
	}
	_ = a.save(a.data, "Routing update failed. Previous configuration restored")
	a.changed()
	return err
}
func (a *App) Command(command string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	switch command {
	case "flush-dns":
		resolver, ok := a.engine.(interface{ FlushDNS() error })
		if !ok {
			return errors.New("The routing engine resolver is unavailable")
		}
		if err := resolver.FlushDNS(); err != nil {
			return err
		}
		return a.save(a.data, "Cleared the routing engine DNS cache")
	case "stop":
		a.wantRouting = false
		if err := a.engine.Stop(); err != nil {
			a.changed()
			return err
		}
		return a.save(a.data, "Routing stopped")
	case "start", "restart", "reload":
		if a.engine.Status().Running {
			a.wantRouting = true
			if command == "start" {
				return nil
			}
			return a.replace(a.data, "Routing engine restarted", true)
		}
		if err := a.start(); err != nil {
			return err
		}
		a.wantRouting = true
		return nil
	default:
		return errors.New("Unknown engine command")
	}
}
func (a *App) start() error {
	cfg, err := engine.Plan(a.data)
	if err != nil {
		return err
	}
	defer clear(cfg)
	if err = a.engine.Check(cfg); err != nil {
		return err
	}
	if err = a.engine.Start(cfg); err != nil {
		return err
	}
	if err = a.save(a.data, "Routing engine started"); err != nil {
		_ = a.engine.Stop()
		return err
	}
	return nil
}
func (a *App) recoverTUN() {
	a.mu.Lock()
	defer a.mu.Unlock()
	status := a.engine.Status()
	if !a.wantRouting || status.TUN {
		return
	}
	var err error
	if status.Running {
		err = a.replace(a.data, "Routing engine recovered", true)
	} else {
		err = a.start()
	}
	if err != nil {
		slog.Warn("TUN recovery failed")
	}
}
func (a *App) Close() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	err := a.engine.Stop()
	a.sampleTraffic(time.Now())
	return errors.Join(err, a.trafficErr, a.db.Close())
}
func (a *App) AutoStart() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.data.AutoStart {
		return
	}
	a.wantRouting = true
	if err := a.start(); err != nil {
		_ = a.save(a.data, "Automatic routing start failed: "+err.Error())
	}
}
func (a *App) Update(ctx context.Context, code string) error {
	if !a.update.TryLock() {
		return errors.New("A country database update is already running")
	}
	defer a.update.Unlock()
	record, err := geoip.Fetch(ctx, code)
	if err != nil {
		return err
	}
	return a.Change("Updated country data for "+code, true, func(d *state.Data) error {
		d.Geo[code] = record
		return nil
	})
}
func (a *App) Background(ctx context.Context) {
	refresh := time.NewTicker(time.Minute)
	defer refresh.Stop()
	traffic := time.NewTicker(time.Second)
	defer traffic.Stop()
	trafficDone := make(chan struct{})
	go func() {
		defer close(trafficDone)
		for {
			select {
			case <-ctx.Done():
				return
			case <-traffic.C:
				a.mu.Lock()
				a.sampleTraffic(time.Now())
				a.mu.Unlock()
			}
		}
	}()
	defer func() { <-trafficDone }()
	retry := make(map[string]time.Time)
	delays := make(map[string]time.Duration)
	var lastNetwork string
	var nextHealth time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case <-refresh.C:
			adapters, err := engine.Adapters()
			if err == nil {
				encoded, _ := json.Marshal(adapters)
				if lastNetwork != "" && lastNetwork != string(encoded) {
					a.mu.Lock()
					a.changed()
					a.mu.Unlock()
				}
				lastNetwork = string(encoded)
			}
			d, status := a.Snapshot()
			if !status.TUN && time.Now().After(nextHealth) {
				a.recoverTUN()
				nextHealth = time.Now().Add(5 * time.Minute)
			}
			for _, r := range d.Rules {
				if r.Type != rules.Country || !r.Enabled || time.Since(d.Geo[r.Match].Updated) < 24*time.Hour || time.Now().Before(retry[r.Match]) {
					continue
				}
				if a.Update(ctx, r.Match) != nil {
					delay := max(5*time.Minute, delays[r.Match]*2)
					delay = min(6*time.Hour, delay)
					delays[r.Match], retry[r.Match] = delay, time.Now().Add(delay)
				} else {
					delete(delays, r.Match)
					delete(retry, r.Match)
				}
				break
			}
		}
	}
}

type Decision struct {
	IP        string       `json:"ip,omitempty"`
	Countries []string     `json:"countries"`
	Action    rules.Action `json:"action"`
	Rule      *rules.Rule  `json:"rule,omitempty"`
	Reason    string       `json:"reason"`
}
type Diagnostic struct {
	Destination string     `json:"destination"`
	Resolved    []Decision `json:"resolved"`
	DNS         string     `json:"dns"`
	Actual      string     `json:"actual"`
}

func (a *App) Diagnose(ctx context.Context, input string) (Diagnostic, error) {
	s, _ := a.Snapshot()
	result := Diagnostic{Resolved: []Decision{}, Actual: "unobserved"}
	host := ""
	addresses := []netip.Addr{}
	if ip, err := netip.ParseAddr(input); err == nil && ip.Zone() == "" {
		result.Destination = ip.Unmap().String()
		addresses = append(addresses, ip.Unmap())
		result.DNS = "IP literal"
	} else {
		var err error
		host, err = rules.Host(input)
		if err != nil {
			return result, err
		}
		result.Destination = host
		query, cancel := context.WithTimeout(ctx, 4*time.Second)
		defer cancel()
		ips, source, err := a.lookup(query, host)
		if err == nil {
			addresses = ips
			result.DNS = source
		} else {
			result.DNS = source + " returned no addresses"
		}
	}
	if len(addresses) == 0 {
		addresses = append(addresses, netip.Addr{})
	}
	index := state.GeoIndex(s)
	ordered := rules.Sorted(s.Rules)
	for _, ip := range addresses {
		ip = ip.Unmap()
		row := Decision{Countries: []string{}, Action: s.Default, Reason: "default"}
		if ip.IsValid() {
			row.IP = ip.String()
		}
		for code, list := range index {
			for _, p := range list {
				if p.Contains(ip) {
					row.Countries = append(row.Countries, code)
					break
				}
			}
		}
		slices.Sort(row.Countries)
		for _, r := range ordered {
			if r.Enabled && rules.Matches(r, host, ip, index) {
				row.Action = r.Action
				row.Rule = &r
				row.Reason = "first-matching-rule"
				break
			}
		}
		result.Resolved = append(result.Resolved, row)
	}
	return result, nil
}
func (a *App) lookup(ctx context.Context, host string) ([]netip.Addr, string, error) {
	a.mu.Lock()
	if resolver, ok := a.engine.(interface {
		Lookup(context.Context, string) ([]netip.Addr, error)
	}); ok && a.engine.Status().Running {
		defer a.mu.Unlock()
		ips, err := resolver.Lookup(ctx, host)
		return ips, "sing-box resolver", err
	}
	a.mu.Unlock()
	ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	return ips, "Windows resolver", err
}
