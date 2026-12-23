package main

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"time"

	"github.com/charmbracelet/lipgloss"
)

type RapportScan struct {
	Date         string `json:"date"`
	PortsOuverts []int  `json:"ports_ouverts"`
}

func verifierEtSauvegarder(nouveauxPorts []int) string {
	nomFichier := "rapport.json"

	titreSection := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFD700"))
	okVert := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#00FF87"))
	alerteRouge := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FF5F56"))
	infoCyan := lipgloss.NewStyle().Foreground(lipgloss.Color("#00D7FF"))

	texte := titreSection.Render("[4] ANALYSE & HISTORIQUE") + "\n"

	// 1. Lecture de l'ancien rapport
	donnees, err := os.ReadFile(nomFichier)
	if err != nil {
		texte += fmt.Sprintf("  • %s\n", infoCyan.Render("Premier scan enregistré (aucun historique précédent)."))
	} else {
		var ancienRapport RapportScan
		json.Unmarshal(donnees, &ancienRapport)

		texte += fmt.Sprintf("  • Comparaison avec le scan du : %s\n", ancienRapport.Date)

		alerte := false
		for _, port := range nouveauxPorts {
			if !slices.Contains(ancienRapport.PortsOuverts, port) {
				texte += fmt.Sprintf("  🚨 %s\n", alerteRouge.Render(fmt.Sprintf("ALERTE NOUVEAU PORT OUVERT : %d !", port)))
				alerte = true
			}
		}

		if !alerte {
			texte += fmt.Sprintf("  • %s\n", okVert.Render("✓ Aucun changement suspect depuis le dernier scan."))
		}
	}

	// 2. Sauvegarde du nouveau rapport par-dessus l'ancien
	nouveauRapport := RapportScan{
		Date:         time.Now().Format("02/01/2006 15:04:05"),
		PortsOuverts: nouveauxPorts,
	}
	jsonBytes, _ := json.MarshalIndent(nouveauRapport, "", "  ")
	os.WriteFile(nomFichier, jsonBytes, 0644)

	texte += fmt.Sprintf("  💾 %s\n", infoCyan.Render("Rapport sauvegardé dans rapport.json"))
	return texte
}

// Fonction pour l'option 3 du menu : "Voir le dernier Rapport"
func lireDernierRapport() string {
	titreSection := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFD700"))
	alerteRouge := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FF5F56"))
	infoCyan := lipgloss.NewStyle().Foreground(lipgloss.Color("#00D7FF"))

	texte := titreSection.Render("📄 DERNIER RAPPORT ENREGISTRÉ") + "\n\n"

	donnees, err := os.ReadFile("rapport.json")
	if err != nil {
		return texte + alerteRouge.Render("  Aucun rapport trouvé. Lance d'abord un diagnostic !")
	}

	texte += infoCyan.Render(string(donnees))
	return texte
}
