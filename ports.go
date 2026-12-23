package main

import (
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/charmbracelet/lipgloss"
)

func scannerPorts() (string, []int) {
	// Styles Lip Gloss
	titreSection := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFD700"))
	okVert := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#00FF87"))
	alerteRouge := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FF5F56"))

	texte := titreSection.Render("[3] SCAN DE SÉCURITÉ (PORTS SENSIBLES)") + "\n"

	ports := []int{21, 22, 23, 80, 135, 139, 443, 445, 3306, 3389, 5432, 5900, 6379, 8080, 8443, 27017}

	var portsOuverts []int
	var wg sync.WaitGroup
	var mu sync.Mutex

	for _, port := range ports {
		wg.Add(1)
		go func(p int) {
			defer wg.Done()

			adresse := fmt.Sprintf("127.0.0.1:%d", p)
			conn, err := net.DialTimeout("tcp", adresse, 500*time.Millisecond)

			if err == nil {
				conn.Close()
				mu.Lock()
				portsOuverts = append(portsOuverts, p)
				mu.Unlock()
			}
		}(port)
	}

	wg.Wait()

	// Construction du texte à afficher dans la fenêtre
	if len(portsOuverts) == 0 {
		texte += fmt.Sprintf("  %s\n", okVert.Render("✓ Aucun port critique ouvert. Poste sécurisé !"))
	} else {
		for _, p := range portsOuverts {
			texte += fmt.Sprintf("  • Port %-5d : %s\n", p, alerteRouge.Render("OUVERT ⚠️  (À vérifier !)"))
		}
	}

	return texte, portsOuverts
}
