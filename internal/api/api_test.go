package api

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"directmanager/internal/control"
	"directmanager/internal/engine"
	"directmanager/internal/state"
)

type mockRuntime struct{}

func (mockRuntime) Status() engine.Status { return engine.Status{} }
func (mockRuntime) Check([]byte) error    { return nil }
func (mockRuntime) Start([]byte) error    { return nil }
func (mockRuntime) Stop() error           { return nil }

func TestRulesAndOrigin(t *testing.T) {
	db, err := state.Open(filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	app, err := control.New(db, mockRuntime{})
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	handler := New(app)
	post := func(origin, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, prefix+"/rules", strings.NewReader(body))
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	data := `{"name":"Private network","type":"cidr","match":"10.0.0.2/24","action":"direct","enabled":true,"priority":99}`
	if w := post("https://example.com", data); w.Code != 403 {
		t.Fatalf("origin: %d", w.Code)
	}
	if w := post("", data); w.Code != 201 || !strings.Contains(w.Body.String(), "10.0.0.0/24") {
		t.Fatalf("create: %d %s", w.Code, w.Body.String())
	}
	if w := post("", data); w.Code != 400 {
		t.Fatalf("duplicate: %d", w.Code)
	}
	if w := post("", data+"{}"); w.Code != 400 {
		t.Fatalf("trailing data: %d", w.Code)
	}
}
func TestCSVRuleTextRoundTrip(t *testing.T) {
	for _, text := range []string{"Example", "=1+1", "'+11", "  +forecast", "\tcolumn", "Description\ncontinued"} {
		escaped := csvEscape(text)
		if csvUnescape(escaped) != text {
			t.Errorf("round trip failed for %q", text)
		}
		if strings.HasPrefix(text, "=") && !strings.HasPrefix(escaped, "'") {
			t.Errorf("formula field was not escaped")
		}
	}
}
func TestImportRetainsValidRowsAfterMalformedFields(t *testing.T) {
	input := `[{"name":"bad","enabled":"yes"},{"name":"v6","type":"ip","match":"2001:db8::1","action":"vpn","enabled":true}]`
	parsed, err := parseImport("json", input)
	if err != nil {
		t.Fatal(err)
	}
	rows, valid := preview(nil, parsed)
	if len(rows) != 2 || rows[0].Error == "" || len(valid) != 1 || valid[0].Match != "2001:db8::1" {
		t.Fatalf("unexpected preview: %+v", rows)
	}
}
