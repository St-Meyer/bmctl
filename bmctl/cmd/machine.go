package cmd

import (
	"bmctl/db"
	"fmt"

	"github.com/spf13/cobra"
)

var machineCmd = &cobra.Command{
	Use:   "machine",
	Short: "Maschine verwalten",
}

// Add Machine
var addMachineCmd = &cobra.Command{
	Use:  "add [hostname] [mac] [ip] [network_name]",
	Args: cobra.ExactArgs(4),
	Run: func(cmd *cobra.Command, args []string) {
		hostname := args[0]
		mac := args[1]
		ip := args[2]
		netName := args[3]

		var networkID int
		err := db.DB.QueryRow("SELECT id FROM netzwerke WHERE name = ?", netName).Scan(&networkID)
		if err != nil {
			fmt.Println("Netzwerk nicht gefunden: ", netName)
			return
		}

		_, err = db.DB.Exec("INSERT INTO maschinen (hostname, mac, ip, netzwerk_id) VALUES (?, ?, ?, ?)",
			hostname, mac, ip, networkID)
		if err != nil {
			fmt.Println("Fehler beim hinzufügen: ", err)
			return
		}
		fmt.Println("Maschine hinzugefügt: ", hostname)
	},
}

// List Machine
var listMachineCmd = &cobra.Command{
	Use: "list",
	Run: func(cmd *cobra.Command, args []string) {
		rows, err := db.DB.Query("SELECT m.id, m.hostname, m.mac, m.ip, n.name FROM maschinen m JOIN netzwerke n ON m.netzwerk_id = n.id")
		if err != nil {
			fmt.Println("Fehler beim Abrufen: ", err)
			return
		}
		defer rows.Close()

		for rows.Next() {
			var id int
			var hostname, mac, ip, netzname string
			rows.Scan(&id, &hostname, &mac, &ip, &netzname)
			fmt.Printf("ID: %d, Hostname: %s, MAC: %s, IP: %s, Netzwerk: %s\n", id, hostname, mac, ip, netzname)
		}
	},
}

// Delete Machine
var deleteMachineCmd = &cobra.Command{
	Use:  "delete [id]",
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		id := args[0]
		_, err := db.DB.Exec("DELETE FROM maschinen WHERE id = ?", id)
		if err != nil {
			fmt.Println("Fehler beim Löschen: ", err)
			return
		}
		fmt.Println("Maschine gelöscht: ", id)
	},
}

func init() {
	rootCmd.AddCommand(machineCmd)
	machineCmd.AddCommand(addMachineCmd)
	machineCmd.AddCommand(listMachineCmd)
	machineCmd.AddCommand(deleteMachineCmd)
}
