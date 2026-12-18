package state

import (
	"bytes"
	"path/filepath"
	"testing"
)

func TestStoreAndPublicSerialization(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	d, err := db.Load()
	if err != nil || len(d.Rules) != 1 || d.Rules[0].Match != "IR" {
		t.Fatalf("defaults: %+v (%v)", d, err)
	}
	d.Tunnels = append(d.Tunnels, Tunnel{ID: "one", Secret: []byte("protected-blob")})
	if err = db.Save(d); err != nil {
		t.Fatal(err)
	}
	loaded, err := db.Load()
	if err != nil || !bytes.Equal(loaded.Tunnels[0].Secret, d.Tunnels[0].Secret) {
		t.Fatalf("persistence: %v", err)
	}
}
