package models

type Network struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Subnet string `json:"subnet"`
}
