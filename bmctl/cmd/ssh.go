package cmd

import (
	"bmctl/db"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"golang.org/x/crypto/ssh"
)

var sshCmd = &cobra.Command{
	Use:   "ssh",
	Short: "SSH-Schlüssel generieren und deployen",
}

var generateCmd = &cobra.Command{
	Use:  "generate [username]",
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		username := args[0]
		if err := generateKeyPair(username); err != nil {
			fmt.Println("Fehler bei Generierung: ", err)
		} else {
			fmt.Println("SSH-Key für Benutzer ", username, " generiert")
		}
	},
}

var deployCmd = &cobra.Command{
	Use:  "deploy [username] [machine_id] [private_key]",
	Args: cobra.ExactArgs(3),
	Run: func(cmd *cobra.Command, args []string) {
		username := args[0]
		machineId := args[1]
		privKeyPath := args[2]

		// Public Key aus der DB holen
		var pubKey string
		err := db.DB.QueryRow("SELECT ssh_key FROM benutzer WHERE username = ?", username).Scan(&pubKey)
		if err != nil {
			fmt.Println("Fehler: Benutzer nicht gefunden oder kein SSH-Key: ", err)
			return
		}
		// Host/IP der Maschine holen
		var host string
		err = db.DB.QueryRow("SELECT ip FROM maschinen WHERE id = ?", machineId).Scan(&host)
		if err != nil {
			fmt.Println("Fehler: Maschine nicht gefunden: ", err)
			return
		}
		// Mit Maschine verbinden und Key deployen
		if err := deployKey(host, "root", privKeyPath, pubKey); err != nil {
			fmt.Println("Fehler beim Deploy: ", err)
			return
		}
		fmt.Printf("SSH-Key für Benutzer %s erfolgreich auf Maschine %s deployed\n", username, host)
	},
}

// SSH-Key erzeugen und als Dateien speichern
func generateKeyPair(username string) error {
	//privaten Key erzeugen
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return err
	}

	//privaten Key speichern
	privFile := username + "_id_rsa"
	privOut, err := os.Create(privFile)
	if err != nil {
		return err
	}
	defer privOut.Close()

	privBytes := x509.MarshalPKCS1PrivateKey(privateKey)
	pem.Encode(privOut, &pem.Block{Type: "RSA PRIVATE KEY", Bytes: privBytes})

	// Public Key erzeugen
	pub, err := ssh.NewPublicKey(&privateKey.PublicKey)
	if err != nil {
		return err
	}
	pubBytes := ssh.MarshalAuthorizedKey(pub)

	pubFile := privFile + ".pub"
	if err := os.WriteFile(pubFile, pubBytes, 0644); err != nil {
		return err
	}

	// Public Key gleich in DB speichern
	_, err = db.DB.Exec("UPDATE benutzer SET ssh_key=? WHERE username=?", string(pubBytes), username)
	return err
}

func publicKeyAuth(keyPath string) (ssh.AuthMethod, error) {
	key, err := os.ReadFile(keyPath)
	if err != nil {
		return nil, fmt.Errorf("Fehler beim Lesen des Private Keys: %w", err)
	}

	signer, err := ssh.ParsePrivateKey(key)
	if err != nil {
		return nil, fmt.Errorf("Fehler beim Parsen des Private Keys: %w", err)
	}

	return ssh.PublicKeys(signer), nil
}

func deployKey(host, user, keyPath, pubKey string) error {
	authMethod, err := publicKeyAuth(keyPath)
	if err != nil {
		return err
	}
	config := &ssh.ClientConfig{
		User:            user,
		Auth:            []ssh.AuthMethod{authMethod},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), //Nur Demo, in Produktion besser absichern
	}

	client, err := ssh.Dial("tcp", host+":22", config)
	if err != nil {
		return err
	}
	defer client.Close()

	session, err := client.NewSession()
	if err != nil {
		return err
	}
	defer session.Close()

	cmd := fmt.Sprintf("echo '%s' >> ~/.ssh/authorized_keys", pubKey)
	return session.Run(cmd)
}

func init() {
	rootCmd.AddCommand(sshCmd)
	sshCmd.AddCommand(generateCmd)
	sshCmd.AddCommand(deployCmd)
}
