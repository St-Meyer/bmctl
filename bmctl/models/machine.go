package models

type Machine struct {
	ID        int    `json:"id"`
	Hostname  string `json:"hostname"`
	MAC       string `json:"mac"`
	IP        string `json:"ip"`
	NetworkID int    `json:"netzwerk_id"`
	Network   string `json:"netzwerk,omitempty"`
}
