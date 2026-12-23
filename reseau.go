package main

import (
	"fmt"
	"net"
	"time"

	"github.com/charmbracelet/lipgloss"
)

func afficherInfosReseau() string {
	// 1. Styles Lip Gloss pour cette section
	titreSection := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFD700")) // Jaune Or
	okVert := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#00FF87"))       // Vert
	alerteRouge := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FF5F56"))  // Rouge
	infoJaune := lipgloss.NewStyle().Foreground(lipgloss.Color("#FFD700"))               // Jaune

	texte := titreSection.Render("[2] DIAGNOSTIC RÉSEAU") + "\n"

	// 2. Test Ping IP + Chronomètre de latence
	debut := time.Now()
	conn, err := net.DialTimeout("tcp", "1.1.1.1:53", 2*time.Second)
	latence := time.Since(debut)

	if err != nil {
		texte += fmt.Sprintf("  • Accès Internet : %s\n", alerteRouge.Render("❌ HORS LIGNE"))
	} else {
		conn.Close()
		texte += fmt.Sprintf("  • Accès Internet : %s\n", okVert.Render("✅ CONNECTÉ"))

		if latence <= 50*time.Millisecond {
			texte += fmt.Sprintf("    ↳ Latence      : %s\n", okVert.Render(fmt.Sprintf("%v (Rapide)", latence.Round(time.Millisecond))))
		} else {
			texte += fmt.Sprintf("    ↳ Latence      : %s\n", infoJaune.Render(fmt.Sprintf("%v (Lente)", latence.Round(time.Millisecond))))
		}
	}

	// 3. Test Résolution DNS
	conn, err = net.DialTimeout("tcp", "google.com:80", 2*time.Second)
	if err != nil {
		texte += fmt.Sprintf("  • Test DNS       : %s\n", alerteRouge.Render("❌ Erreur de résolution"))
	} else {
		conn.Close()
		texte += fmt.Sprintf("  • Test DNS       : %s\n", okVert.Render("✅ OK"))
	}

	return texte
}
