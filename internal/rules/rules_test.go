package rules

import (
	"net/netip"
	"testing"
)

func TestNormalizeAndMatch(t *testing.T) {
	for _, test := range []struct {
		kind      Kind
		raw, want string
	}{
		{Suffix, "*.BÜCHER.DE.", "xn--bcher-kva.de"},
		{Domain, "Example.COM.", "example.com"},
		{IP, "::ffff:8.8.8.8", "8.8.8.8"},
		{CIDR, "2001:db8::ff/32", "2001:db8::/32"},
	} {
		r, err := Normalize(Rule{Name: "test", Type: test.kind, Match: test.raw, Action: VPN})
		if err != nil || r.Match != test.want {
			t.Fatalf("%v: %s (%v)", test, r.Match, err)
		}
	}
	for _, raw := range []string{"https://example.com", "bad..example.com", "bad_host.com", "8.8.8.8"} {
		if _, err := Host(raw); err == nil {
			t.Fatalf("accepted %q", raw)
		}
	}
	for _, host := range []string{"bank.ir", "www.bank.ir", "foobank.ir"} {
		exact := Matches(Rule{Type: Domain, Match: "bank.ir"}, host, netip.Addr{}, nil)
		suffix := Matches(Rule{Type: Suffix, Match: "bank.ir"}, host, netip.Addr{}, nil)
		if exact != (host == "bank.ir") || suffix != (host != "foobank.ir") {
			t.Fatalf("incorrect domain matches for %s", host)
		}
	}
}
func TestPriorityAndConflict(t *testing.T) {
	host := Rule{ID: "a", Type: IP, Match: "8.8.8.8", Enabled: true, Action: Direct}
	rangeRule := Rule{ID: "b", Type: CIDR, Match: "8.8.8.0/24", Priority: 999, Enabled: true, Action: VPN}
	if sorted := Sorted([]Rule{rangeRule, host}); sorted[0] != host {
		t.Fatal("IP exact must win")
	}
	if conflict := Conflicts([]Rule{rangeRule}, host); len(conflict) != 1 {
		t.Fatal("missing IP overlap")
	}
	if Duplicate([]Rule{host}, Rule{ID: "x", Type: IP, Match: host.Match}) == nil {
		t.Fatal("missing duplicate")
	}
	index := map[string][]netip.Prefix{"IR": {netip.MustParsePrefix("2001:db8::/32")}}
	if !Matches(Rule{Type: Country, Match: "IR"}, "", netip.MustParseAddr("2001:db8::1"), index) {
		t.Fatal("country v6 match missing")
	}
}
