⚡ Diag-Pro
<img width="994" height="605" alt="Capture d’écran 2026-12-23 à 11 10 17" src="https://github.com/user-attachments/assets/5918a64a-b697-4a3d-a1e0-9390ba9b30dc" />
<img width="994" height="605" alt="Capture d’écran 2026-12-23 à 11 10 34" src="https://github.com/user-attachments/assets/021289ee-2a3d-447c-9c42-d3bcf1610c09" />
<img width="994" height="605" alt="Capture d’écran 2026-12-23 à 11 10 58" src="https://github.com/user-attachments/assets/1cf4dd80-dd91-4830-8070-0fdc5007607e" />




Diag-Pro est un outil de diagnostic matériel, réseau et sécurité en ligne de commande (CLI), conçu pour les techniciens et dépanneurs informatiques. Développé en Go, il offre une interface interactive moderne dans le terminal tout en restant compilable en un seul fichier exécutable autonome (portable sur clé USB, sans aucune dépendance).

✨ Fonctionnalités (v1.0)

• 🖥️ Informations Matérielles : Identification instantanée du nom d'hôte, du système d'exploitation (Windows, macOS, Linux), de l'architecture processeur et du nombre de cœurs CPU.
• 🌐 Diagnostic Réseau :
	• Test de connectivité Internet brute (Ping TCP vers Cloudflare 1.1.1.1:53) avec calcul précis de la latence en millisecondes.
	• Vérification de la résolution DNS (google.com:80) pour isoler rapidement les pannes de noms de domaine.
• 🛡️ Scanner de Sécurité Parallèle : Analyse ultra-rapide (via Goroutines) de 16 ports critiques fréquemment ciblés (FTP, SSH, Telnet, HTTP/HTTPS, SMB, RDP, VNC, bases de données...).
• 📊 Historique & Détection d'Anomalies : Sauvegarde automatique des résultats au format rapport.json et comparaison intelligente avec le scan précédent pour signaler immédiatement tout nouveau port ouvert.
• 🎨 Interface Interactive Plein Écran : Navigation fluide au clavier avec mise en page centrée et encadrée grâce à l'écosystème Charm (Bubble Tea & Lip Gloss).

🚀 Installation & Utilisation


Lancer depuis les sources (nécessite Go 1.21+)

bash
git clone https://github.com/TON-PSEUDO/diag-pro.git
cd diag-pro
go mod tidy
go run .
Utilisez le code avec précaution.

Compiler un exécutable autonome (Portable)

• Sur macOS / Linux :bash
go build -o diag-pro .
./diag-pro
Utilisez le code avec précaution.
• Cross-compilation pour Windows (.exe) :bash
GOOS=windows GOARCH=amd64 go build -o diag-pro.exe .
Utilisez le code avec précaution.

Contrôles dans l'interface

• ↑ / ↓ (ou k / j) : Naviguer dans le menu
• Entrée : Lancer l'analyse sélectionnée
• q ou Ctrl + C : Quitter proprement

🗂️ Structure du projet

Afficher le code
Télécharger le diagramme au format SVG

🔮 Feuille de route — Version 2.0 (À venir)

Une version 2.0 verra le jour très prochainement pour transformer Diag-Pro en véritable agent de supervision autonome :
• ⚙️ Mode Surveillance en arrière-plan (Daemon) : Exécution silencieuse et périodique en tâche de fond sans intervention manuelle.
• 🔄 Comparaison continue & Sauvegarde incrémentale : Analyse automatique des ports ouverts à intervalles réguliers avec mise à jour continue du rapport de référence.
• 📧 Alertes E-mail en temps réel : Envoi automatique d'un mail de signalement au technicien dès qu'un nouveau port suspect s'ouvre sur le poste surveillé, accompagné d'un bilan quotidien.







👤 Auteur

Développé par Greg — Projet conçu pour le terrain et le dépannage informatique.
