package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// --- 1. LES STYLES LIP GLOSS ---
var (
	// Le grand rectangle principal qui contient le menu + les résultats
	styleFenetre = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#00D7FF")).
			Padding(1, 3)

	// Le bandeau de titre tout en haut du rectangle
	styleTitre = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#000000")).
			Background(lipgloss.Color("#00D7FF")).
			Padding(0, 2).
			MarginBottom(1)

	// Option sélectionnée
	styleActif = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#00FF87"))

	// Options normales
	styleNormal = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#E4E4E4"))

	// Ligne de séparation entre le menu et le résultat
	styleSeparateur = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#00D7FF")).
			MarginTop(1).
			MarginBottom(1)

	// Aide en bas du rectangle
	styleAide = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#6C6C6C")).
			MarginTop(1)
)

// --- 2. LE MODEL ---
type model struct {
	choix    []string
	curseur  int
	resultat string
	largeur  int // Largeur de la fenêtre du terminal
	hauteur  int // Hauteur de la fenêtre du terminal
}

// --- 3. INIT ---
func (m model) Init() tea.Cmd {
	return nil
}

// --- 4. UPDATE ---
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	// Récupère automatiquement la taille du terminal pour centrer le rectangle
	case tea.WindowSizeMsg:
		m.largeur = msg.Width
		m.hauteur = msg.Height

	// Gestion du clavier
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "up", "k":
			if m.curseur > 0 {
				m.curseur--
			}
		case "down", "j":
			if m.curseur < len(m.choix)-1 {
				m.curseur++
			}
		case "enter":
			switch m.curseur {
			case 0: // Diagnostic Complet
				textePorts, listeOuverts := scannerPorts()
				texteRapport := verifierEtSauvegarder(listeOuverts)
				m.resultat = computeur() + "\n" + afficherInfosReseau() + "\n" + textePorts + "\n" + texteRapport
			case 1: // Scanner uniquement les Ports
				textePorts, listeOuverts := scannerPorts()
				texteRapport := verifierEtSauvegarder(listeOuverts)
				m.resultat = textePorts + "\n" + texteRapport
			case 2: // Voir le dernier Rapport
				m.resultat = lireDernierRapport()
			case 3: // À propos
				m.resultat = afficherAPropos()
			case 4: // Quitter
				return m, tea.Quit
			}
		}
	}
	return m, nil
}

// --- 5. VIEW ---
func (m model) View() string {
	// 1. Le titre en haut à l'intérieur du rectangle
	contenu := styleTitre.Render("⚡ DIAG-PRO • CONSOLE TECHNICIEN") + "\n\n"

	// 2. Le menu complet à l'intérieur du rectangle
	for i, option := range m.choix {
		if m.curseur == i {
			contenu += styleActif.Render("👉 "+option) + "\n"
		} else {
			contenu += styleNormal.Render("   "+option) + "\n"
		}
	}

	// 3. Les résultats du scan (toujours à l'intérieur du rectangle, sous une ligne)
	if m.resultat != "" {
		contenu += styleSeparateur.Render("────────────────────────────────────────────") + "\n"
		contenu += m.resultat + "\n"
	}

	// 4. L'aide en bas à l'intérieur du rectangle
	contenu += styleAide.Render("↑/↓ : Naviguer • Entrée : Valider • q : Quitter")

	// 5. On enferme tout dans le rectangle arrondi...
	rectangle := styleFenetre.Render(contenu)

	// 6. ...et on centre ce rectangle au beau milieu de l'écran !
	return lipgloss.Place(m.largeur, m.hauteur, lipgloss.Center, lipgloss.Center, rectangle)
}

func main() {
	menuDepart := model{
		choix: []string{
			"Lancer le Diagnostic Complet",
			"Scanner uniquement les Ports",
			"Voir le dernier Rapport",
			"À propos",
			"Quitter",
		},
	}

	// tea.WithAltScreen() ouvre l'app en plein écran proprement !
	p := tea.NewProgram(menuDepart, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Println("Erreur :", err)
		os.Exit(1)
	}
}
