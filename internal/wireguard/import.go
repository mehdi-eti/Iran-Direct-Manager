package wireguard

import (
	"bufio"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net"
	"net/netip"
	"strconv"
	"strings"

	"directmanager/internal/rules"
	"directmanager/internal/state"
)

type Keys struct {
	Private   string
	Preshared string
}

func key(value string) bool {
	bytes, err := base64.StdEncoding.Strict().DecodeString(value)
	if err != nil || len(bytes) != 32 {
		return false
	}
	for _, b := range bytes {
		if b != 0 {
			return true
		}
	}
	return false
}
func Parse(name, text string) (state.Tunnel, []byte, error) {
	t := state.Tunnel{Name: strings.TrimSpace(name)}
	if t.Name == "" || len(t.Name) > 128 || len(text) > 65536 {
		return t, nil, errors.New("Enter a profile name and a configuration under 64 KB")
	}
	keys := Keys{}
	section := ""
	seen := map[string]bool{}
	scanner := bufio.NewScanner(strings.NewReader(strings.TrimPrefix(text, "\uFEFF")))
	for scanner.Scan() {
		line := strings.TrimSpace(strings.SplitN(scanner.Text(), "#", 2)[0])
		if line == "" {
			continue
		}
		if line == "[Interface]" || line == "[Peer]" {
			if seen[line] || (line == "[Peer]" && section != "[Interface]") {
				return t, nil, errors.New("Import requires one Interface followed by one Peer")
			}
			section = line
			seen[line] = true
			continue
		}
		field, value, ok := strings.Cut(line, "=")
		field, value = strings.TrimSpace(field), strings.TrimSpace(value)
		tag := section + field
		if !ok || seen[tag] {
			return t, nil, errors.New("Duplicate or malformed WireGuard field")
		}
		seen[tag] = true
		switch tag {
		case "[Interface]PrivateKey":
			keys.Private = value
		case "[Peer]PresharedKey":
			keys.Preshared = value
		case "[Peer]PublicKey":
			t.PublicKey = value
		case "[Interface]Address", "[Peer]AllowedIPs":
			for _, raw := range strings.Split(value, ",") {
				prefix, err := netip.ParsePrefix(strings.TrimSpace(raw))
				if err != nil || prefix.Addr().Is4In6() {
					return t, nil, errors.New("Invalid address or AllowedIPs prefix")
				}
				if field == "Address" {
					t.Address = append(t.Address, prefix.String())
				} else {
					t.Allowed = append(t.Allowed, prefix.Masked().String())
				}
			}
		case "[Interface]DNS":
			for _, raw := range strings.Split(value, ",") {
				addr, err := netip.ParseAddr(strings.TrimSpace(raw))
				if err != nil || addr.Zone() != "" || addr.IsLoopback() || addr.IsUnspecified() {
					return t, nil, errors.New("WireGuard DNS must contain resolver IP addresses")
				}
				t.DNS = append(t.DNS, addr.Unmap().String())
			}
		case "[Peer]Endpoint":
			host, port, err := net.SplitHostPort(value)
			if err != nil {
				return t, nil, errors.New("WireGuard endpoint must include a host and port")
			}
			p, err := strconv.ParseUint(port, 10, 16)
			if err != nil || p == 0 {
				return t, nil, errors.New("Invalid endpoint port")
			}
			if ip, e := netip.ParseAddr(host); e == nil && ip.Zone() == "" {
				t.Host = ip.Unmap().String()
			} else {
				t.Host, err = rules.Host(host)
				if err != nil {
					return t, nil, errors.New("Invalid WireGuard endpoint hostname")
				}
			}
			t.Port = uint16(p)
		case "[Interface]MTU", "[Peer]PersistentKeepalive":
			n, err := strconv.ParseUint(value, 10, 16)
			if err != nil {
				return t, nil, errors.New("Invalid MTU or keepalive value")
			}
			if field == "MTU" {
				if n < 1280 || n > 9000 {
					return t, nil, errors.New("MTU must be between 1280 and 9000")
				}
				t.MTU = uint16(n)
			} else {
				t.Keepalive = uint16(n)
			}
		default:
			return t, nil, errors.New("Configuration contains an unsupported field. Only a client profile with one peer and no hooks can be imported")
		}
	}
	if scanner.Err() != nil || !key(keys.Private) || !key(t.PublicKey) || (keys.Preshared != "" && !key(keys.Preshared)) || len(t.Address) == 0 || len(t.Allowed) == 0 || t.Host == "" {
		return t, nil, errors.New("Profile requires valid keys, Interface Address, Peer AllowedIPs, and Endpoint")
	}
	secret, err := json.Marshal(keys)
	return t, secret, err
}
