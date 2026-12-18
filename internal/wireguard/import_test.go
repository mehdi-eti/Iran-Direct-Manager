package wireguard

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestImportAndProtect(t *testing.T) {
	key := base64.StdEncoding.EncodeToString([]byte(strings.Repeat("x", 32)))
	conf := "[Interface]\nPrivateKey=" + key + "\nAddress=10.4.0.2/24, fd20::7/64\nDNS=10.4.0.1\n[Peer]\nPublicKey=" + key + "\nEndpoint=example.com:51820\nAllowedIPs=0.0.0.0/0, ::/0\n"
	tunnel, raw, err := Parse("test", conf)
	if err != nil || tunnel.Port != 51820 || len(tunnel.Address) != 2 {
		t.Fatalf("parse: %v", err)
	}
	payload, err := Protect(raw)
	if err != nil || strings.Contains(string(payload), key) {
		t.Fatalf("protect: %v", err)
	}
	returned, err := Unprotect(payload)
	if err != nil || string(returned) != string(raw) {
		t.Fatalf("unprotect: %v", err)
	}
	if _, _, err = Parse("test", conf+"PostUp=unknown"); err == nil {
		t.Fatal("hook was accepted")
	}
}
