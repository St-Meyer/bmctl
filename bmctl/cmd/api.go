package cmd

import (
	"bmctl/api"
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

// Startet die API
var apiCmd = &cobra.Command{
	Use:   "api",
	Short: "Startet die REST-API",
	Run: func(cmd *cobra.Command, args []string) {
		portStr, _ := cmd.Flags().GetString("port")
		port, err := strconv.Atoi(portStr)
		if err != nil {
			fmt.Println("Ungültiger Port: ", err)
			return
		}
		api.StartAPI(port)
	},
}

func init() {
	rootCmd.AddCommand(apiCmd)
	apiCmd.Flags().String("port", "8080", "Port auf dem die API laufen soll")
}
