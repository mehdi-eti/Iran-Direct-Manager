package geoip

import (
	"context"
	"net/netip"
	"os"
	"strings"
	"testing"
	"time"
)

func TestCorroboration(t *testing.T) {
	prefixes, err := parse(strings.NewReader("5.1.0.0/16\n"), false)
	if err != nil {
		t.Fatal(err)
	}
	approved, err := corroborate(prefixes, []string{"5.1.16.0/20"})
	if err != nil || len(approved) != 1 || approved[0] != netip.MustParsePrefix("5.1.16.0/20") {
		t.Fatalf("%v %v", approved, err)
	}
	if _, err = corroborate(prefixes, []string{"5.2.0.0/16"}); err == nil {
		t.Fatal("accepted contradictory networks")
	}
	if _, err = parse(strings.NewReader("0.0.0.0/0\n"), false); err == nil {
		t.Fatal("accepted a global default route")
	}
}
func TestIranSources(t *testing.T) {
	if os.Getenv("IDM_TEST_LIVE_GEOIP") != "1" {
		t.Skip("requires outbound HTTPS")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 65*time.Second)
	defer cancel()
	record, err := Fetch(ctx, "IR")
	if err != nil {
		t.Fatal(err)
	}
	var v4, v6 int
	for _, prefix := range record.Prefixes {
		if prefix.Addr().Is4() {
			v4++
		} else {
			v6++
		}
	}
	if v4 == 0 || v6 == 0 {
		t.Fatalf("expected dual-stack allocations, got %d IPv4 and %d IPv6", v4, v6)
	}
	t.Logf("corroborated %d IPv4 and %d IPv6 prefixes", v4, v6)
}
