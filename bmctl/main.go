package main

import (
	"bmctl/cmd"
	"bmctl/db"
	"fmt"
	"log"
	"os"
)

func main() {
	if err := db.InitDB("cluster.db"); err != nil {
		log.Fatal(err)
	}
	cmd.Execute()
	if _, err := os.Stat("cluster.db"); os.IsNotExist(err) {
		fmt.Println("Datenbank cluster.db wurde angelegt.")
	} else {
		fmt.Println("Bestehende Datenbank geöffnet.")
	}
}
