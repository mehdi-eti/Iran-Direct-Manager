package api

import (
	"errors"
	"net/http"
	"time"

	"directmanager/internal/control"
	"directmanager/internal/engine"
	"directmanager/internal/rules"
	"directmanager/internal/state"
	"github.com/labstack/echo/v5"
)

type backup struct {
	Version   int          `json:"version"`
	Rules     []rules.Rule `json:"rules"`
	Default   rules.Action `json:"defaultOutbound"`
	DNS       state.DNS    `json:"dns"`
	Language  string       `json:"language"`
	AutoStart bool         `json:"autoStart"`
}

func backupRoutes(e *echo.Echo, a *control.App) {
	e.GET(prefix+"/settings/backup", func(c *echo.Context) error {
		d, _ := a.Snapshot()
		return c.JSON(200, backup{Version: 1, Rules: d.Rules, Default: d.Default, DNS: d.DNS, Language: d.Language, AutoStart: d.AutoStart})
	})
	e.POST(prefix+"/settings/restore", func(c *echo.Context) error {
		incoming, err := read[backup](c)
		if err != nil {
			return bad(c, err)
		}
		if incoming.Version != 1 || !incoming.Default.Valid() || (incoming.Language != "en" && incoming.Language != "fa") || incoming.Rules == nil || len(incoming.Rules) > 10000 {
			return bad(c, errors.New("Invalid backup schema or preferences"))
		}
		if err = engine.ValidateDNS(incoming.DNS); err != nil {
			return bad(c, err)
		}
		normalized := make([]rules.Rule, 0, len(incoming.Rules))
		seen := make(map[string]bool, len(incoming.Rules))
		for _, row := range incoming.Rules {
			r, err := rules.Normalize(row)
			if err != nil {
				return bad(c, err)
			}
			if !uid.MatchString(r.ID) || seen[r.ID] {
				return bad(c, errors.New("Backup contains invalid or duplicate rule IDs"))
			}
			if err = rules.Duplicate(normalized, r); err != nil {
				return bad(c, err)
			}
			seen[r.ID] = true
			normalized = append(normalized, r)
		}
		return done(c, a.Change("Configuration backup restored", true, func(d *state.Data) error {
			d.Rules = normalized
			d.Default, d.DNS, d.Language, d.AutoStart = incoming.Default, incoming.DNS, incoming.Language, incoming.AutoStart
			return nil
		}))
	})
	e.GET(prefix+"/events", func(c *echo.Context) error {
		ctx := c.Request().Context()
		c.Response().Header().Set("Content-Type", "text/event-stream")
		controller := http.NewResponseController(c.Response())
		deadline := time.NewTimer(65 * time.Second)
		defer deadline.Stop()
		heartbeat := time.NewTicker(15 * time.Second)
		defer heartbeat.Stop()
		if _, err := c.Response().Write([]byte(": ready\n\n")); err != nil {
			return err
		}
		if err := controller.Flush(); err != nil {
			return err
		}
		for {
			var message string
			select {
			case <-ctx.Done():
				return nil
			case <-deadline.C:
				return nil
			case <-heartbeat.C:
				message = ": heartbeat\n\n"
			case <-a.Changes():
				message = "event: change\ndata: {}\n\n"
			}
			if _, err := c.Response().Write([]byte(message)); err != nil {
				return err
			}
			if err := controller.Flush(); err != nil {
				return err
			}
		}
	})
}
