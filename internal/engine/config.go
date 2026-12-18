package engine

import (
	"encoding/json"
	"errors"
	"net/netip"
	"net/url"
	"strconv"
	"strings"

	"directmanager/internal/rules"
	"directmanager/internal/state"
	"directmanager/internal/wireguard"
)

const Interface = "IranDirectManager"

type Rule struct {
	Action   string   `json:"action"`
	Outbound string   `json:"outbound,omitempty"`
	Protocol string   `json:"protocol,omitempty"`
	Port     uint16   `json:"port,omitempty"`
	Domain   string   `json:"domain,omitempty"`
	Suffix   string   `json:"domain_suffix,omitempty"`
	Keyword  string   `json:"domain_keyword,omitempty"`
	Prefixes []string `json:"ip_cidr,omitempty"`
}
type Document map[string]any

func Resolver(raw, tag, detour string) (Document, error) {
	entry := Document{"tag": tag}
	if detour != "" {
		entry["detour"] = detour
	}
	if ip, err := netip.ParseAddr(raw); err == nil && ip.Zone() == "" && !ip.IsLoopback() && !ip.IsUnspecified() {
		entry["type"] = "udp"
		entry["server"] = ip.String()
		return entry, nil
	}
	u, err := url.Parse(raw)
	if err != nil || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Scheme != "https" && u.Scheme != "tls") ||
		(u.Scheme == "tls" && u.Path != "") {
		return nil, errors.New("Enter a resolver IP, https://hostname/path, or tls://hostname")
	}
	if _, err := netip.ParseAddr(u.Hostname()); err != nil {
		host, e := rules.Host(u.Hostname())
		if e != nil {
			return nil, errors.New("Invalid DNS hostname")
		}
		entry["server"] = host
		entry["domain_resolver"] = "bootstrap"
	} else {
		entry["server"] = u.Hostname()
	}
	if p := u.Port(); p != "" {
		n, e := strconv.ParseUint(p, 10, 16)
		if e != nil || n == 0 {
			return nil, errors.New("Invalid DNS port")
		}
		entry["server_port"] = n
	}
	if u.Scheme == "https" && u.EscapedPath() != "" {
		entry["path"] = u.EscapedPath()
	}
	entry["type"] = u.Scheme
	return entry, nil
}
func ValidateDNS(d state.DNS) error {
	switch d.Mode {
	case "system", "vpn":
	case "direct", "custom":
		if _, err := Resolver(d.Server, "main", ""); err != nil {
			return err
		}
	default:
		return errors.New("Choose a supported DNS mode")
	}
	if d.DirectServer != "" {
		if _, err := Resolver(d.DirectServer, "direct-dns", ""); err != nil {
			return err
		}
	}
	return nil
}

func Build(s state.Data, t state.Tunnel, keys wireguard.Keys) ([]byte, error) {
	if err := ValidateDNS(s.DNS); err != nil {
		return nil, err
	}
	peer := Document{"address": t.Host, "port": t.Port, "public_key": t.PublicKey, "allowed_ips": t.Allowed}
	if keys.Preshared != "" {
		peer["pre_shared_key"] = keys.Preshared
	}
	if t.Keepalive != 0 {
		peer["persistent_keepalive_interval"] = t.Keepalive
	}
	wg := Document{"type": "wireguard", "tag": "vpn", "address": t.Address, "private_key": keys.Private, "peers": []Document{peer}, "domain_resolver": "bootstrap"}
	if t.MTU != 0 {
		wg["mtu"] = t.MTU
	}
	resolvers := []Document{{"type": "local", "tag": "bootstrap"}}
	finalDNS := "main"
	switch s.DNS.Mode {
	case "system":
		finalDNS = "bootstrap"
	case "vpn":
		if len(t.DNS) == 0 {
			return nil, errors.New("This profile has no DNS server. Select a resolver in DNS Settings")
		}
		r, err := Resolver(t.DNS[0], "main", "vpn")
		if err != nil {
			return nil, err
		}
		resolvers = append(resolvers, r)
	case "direct", "custom":
		detour := ""
		if s.DNS.Mode == "custom" {
			detour = "vpn"
		}
		r, err := Resolver(s.DNS.Server, "main", detour)
		if err != nil {
			return nil, err
		}
		resolvers = append(resolvers, r)
	}
	var dnsRules []Document
	if s.DNS.DirectServer != "" {
		r, err := Resolver(s.DNS.DirectServer, "direct-dns", "")
		if err != nil {
			return nil, err
		}
		resolvers = append(resolvers, r)
	}
	route := []Rule{{Action: "sniff"}, {Action: "hijack-dns", Protocol: "dns"}, {Action: "hijack-dns", Port: 53}}
	for _, r := range rules.Sorted(s.Rules) {
		if !r.Enabled {
			continue
		}
		row := Rule{Action: "route", Outbound: string(r.Action)}
		if r.Action == rules.Block {
			row.Action = "reject"
			row.Outbound = ""
		}
		match := Document{}
		switch r.Type {
		case rules.IP, rules.CIDR:
			row.Prefixes = []string{rules.Prefix(r).String()}
		case rules.Domain:
			row.Domain = r.Match
			match["domain"] = r.Match
		case rules.Suffix:
			row.Suffix = r.Match
			match["domain_suffix"] = r.Match
		case rules.Keyword:
			row.Keyword = r.Match
			match["domain_keyword"] = r.Match
		case rules.Country:
			data := s.Geo[r.Match]
			if len(data.Prefixes) == 0 {
				return nil, errors.New("Download the database for " + r.Match + " before enabling routing")
			}
			for _, p := range data.Prefixes {
				row.Prefixes = append(row.Prefixes, p.String())
			}
		}
		route = append(route, row)
		if len(match) > 0 && s.DNS.DirectServer != "" {
			match["server"] = finalDNS
			if r.Action == rules.Direct {
				match["server"] = "direct-dns"
			}
			dnsRules = append(dnsRules, match)
		}
	}
	defaultTag := string(s.Default)
	if s.Default == rules.Block {
		route = append(route, Rule{Action: "reject"})
		defaultTag = "vpn"
	}
	dns := Document{"servers": resolvers, "final": finalDNS}
	if len(dnsRules) > 0 {
		dns["rules"] = dnsRules
	}
	return json.Marshal(Document{
		"log":       Document{"disabled": true},
		"inbounds":  []Document{{"type": "tun", "tag": "tun", "interface_name": Interface, "address": []string{"198.18.11.1/30", "fd8a:88b7:cd2f::1/126"}, "auto_route": true, "strict_route": true, "stack": "gvisor"}},
		"endpoints": []Document{wg},
		"outbounds": []Document{{"type": "direct", "tag": "direct"}},
		"dns":       dns,
		"route":     Document{"rules": route, "final": defaultTag, "auto_detect_interface": true, "default_domain_resolver": "bootstrap"},
	})
}

func Tunnel(s state.Data) (state.Tunnel, error) {
	for _, t := range s.Tunnels {
		if t.ID == s.TunnelID {
			return t, nil
		}
	}
	return state.Tunnel{}, errors.New("Import and select a WireGuard profile first")
}
func Plan(s state.Data) ([]byte, error) {
	t, err := Tunnel(s)
	if err != nil {
		return nil, err
	}
	plain, err := wireguard.Unprotect(t.Secret)
	if err != nil {
		return nil, err
	}
	defer clear(plain)
	var keys wireguard.Keys
	if json.Unmarshal(plain, &keys) != nil {
		return nil, errors.New("The protected profile is invalid. Import it again")
	}
	return Build(s, t, keys)
}
func IsOwnInterface(name string) bool { return strings.EqualFold(name, Interface) }
