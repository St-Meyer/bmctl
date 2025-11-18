package models

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	SSHKey   string `json:"ssh_key"`
	Role     string `json:"role"`
}
