package cmd

import (
	"bmctl/db"
	"fmt"

	"github.com/spf13/cobra"
)

var networkCmd = &cobra.Command{
	Use:   "network",
	Short: "Netzwerke verwalten",
}

// Add Network
var addNetworkCmd = &cobra.Command{
	Use:  "add [name] [subnet]",
	Args: cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]
		subnet := args[1]

		_, err := db.DB.Exec("INSERT INTO netzwerke (name, subnet) VALUES (?, ?)", name, subnet)
		if err != nil {
			fmt.Println("Fehler beim Hinzufügen: ", err)
			return
		}
		fmt.Println("Netzwerk hinzugefügt: ", name)
	},
}

// List Network
var listNetworkCmd = &cobra.Command{
	Use: "list",
	Run: func(cmd *cobra.Command, args []string) {
		rows, err := db.DB.Query("SELECT id, name, subnet FROM netzwerke")
		if err != nil {
			fmt.Println("Fehler beim Abrufen: ", err)
			return
		}
		defer rows.Close()

		for rows.Next() {
			var id int
			var name, subnet string
			rows.Scan(&id, &name, &subnet)
			fmt.Printf("ID: %d, Name: %s, Subnetz: %s\n", id, name, subnet)
		}
	},
}

// Delete Network
var deleteNetworkCmd = &cobra.Command{
	Use:  "delete [id]",
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		id := args[0]
		_, err := db.DB.Exec("DELETE FROM netzwerke WHERE id = ?", id)
		if err != nil {
			fmt.Println("Fehler beim Löschen: ", err)
			return
		}
		fmt.Print("Netzwerk gelöscht: ", id)
	},
}

func init() {
	rootCmd.AddCommand(networkCmd)
	networkCmd.AddCommand(addNetworkCmd)
	networkCmd.AddCommand(listNetworkCmd)
	networkCmd.AddCommand(deleteNetworkCmd)
}
