package api

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"directmanager/internal/control"
	"directmanager/internal/engine"
	"directmanager/internal/rules"
	"directmanager/internal/state"
	"directmanager/internal/wireguard"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

const prefix = "/api/v1"

func id() string {
	raw := make([]byte, 16)
	rand.Read(raw)
	raw[6] = raw[6]&15 | 64
	raw[8] = raw[8]&63 | 128
	return fmt.Sprintf("%x-%x-%x-%x-%x", raw[:4], raw[4:6], raw[6:8], raw[8:10], raw[10:])
}
func read[T any](c *echo.Context) (T, error) {
	var data T
	dec := json.NewDecoder(http.MaxBytesReader(c.Response(), c.Request().Body, 2<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&data); err != nil {
		return data, errors.New("Invalid request body")
	}
	if dec.Decode(new(any)) != io.EOF {
		return data, errors.New("Expected one JSON object")
	}
	return data, nil
}
func bad(c *echo.Context, err error) error {
	return c.JSON(400, map[string]string{"error": err.Error()})
}
func done(c *echo.Context, err error) error {
	if err != nil {
		return bad(c, err)
	}
	return c.JSON(200, map[string]bool{"ok": true})
}
func missing(c *echo.Context) error { return c.JSON(404, map[string]string{"error": "Rule not found"}) }
func index(d state.Data, id string) int {
	return slices.IndexFunc(d.Rules, func(r rules.Rule) bool { return r.ID == id })
}

type geoStatus struct {
	Code    string    `json:"code"`
	IPv4    int       `json:"ipv4"`
	IPv6    int       `json:"ipv6"`
	Updated time.Time `json:"updated"`
	Next    time.Time `json:"next"`
}

func geo(d state.Data) []geoStatus {
	out := []geoStatus{}
	for code, record := range d.Geo {
		row := geoStatus{Code: code, Updated: record.Updated, Next: record.Updated.Add(24 * time.Hour)}
		for _, p := range record.Prefixes {
			if p.Addr().Is4() {
				row.IPv4++
			} else {
				row.IPv6++
			}
		}
		out = append(out, row)
	}
	slices.SortFunc(out, func(a, b geoStatus) int { return strings.Compare(a.Code, b.Code) })
	return out
}

func New(a *control.App) http.Handler {
	e := echo.New()
	e.Use(middleware.RequestID(), middleware.Recover())
	e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			c.Response().Header().Set("Cache-Control", "no-store")
			c.Response().Header().Set("X-Content-Type-Options", "nosniff")
			// Wails sends its virtual origin. Raw named-pipe clients send no Origin.
			origin := c.Request().Header.Get("Origin")
			if origin != "" && origin != "http://wails.localhost" && origin != "https://wails.localhost" {
				return c.JSON(403, map[string]string{"error": "Untrusted desktop origin"})
			}
			slog.Debug("API request", "method", c.Request().Method, "route", c.Request().URL.Path, "id", c.Response().Header().Get(echo.HeaderXRequestID))
			return next(c)
		}
	})
	get := func(path string, f func(state.Data, engine.Status) any) {
		e.GET(prefix+path, func(c *echo.Context) error { d, s := a.Snapshot(); return c.JSON(200, f(d, s)) })
	}
	get("/dashboard", func(d state.Data, s engine.Status) any {
		return map[string]any{"configuration": d, "engine": s, "geo": geo(d)}
	})
	get("/status", func(_ state.Data, s engine.Status) any { return s })
	get("/engine/status", func(_ state.Data, s engine.Status) any { return s })
	e.GET(prefix+"/statistics", func(c *echo.Context) error {
		stats, err := a.Statistics()
		if err != nil {
			return c.JSON(500, map[string]string{"error": "Could not read traffic history"})
		}
		return c.JSON(200, stats)
	})
	get("/rules", func(d state.Data, _ engine.Status) any { return rules.Sorted(d.Rules) })
	get("/countries", func(_ state.Data, _ engine.Status) any { return rules.Countries() })
	get("/countries/rules", func(d state.Data, _ engine.Status) any { return countryRules(d.Rules) })
	get("/wireguard/status", func(d state.Data, s engine.Status) any { return map[string]any{"selected": d.TunnelID, "engine": s} })
	get("/wireguard/tunnels", func(d state.Data, _ engine.Status) any { return d.Tunnels })
	get("/dns/settings", func(d state.Data, _ engine.Status) any { return d.DNS })
	get("/dns/status", func(d state.Data, s engine.Status) any {
		return map[string]any{"policy": d.DNS, "engine": s, "leakTest": "unverified"}
	})
	get("/settings", func(d state.Data, _ engine.Status) any {
		return map[string]any{"language": d.Language, "defaultOutbound": d.Default, "autoStart": d.AutoStart}
	})
	get("/logs", func(d state.Data, _ engine.Status) any { return d.Events })
	get("/logs/export", func(d state.Data, _ engine.Status) any { return d.Events })
	e.GET(prefix+"/changes", func(c *echo.Context) error {
		select {
		case <-a.Changes():
		case <-time.After(22 * time.Second):
		case <-c.Request().Context().Done():
		}
		return c.NoContent(204)
	})
	e.GET(prefix+"/rules/:id", func(c *echo.Context) error {
		d, _ := a.Snapshot()
		i := index(d, c.Param("id"))
		if i < 0 {
			return missing(c)
		}
		return c.JSON(200, d.Rules[i])
	})
	e.POST(prefix+"/rules/validate", func(c *echo.Context) error {
		input, err := read[rules.Rule](c)
		if err != nil {
			return bad(c, err)
		}
		r, err := rules.Normalize(input)
		if err != nil {
			return bad(c, err)
		}
		d, _ := a.Snapshot()
		if err = rules.Duplicate(d.Rules, r); err != nil {
			return bad(c, err)
		}
		return c.JSON(200, map[string]any{"rule": r, "conflicts": rules.Conflicts(d.Rules, r)})
	})
	saveRule := func(c *echo.Context) error {
		r, err := read[rules.Rule](c)
		if err != nil {
			return bad(c, err)
		}
		r, err = rules.Normalize(r)
		if err != nil {
			return bad(c, err)
		}
		create := c.Request().Method == "POST"
		r.ID = c.Param("id")
		message, status := "Rule updated", 200
		if create {
			r.ID = id()
			status = 201
			message = "Rule added"
		}
		err = a.Change(message, true, func(d *state.Data) error {
			if err := rules.Duplicate(d.Rules, r); err != nil {
				return err
			}
			r.UpdatedAt = time.Now().UTC()
			if create {
				r.CreatedAt = r.UpdatedAt
				d.Rules = append(d.Rules, r)
				return nil
			}
			i := index(*d, r.ID)
			if i < 0 {
				return errMissing
			}
			r.CreatedAt = d.Rules[i].CreatedAt
			d.Rules[i] = r
			return nil
		})
		if errors.Is(err, errMissing) {
			return missing(c)
		}
		if err != nil {
			return bad(c, err)
		}
		return c.JSON(status, r)
	}
	e.POST(prefix+"/rules", saveRule)
	e.PUT(prefix+"/rules/:id", saveRule)
	e.DELETE(prefix+"/rules/:id", func(c *echo.Context) error {
		err := a.Change("Rule deleted", true, func(d *state.Data) error {
			i := index(*d, c.Param("id"))
			if i < 0 {
				return errMissing
			}
			d.Rules = slices.Delete(d.Rules, i, i+1)
			return nil
		})
		if errors.Is(err, errMissing) {
			return missing(c)
		}
		return done(c, err)
	})
	e.PATCH(prefix+"/rules/:id/toggle", func(c *echo.Context) error {
		err := a.Change("Rule status changed", true, func(d *state.Data) error {
			i := index(*d, c.Param("id"))
			if i < 0 {
				return errMissing
			}
			d.Rules[i].Enabled = !d.Rules[i].Enabled
			d.Rules[i].UpdatedAt = time.Now().UTC()
			return nil
		})
		if errors.Is(err, errMissing) {
			return missing(c)
		}
		return done(c, err)
	})
	e.POST(prefix+"/rules/reorder", func(c *echo.Context) error {
		data, err := read[struct {
			Priorities map[string]int `json:"priorities"`
		}](c)
		if err != nil {
			return bad(c, err)
		}
		return done(c, a.Change("Rule priorities changed", true, func(d *state.Data) error {
			for id, p := range data.Priorities {
				i := index(*d, id)
				if i < 0 || p < 0 || p > 10000 {
					return errors.New("Invalid rule ID or priority")
				}
				d.Rules[i].Priority = p
				d.Rules[i].UpdatedAt = time.Now().UTC()
			}
			return nil
		}))
	})
	e.POST(prefix+"/rules/bulk", func(c *echo.Context) error {
		input, err := read[struct {
			IDs    []string `json:"ids"`
			Action string   `json:"action"`
		}](c)
		if err != nil {
			return bad(c, err)
		}
		if !slices.Contains([]string{"delete", "enable", "disable"}, input.Action) || len(input.IDs) == 0 {
			return bad(c, errors.New("Select rules and a valid operation"))
		}
		return done(c, a.Change("Bulk rule update", true, func(d *state.Data) error {
			for _, id := range input.IDs {
				if index(*d, id) < 0 {
					return errMissing
				}
			}
			if input.Action == "delete" {
				d.Rules = slices.DeleteFunc(d.Rules, func(r rules.Rule) bool { return slices.Contains(input.IDs, r.ID) })
				return nil
			}
			for i := range d.Rules {
				if slices.Contains(input.IDs, d.Rules[i].ID) {
					d.Rules[i].Enabled = input.Action == "enable"
					d.Rules[i].UpdatedAt = time.Now().UTC()
				}
			}
			return nil
		}))
	})
	imports(e, a)
	backupRoutes(e, a)
	e.PUT(prefix+"/countries/rules", func(c *echo.Context) error {
		proposed, err := read[[]rules.Rule](c)
		if err != nil {
			return bad(c, err)
		}
		return done(c, a.Change("Country policies updated", true, func(d *state.Data) error {
			old := countryRules(d.Rules)
			d.Rules = slices.DeleteFunc(d.Rules, func(r rules.Rule) bool { return r.Type == rules.Country })
			for _, r := range proposed {
				r.Type = rules.Country
				r, err = rules.Normalize(r)
				if err != nil {
					return err
				}
				r.ID = id()
				r.UpdatedAt = time.Now().UTC()
				r.CreatedAt = r.UpdatedAt
				for _, previous := range old {
					if previous.Match == r.Match {
						r.ID, r.CreatedAt = previous.ID, previous.CreatedAt
						break
					}
				}
				if err = rules.Duplicate(d.Rules, r); err != nil {
					return err
				}
				d.Rules = append(d.Rules, r)
			}
			return nil
		}))
	})
	e.POST(prefix+"/countries/update", func(c *echo.Context) error {
		input, err := read[struct {
			Country string `json:"country"`
		}](c)
		if err != nil {
			return bad(c, err)
		}
		ctx, cancel := contextWithTimeout(c, 65*time.Second)
		defer cancel()
		return done(c, a.Update(ctx, strings.ToUpper(input.Country)))
	})
	e.POST(prefix+"/wireguard/import", func(c *echo.Context) error {
		input, err := read[struct {
			Name   string `json:"name"`
			Config string `json:"config"`
		}](c)
		if err != nil {
			return bad(c, err)
		}
		profile, keys, err := wireguard.Parse(input.Name, input.Config)
		if err != nil {
			return bad(c, err)
		}
		defer clear(keys)
		profile.Secret, err = wireguard.Protect(keys)
		if err != nil {
			return bad(c, err)
		}
		profile.ID = id()
		err = a.Change("Imported WireGuard profile", false, func(d *state.Data) error {
			if len(d.Tunnels) >= 64 {
				return errors.New("The profile limit is 64")
			}
			d.Tunnels = append(d.Tunnels, profile)
			if d.TunnelID == "" {
				d.TunnelID = profile.ID
			}
			return nil
		})
		if err != nil {
			return bad(c, err)
		}
		return c.JSON(201, profile)
	})
	e.PUT(prefix+"/wireguard/selection", func(c *echo.Context) error {
		input, err := read[struct {
			ID string `json:"id"`
		}](c)
		if err != nil {
			return bad(c, err)
		}
		return done(c, a.Change("Selected WireGuard profile", true, func(d *state.Data) error {
			for _, t := range d.Tunnels {
				if t.ID == input.ID {
					d.TunnelID = input.ID
					return nil
				}
			}
			return errors.New("Unknown WireGuard profile")
		}))
	})
	for _, command := range []string{"start", "stop", "restart", "reload"} {
		e.POST(prefix+"/engine/"+command, func(c *echo.Context) error { return done(c, a.Command(command)) })
	}
	e.POST(prefix+"/wireguard/connect", func(c *echo.Context) error { return done(c, a.Command("start")) })
	e.POST(prefix+"/wireguard/disconnect", func(c *echo.Context) error { return done(c, a.Command("stop")) })
	e.PUT(prefix+"/dns/settings", func(c *echo.Context) error {
		dns, err := read[state.DNS](c)
		if err != nil {
			return bad(c, err)
		}
		if err = engine.ValidateDNS(dns); err != nil {
			return bad(c, err)
		}
		return done(c, a.Change("DNS policy updated", true, func(d *state.Data) error { d.DNS = dns; return nil }))
	})
	e.POST(prefix+"/dns/flush", func(c *echo.Context) error {
		return done(c, a.Command("flush-dns"))
	})
	diagnose := func(c *echo.Context) error {
		input, err := read[struct {
			Destination string `json:"destination"`
		}](c)
		if err != nil {
			return bad(c, err)
		}
		result, err := a.Diagnose(c.Request().Context(), strings.TrimSpace(input.Destination))
		if err != nil {
			return bad(c, err)
		}
		return c.JSON(200, result)
	}
	e.POST(prefix+"/diagnostics/route", diagnose)
	e.POST(prefix+"/diagnostics/dns", diagnose)
	e.GET(prefix+"/diagnostics/network", func(c *echo.Context) error {
		adapters, err := engine.Adapters()
		if err != nil {
			return c.JSON(503, map[string]string{"error": "Windows adapter information is unavailable"})
		}
		return c.JSON(200, adapters)
	})
	e.PUT(prefix+"/settings", func(c *echo.Context) error {
		input, err := read[struct {
			Language  string       `json:"language"`
			Default   rules.Action `json:"defaultOutbound"`
			AutoStart bool         `json:"autoStart"`
		}](c)
		if err != nil {
			return bad(c, err)
		}
		if (input.Language != "en" && input.Language != "fa") || !input.Default.Valid() {
			return bad(c, errors.New("Select a language and a default route"))
		}
		return done(c, a.Change("Settings updated", true, func(d *state.Data) error {
			d.Language, d.Default, d.AutoStart = input.Language, input.Default, input.AutoStart
			return nil
		}))
	})
	return e
}

var errMissing = errors.New("Rule not found")

func countryRules(all []rules.Rule) []rules.Rule {
	out := []rules.Rule{}
	for _, r := range all {
		if r.Type == rules.Country {
			out = append(out, r)
		}
	}
	return rules.Sorted(out)
}
