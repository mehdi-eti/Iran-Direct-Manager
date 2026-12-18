package engine

import (
	"encoding/base64"
	"net/netip"
	"strings"
	"testing"
	"time"

	"directmanager/internal/rules"
	"directmanager/internal/state"
	"directmanager/internal/wireguard"
)

func TestGeneratedConfigAcceptedBySingBox(t *testing.T) {
	d := state.Initial()
	d.Geo["IR"] = state.Geo{Prefixes: []netip.Prefix{netip.MustParsePrefix("5.1.0.0/16"), netip.MustParsePrefix("2a02::/32")}, Updated: time.Now()}
	d.Rules = append(d.Rules, rules.Rule{Type: rules.Suffix, Match: "bank.ir", Action: rules.Block, Enabled: true})
	private := base64.StdEncoding.EncodeToString([]byte(strings.Repeat("k", 32)))
	public := base64.StdEncoding.EncodeToString([]byte(strings.Repeat("p", 32)))
	tnl := state.Tunnel{Address: []string{"10.4.0.2/32", "fd20::7/128"}, DNS: []string{"10.4.0.1"}, Allowed: []string{"0.0.0.0/0", "::/0"}, Host: "198.51.100.1", Port: 51820, PublicKey: public}
	cfg, err := Build(d, tnl, wireguard.Keys{Private: private})
	if err != nil {
		t.Fatal(err)
	}
	if err = (&Runtime{}).Check(cfg); err != nil {
		t.Fatal(err)
	}
	if strings.Index(string(cfg), "domain_suffix") > strings.Index(string(cfg), "5.1.0.0/16") {
		t.Fatal("country should follow suffix")
	}
	delete(d.Geo, "IR")
	if _, err = Build(d, tnl, wireguard.Keys{Private: private}); err == nil {
		t.Fatal("missing country data must prevent startup")
	}
}
