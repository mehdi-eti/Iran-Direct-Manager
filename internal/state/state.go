package state

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/netip"
	"time"

	"directmanager/internal/rules"
	_ "modernc.org/sqlite"
)

type Tunnel struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Address   []string `json:"addresses"`
	DNS       []string `json:"dns"`
	Host      string   `json:"host"`
	Port      uint16   `json:"port"`
	PublicKey string   `json:"publicKey"`
	Allowed   []string `json:"allowed"`
	MTU       uint16   `json:"mtu,omitempty"`
	Keepalive uint16   `json:"keepalive,omitempty"`
	Secret    []byte   `json:"-"`
}
type DNS struct {
	Mode         string `json:"mode"`
	Server       string `json:"server"`
	DirectServer string `json:"directServer"`
}
type Geo struct {
	Prefixes []netip.Prefix `json:"prefixes"`
	Updated  time.Time      `json:"updated"`
}
type Event struct {
	At      time.Time `json:"at"`
	Message string    `json:"message"`
}
type Data struct {
	Version   int            `json:"version"`
	Rules     []rules.Rule   `json:"rules"`
	Default   rules.Action   `json:"defaultOutbound"`
	TunnelID  string         `json:"tunnelId"`
	Tunnels   []Tunnel       `json:"tunnels"`
	Geo       map[string]Geo `json:"-"`
	DNS       DNS            `json:"dns"`
	Language  string         `json:"language"`
	AutoStart bool           `json:"autoStart"`
	Events    []Event        `json:"events"`
}
type disk struct {
	Data
	Geo     map[string]Geo    `json:"geo"`
	Secrets map[string][]byte `json:"protectedKeys"`
}

func Initial() Data {
	now := time.Now().UTC()
	return Data{Version: 1, Default: rules.VPN, Language: "en", DNS: DNS{Mode: "vpn"}, Geo: map[string]Geo{}, Tunnels: []Tunnel{}, Events: []Event{}, Rules: []rules.Rule{
		{ID: "a4616d5f-54d8-470c-84ad-6713cf37471e", Name: "Iran", Type: rules.Country, Match: "IR", Action: rules.Direct, Enabled: true, Priority: 100, CreatedAt: now, UpdatedAt: now},
	}}
}
func GeoIndex(d Data) map[string][]netip.Prefix {
	index := make(map[string][]netip.Prefix, len(d.Geo))
	for code, record := range d.Geo {
		index[code] = record.Prefixes
	}
	return index
}

type Store struct{ db *sql.DB }

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	tx, err := db.Begin()
	if err != nil {
		db.Close()
		return nil, err
	}
	defer tx.Rollback()
	var version int
	err = tx.QueryRow("PRAGMA user_version").Scan(&version)
	if err == nil {
		switch version {
		case 0:
			_, err = tx.Exec("CREATE TABLE configuration (id INTEGER PRIMARY KEY CHECK(id=1), body BLOB NOT NULL); PRAGMA user_version=1")
		case 1:
		default:
			err = fmt.Errorf("unsupported database schema %d", version)
		}
	}
	if err == nil {
		_, err = tx.Exec(`CREATE TABLE IF NOT EXISTS traffic_daily (day TEXT PRIMARY KEY, direct_upload INTEGER NOT NULL DEFAULT 0, direct_download INTEGER NOT NULL DEFAULT 0, vpn_upload INTEGER NOT NULL DEFAULT 0, vpn_download INTEGER NOT NULL DEFAULT 0)`)
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		tx.Rollback()
		db.Close()
		return nil, err
	}
	return &Store{db}, nil
}
func (s *Store) Close() error { return s.db.Close() }
func (s *Store) Load() (Data, error) {
	var body []byte
	err := s.db.QueryRow("SELECT body FROM configuration WHERE id=1").Scan(&body)
	if err == sql.ErrNoRows {
		return Initial(), nil
	}
	if err != nil {
		return Data{}, err
	}
	var document disk
	if err = json.Unmarshal(body, &document); err != nil {
		return Data{}, err
	}
	if document.Version != 1 {
		return Data{}, fmt.Errorf("unsupported configuration schema %d", document.Version)
	}
	document.Data.Geo = document.Geo
	for i := range document.Tunnels {
		document.Tunnels[i].Secret = document.Secrets[document.Tunnels[i].ID]
	}
	return document.Data, nil
}
func (s *Store) Save(data Data) error {
	doc := disk{Data: data, Geo: data.Geo, Secrets: map[string][]byte{}}
	for _, profile := range data.Tunnels {
		doc.Secrets[profile.ID] = profile.Secret
	}
	body, err := json.Marshal(doc)
	if err != nil {
		return err
	}
	_, err = s.db.Exec("INSERT INTO configuration VALUES(1,?) ON CONFLICT(id) DO UPDATE SET body=excluded.body", body)
	return err
}
