package cmd

import (
	"bmctl/db"
	"fmt"

	"github.com/spf13/cobra"
)

var userCmd = &cobra.Command{
	Use:   "user",
	Short: "Benutzer verwalten",
}

var addUserCmd = &cobra.Command{
	Use:  "add [username] [ssh_key]",
	Args: cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		username := args[0]
		sshKey := args[1]

		_, err := db.DB.Exec("INSERT INTO benutzer (username, ssh_key) VALUES (?, ?)", username, sshKey)
		if err != nil {
			fmt.Println("Fehler beim hinzufügen: ", err)
			return
		}
		fmt.Println("Benutzer hinzugefügt: ", username)
	},
}

var listUserCmd = &cobra.Command{
	Use: "list",
	Run: func(cmd *cobra.Command, args []string) {
		rows, err := db.DB.Query("SELECT id, username, role FROM benutzer")
		if err != nil {
			fmt.Println("Fehler beim Abrufen: ", err)
			return
		}
		defer rows.Close()

		for rows.Next() {
			var id int
			var username, role string
			rows.Scan(&id, &username, &role)
			fmt.Printf("ID: %d, Benutzer: %s, Rolle: %s\n", id, username, role)
		}
	},
}

var deleteUserCmd = &cobra.Command{
	Use:  "delete [username]",
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		username := args[0]
		_, err := db.DB.Exec("DELETE FROM benutzer WHERE username = ?", username)
		if err != nil {
			fmt.Println("Fehler beim Löschen: ", err)
			return
		}
		fmt.Println("Benutzer gelöscht: ", username)
	},
}

func init() {
	rootCmd.AddCommand(userCmd)
	userCmd.AddCommand(addUserCmd)
	userCmd.AddCommand(listUserCmd)
	userCmd.AddCommand(deleteUserCmd)
}
