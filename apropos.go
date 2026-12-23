package main

import "github.com/charmbracelet/lipgloss"

func afficherAPropos() string {
	// 1. On prépare les pinceaux (styles)
	titreSection := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#13a6d7"))
	valeurVerte := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#00FF87"))

	// 2. On crée la variable texte avec := et .Render()
	texte := titreSection.Render("ℹ️  À PROPOS DE DIAG-PRO ") + "\n\n"

	// 3. On ajoute les lignes suivantes avec +=
	texte += "• Logiciel : " + valeurVerte.Render("Diag-Pro v1.0") + "\n"
	texte += "• Auteur   : " + valeurVerte.Render("Greg") + "\n"
	texte += "• Rôle     : Outil de diagnostic matériel, réseau et sécurité\n"
	texte += "• Moteur   : Développé en Go avec Bubble Tea & Lip Gloss\n"

	return texte
}
