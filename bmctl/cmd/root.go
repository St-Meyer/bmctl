package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// Startet CLI Interface
var rootCmd = &cobra.Command{
	Use:   "bmctl",
	Short: "bmctl verwaltet Benutzer, Maschinen und Netzwerke",
	Long:  "bmctl ist ein CLI-Tool zur zentralen Verwaltung eines Baremetal As A Service Clusters.",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Willkommen bei bmctl. Nutze --help für Befehle")
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
