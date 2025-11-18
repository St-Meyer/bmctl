package api

import (
	"bmctl/db"
	"bmctl/models"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
)

// StartAPI startet den HTTP-Server
func StartAPI(port int) {
	http.HandleFunc("/users", handleUsers)
	http.HandleFunc("/machines", handleMachines)
	http.HandleFunc("/networks", handleNetworks)

	addr := fmt.Sprintf(":%d", port)
	log.Printf("API läuft auf http://localhost%s\n", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}

// USERS
func handleUsers(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		rows, err := db.DB.Query("SELECT id, username, ssh_key, role FROM benutzer")
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		defer rows.Close()

		var users []models.User
		for rows.Next() {
			var u models.User
			if err := rows.Scan(&u.ID, &u.Username, &u.SSHKey, &u.Role); err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			users = append(users, u)
		}
		json.NewEncoder(w).Encode(users)

		// POST Methode
	case http.MethodPost:
		var u models.User
		if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}

		_, err := db.DB.Exec("INSERT INTO benutzer (username, ssh_key, role) VALUES (?, ?, ?)", u.Username, u.SSHKey, u.Role)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		w.WriteHeader(http.StatusCreated)

		// DELETE Methode
	case http.MethodDelete:
		// URL: /users/{id}
		parts := strings.Split(r.URL.Path, "/")
		if len(parts) < 3 {
			http.Error(w, "ID fehlt", 400)
			return
		}
		id, err := strconv.Atoi(parts[2])
		if err != nil {
			http.Error(w, "Ungültige ID", 400)
			return
		}
		_, err = db.DB.Exec("DELETE FROM benutzer WHERE id = ?", id)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		w.WriteHeader(http.StatusNoContent)

		// UPDATE / PUT Methode
	case http.MethodPut:
		parts := strings.Split(r.URL.Path, "/")
		if len(parts) < 3 {
			http.Error(w, "ID fehlt", 400)
			return
		}
		id, err := strconv.Atoi(parts[2])
		if err != nil {
			http.Error(w, "Ungültige ID", 400)
			return
		}
		var u models.User
		if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		_, err = db.DB.Exec("UPDATE benutzer SET username=?, ssh_key=?, role=? WHERE id=?", u.Username, u.SSHKey, u.Role, id)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		w.WriteHeader(http.StatusOK)

	default:
		http.Error(w, "Methode nicht erlaubt", http.StatusMethodNotAllowed)
	}
}

// MACHINES
func handleMachines(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		rows, err := db.DB.Query(`SELECT m.id, m.hostname, m.mac, m.ip, n.name FROM maschinen m JOIN netzwerke n ON m.netzwerk_id = n.id`)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		defer rows.Close()

		var machines []models.Machine
		for rows.Next() {
			var m models.Machine
			if err := rows.Scan(&m.ID, &m.Hostname, &m.MAC, &m.IP, &m.Network); err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			machines = append(machines, m)
		}
		json.NewEncoder(w).Encode(machines)

		// POST MEthode
	case http.MethodPost:
		var m models.Machine
		if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		_, err := db.DB.Exec("INSERT INTO maschinen (hostname, mac, ip, netzwerk_id) VALUES (?, ?, ?, ?)", m.Hostname, m.MAC, m.IP, m.NetworkID)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		w.WriteHeader(http.StatusCreated)

		// DELETE Methode
	case http.MethodDelete:
		parts := strings.Split(r.URL.Path, "/")
		if len(parts) < 3 {
			http.Error(w, "ID fehlt", 400)
			return
		}
		id, err := strconv.Atoi(parts[2])
		if err != nil {
			http.Error(w, "Ungültige ID", 400)
			return
		}
		_, err = db.DB.Exec("DELETE FROM maschinen WHERE id = ?", id)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		w.WriteHeader(http.StatusNoContent)

		// UPDATE / PUT Methode
	case http.MethodPut:
		parts := strings.Split(r.URL.Path, "/")
		if len(parts) < 3 {
			http.Error(w, "ID fehlt", 400)
			return
		}
		id, err := strconv.Atoi(parts[2])
		if err != nil {
			http.Error(w, "Ungültige ID", 400)
			return
		}
		var m models.Machine
		if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		_, err = db.DB.Exec("UPDATE maschinen SET hostname=?, mac=?, ip=?, netzwerk_id=? WHERE id=?", m.Hostname, m.MAC, m.IP, m.NetworkID, id)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		w.WriteHeader(http.StatusOK)

	default:
		http.Error(w, "Methode nicht erlaubt", http.StatusMethodNotAllowed)
	}
}

// NETWORKS
func handleNetworks(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		rows, err := db.DB.Query("SELECT id, name, subnet FROM netzwerke")
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		defer rows.Close()

		var nets []models.Network
		for rows.Next() {
			var n models.Network
			if err := rows.Scan(&n.ID, &n.Name, &n.Subnet); err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			nets = append(nets, n)
		}
		json.NewEncoder(w).Encode(nets)

		// POST Methode
	case http.MethodPost:
		var n models.Network
		if err := json.NewDecoder(r.Body).Decode(&n); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		_, err := db.DB.Exec("INSERT INTO netzwerke (name, subnet) VALUES (?, ?)", n.Name, n.Subnet)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		w.WriteHeader(http.StatusCreated)

		// DELETE Methode
	case http.MethodDelete:
		parts := strings.Split(r.URL.Path, "/")
		if len(parts) < 3 {
			http.Error(w, "ID fehlt", 400)
			return
		}
		id, err := strconv.Atoi(parts[2])
		if err != nil {
			http.Error(w, "Ungültige ID", 400)
			return
		}
		_, err = db.DB.Exec("DELETE FROM netzwerke WHERE id = ?", id)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		w.WriteHeader(http.StatusNoContent)

		// UPDATE / PUT Methode
	case http.MethodPut:
		parts := strings.Split(r.URL.Path, "/")
		if len(parts) < 3 {
			http.Error(w, "ID fehlt", 400)
			return
		}
		id, err := strconv.Atoi(parts[2])
		if err != nil {
			http.Error(w, "Ungültige ID", 400)
			return
		}
		var n models.Network
		if err := json.NewDecoder(r.Body).Decode(&n); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		_, err = db.DB.Exec("UPDATE netzwerke SET name=?, subnet=? WHERE id=?", n.Name, n.Subnet, id)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		w.WriteHeader(http.StatusOK)

	default:
		http.Error(w, "Methode nicht erlaubt", http.StatusMethodNotAllowed)
	}
}
