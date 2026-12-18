package rules

import (
	"cmp"
	"errors"
	"fmt"
	"net/netip"
	"regexp"
	"slices"
	"strings"
	"time"

	"golang.org/x/net/idna"
)

type Action string

const (
	Direct Action = "direct"
	VPN    Action = "vpn"
	Block  Action = "block"
)

func (a Action) Valid() bool { return a == Direct || a == VPN || a == Block }

type Kind string

const (
	IP      Kind = "ip"
	CIDR    Kind = "cidr"
	Domain  Kind = "domain"
	Suffix  Kind = "suffix"
	Keyword Kind = "keyword"
	Country Kind = "country"
)

type Rule struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Type        Kind      `json:"type"`
	Match       string    `json:"match"`
	Action      Action    `json:"action"`
	Enabled     bool      `json:"enabled"`
	Priority    int       `json:"priority"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

var label = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)
var keyword = regexp.MustCompile(`^[a-z0-9.-]{1,63}$`)

const countries = "AD AE AF AG AI AL AM AO AQ AR AS AT AU AW AX AZ BA BB BD BE BF BG BH BI BJ BL BM BN BO BQ BR BS BT BV BW BY BZ CA CC CD CF CG CH CI CK CL CM CN CO CR CU CV CW CX CY CZ DE DJ DK DM DO DZ EC EE EG EH ER ES ET FI FJ FK FM FO FR GA GB GD GE GF GG GH GI GL GM GN GP GQ GR GS GT GU GW GY HK HM HN HR HT HU ID IE IL IM IN IO IQ IR IS IT JE JM JO JP KE KG KH KI KM KN KP KR KW KY KZ LA LB LC LI LK LR LS LT LU LV LY MA MC MD ME MF MG MH MK ML MM MN MO MP MQ MR MS MT MU MV MW MX MY MZ NA NC NE NF NG NI NL NO NP NR NU NZ OM PA PE PF PG PH PK PL PM PN PR PS PT PW PY QA RE RO RS RU RW SA SB SC SD SE SG SH SI SJ SK SL SM SN SO SR SS ST SV SX SY SZ TC TD TF TG TH TJ TK TL TM TN TO TR TT TV TW TZ UA UG UM US UY UZ VA VC VE VG VI VN VU WF WS YE YT ZA ZM ZW"

func Countries() []string { return strings.Fields(countries) }
func Host(value string) (string, error) {
	ascii, err := idna.Lookup.ToASCII(strings.TrimSpace(value))
	ascii = strings.TrimSuffix(strings.ToLower(ascii), ".")
	if err != nil || len(ascii) > 253 || !strings.Contains(ascii, ".") {
		return "", errors.New("Enter a valid fully qualified hostname")
	}
	if _, err := netip.ParseAddr(ascii); err == nil {
		return "", errors.New("Choose the IP address rule type for this value")
	}
	for _, part := range strings.Split(ascii, ".") {
		if !label.MatchString(part) {
			return "", errors.New("Hostname contains an invalid label")
		}
	}
	return ascii, nil
}

func Normalize(r Rule) (Rule, error) {
	r.Name = strings.TrimSpace(r.Name)
	r.Match = strings.TrimSpace(r.Match)
	if r.Name == "" || len(r.Name) > 256 || len(r.Description) > 2048 {
		return r, errors.New("Enter a name of up to 256 bytes and a description of up to 2048 bytes")
	}
	if !r.Action.Valid() {
		return r, errors.New("Choose Direct, VPN, or Block")
	}
	if r.Priority < 0 || r.Priority > 10000 {
		return r, errors.New("Priority must be between 0 and 10000")
	}
	var err error
	switch r.Type {
	case Domain:
		r.Match, err = Host(r.Match)
	case Suffix:
		r.Match, err = Host(strings.TrimPrefix(strings.TrimPrefix(r.Match, "suffix:"), "*."))
	case Keyword:
		r.Match = strings.ToLower(strings.TrimPrefix(r.Match, "keyword:"))
		if !keyword.MatchString(r.Match) {
			err = errors.New("Enter 1 to 63 ASCII letters, numbers, dots, or hyphens")
		}
	case IP:
		a, e := netip.ParseAddr(r.Match)
		if e != nil || a.Zone() != "" {
			err = errors.New("Enter a valid IPv4 or IPv6 address without an interface zone")
		} else {
			r.Match = a.Unmap().String()
		}
	case CIDR:
		p, e := netip.ParsePrefix(r.Match)
		if e != nil || p.Addr().Is4In6() {
			err = errors.New("Enter a valid IPv4 or IPv6 CIDR")
		} else {
			r.Match = p.Masked().String()
		}
	case Country:
		r.Match = strings.ToUpper(r.Match)
		if !slices.Contains(Countries(), r.Match) {
			err = errors.New("Choose a supported ISO country code")
		}
	default:
		err = errors.New("Choose a rule type")
	}
	return r, err
}

func Rank(kind Kind) int {
	switch kind {
	case IP:
		return 0
	case CIDR:
		return 1
	case Domain:
		return 2
	case Suffix:
		return 3
	case Keyword:
		return 4
	default:
		return 5
	}
}
func Compare(a, b Rule) int {
	if c := cmp.Compare(Rank(a.Type), Rank(b.Type)); c != 0 {
		return c
	}
	if c := cmp.Compare(b.Priority, a.Priority); c != 0 {
		return c
	}
	return cmp.Compare(a.ID, b.ID)
}
func Sorted(items []Rule) []Rule {
	out := slices.Clone(items)
	slices.SortFunc(out, Compare)
	return out
}
func Prefix(r Rule) netip.Prefix {
	if r.Type == IP {
		a, _ := netip.ParseAddr(r.Match)
		return netip.PrefixFrom(a, a.BitLen())
	}
	p, _ := netip.ParsePrefix(r.Match)
	return p
}
func Matches(r Rule, host string, ip netip.Addr, geo map[string][]netip.Prefix) bool {
	switch r.Type {
	case IP, CIDR:
		return Prefix(r).Contains(ip)
	case Domain:
		return host == r.Match
	case Suffix:
		return host == r.Match || strings.HasSuffix(host, "."+r.Match)
	case Keyword:
		return strings.Contains(host, r.Match)
	case Country:
		for _, p := range geo[r.Match] {
			if p.Contains(ip) {
				return true
			}
		}
	}
	return false
}
func Duplicate(items []Rule, r Rule) error {
	for _, existing := range items {
		if existing.ID != r.ID && existing.Type == r.Type && existing.Match == r.Match {
			return fmt.Errorf("Duplicate of %q", existing.Name)
		}
	}
	return nil
}
func Conflicts(items []Rule, r Rule) []Rule {
	matches := []Rule{}
	if !r.Enabled {
		return matches
	}
	for _, candidate := range items {
		if candidate.ID == r.ID || !candidate.Enabled || candidate.Action == r.Action {
			continue
		}
		if Rank(r.Type) <= 1 && Rank(candidate.Type) <= 1 && Prefix(r).Overlaps(Prefix(candidate)) ||
			(r.Type == Domain || r.Type == Suffix || r.Type == Keyword) && (candidate.Type == Domain || candidate.Type == Suffix || candidate.Type == Keyword) &&
				(Matches(r, candidate.Match, netip.Addr{}, nil) || Matches(candidate, r.Match, netip.Addr{}, nil) ||
					r.Type == Keyword && candidate.Type == Keyword) {
			matches = append(matches, candidate)
		}
	}
	return Sorted(matches)
}
