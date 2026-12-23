package main

import (
	"fmt"
	"os"
	"runtime"

	"github.com/charmbracelet/lipgloss"
)

func computeur() string {
	// 1. Récupérer le nom du PC
	nomPC, err := os.Hostname()
	if err != nil {
		nomPC = "Inconnu"
	}

	// 2. Définir deux petits styles Lip Gloss pour ce bloc
	titreSection := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFD700")) // Jaune Or
	valeurVerte := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#00FF87"))  // Vert fluo

	// 3. Construire le texte ligne par ligne
	texte := titreSection.Render("[1] INFORMATIONS MATÉRIELLES") + "\n"
	texte += fmt.Sprintf("  • Nom du poste : %s\n", valeurVerte.Render(nomPC))
	texte += fmt.Sprintf("  • Système (OS) : %s\n", valeurVerte.Render(runtime.GOOS))
	texte += fmt.Sprintf("  • Architecture : %s\n", valeurVerte.Render(runtime.GOARCH))
	texte += fmt.Sprintf("  • Cœurs CPU    : %s\n", valeurVerte.Render(fmt.Sprintf("%d cœurs", runtime.NumCPU())))

	return texte
}
