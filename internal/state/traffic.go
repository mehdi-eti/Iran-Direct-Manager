package state

// TrafficDay holds byte counts attributed to a local calendar day.
type TrafficDay struct {
	Day            string `json:"day"`
	DirectUpload   int64  `json:"directUpload"`
	DirectDownload int64  `json:"directDownload"`
	VPNUpload      int64  `json:"vpnUpload"`
	VPNDownload    int64  `json:"vpnDownload"`
}

func (s *Store) AddTraffic(d TrafficDay) error {
	_, err := s.db.Exec(`INSERT INTO traffic_daily(day,direct_upload,direct_download,vpn_upload,vpn_download) VALUES(?,?,?,?,?) ON CONFLICT(day) DO UPDATE SET direct_upload=direct_upload+excluded.direct_upload,direct_download=direct_download+excluded.direct_download,vpn_upload=vpn_upload+excluded.vpn_upload,vpn_download=vpn_download+excluded.vpn_download`, d.Day, d.DirectUpload, d.DirectDownload, d.VPNUpload, d.VPNDownload)
	return err
}
func (s *Store) TrafficHistory() ([]TrafficDay, error) {
	rows, err := s.db.Query(`SELECT day,direct_upload,direct_download,vpn_upload,vpn_download FROM traffic_daily ORDER BY day DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []TrafficDay{}
	for rows.Next() {
		var d TrafficDay
		if err = rows.Scan(&d.Day, &d.DirectUpload, &d.DirectDownload, &d.VPNUpload, &d.VPNDownload); err != nil {
			return nil, err
		}
		result = append(result, d)
	}
	return result, rows.Err()
}
