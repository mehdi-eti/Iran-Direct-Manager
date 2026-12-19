package control

import (
	"directmanager/internal/engine"
	"directmanager/internal/state"
	"log/slog"
	"time"
)

type Statistics struct {
	Total    int64              `json:"total"`
	VPN      int64              `json:"vpn"`
	Direct   int64              `json:"direct"`
	Download float64            `json:"download"`
	Upload   float64            `json:"upload"`
	Running  bool               `json:"running"`
	History  []state.TrafficDay `json:"history"`
}

// sampleTraffic is called with the application lock held. Failed writes are retried.
func (a *App) sampleTraffic(now time.Time) {
	source, ok := a.engine.(interface{ Traffic() engine.TrafficCounters })
	if !ok {
		return
	}
	c := source.Traffic()
	p := a.trafficLast
	delta := state.TrafficDay{Day: now.Local().Format("2006-01-02"), DirectUpload: c.DirectUpload - p.DirectUpload, DirectDownload: c.DirectDownload - p.DirectDownload, VPNUpload: c.VPNUpload - p.VPNUpload, VPNDownload: c.VPNDownload - p.VPNDownload}
	if delta.DirectUpload+delta.DirectDownload+delta.VPNUpload+delta.VPNDownload > 0 {
		if err := a.db.AddTraffic(delta); err != nil {
			slog.Error("traffic persistence failed", "error", err)
			a.trafficErr = err
			return
		}
	}
	a.trafficErr = nil
	if !a.trafficAt.IsZero() {
		seconds := now.Sub(a.trafficAt).Seconds()
		if seconds > 0 {
			a.trafficUpload = float64(delta.DirectUpload+delta.VPNUpload) / seconds
			a.trafficDownload = float64(delta.DirectDownload+delta.VPNDownload) / seconds
		}
	}
	a.trafficLast = c
	a.trafficAt = now
}
func (a *App) Statistics() (Statistics, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.trafficErr != nil {
		return Statistics{}, a.trafficErr
	}
	history, err := a.db.TrafficHistory()
	if err != nil {
		return Statistics{}, err
	}
	result := Statistics{History: history, Running: a.engine.Status().Running, Download: a.trafficDownload, Upload: a.trafficUpload}
	for _, d := range history {
		result.Direct += d.DirectDownload + d.DirectUpload
		result.VPN += d.VPNDownload + d.VPNUpload
	}
	result.Total = result.Direct + result.VPN
	return result, nil
}
