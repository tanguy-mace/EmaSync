# EmaSync

Client léger et unifié pour consulter vos **mails** (`webmail.etu.mines-ales.fr`) et votre **emploi du temps** (`vecu-etudiant-eleves-2.mines-ales.fr`) d’**IMT Mines Alès**, sur ordinateur et sur Android.

- **Interface épurée** en thème clair ou sombre, pensée pour la lisibilité.
- **Sur PC (Windows / macOS / Linux)** : mails et emploi du temps côte à côte avec séparation redimensionnable et frappe directe pour rechercher/filtrer vos mails.
- **Sur mobile / Android** : application autonome avec navigation inférieure à deux onglets (*Mails* / *Emploi du temps*).
- **100 % local** : aucun serveur intermédiaire, vos identifiants restent chiffrés localement sur votre appareil.

---

## Téléchargement & lancement

Téléchargez le fichier correspondant à votre appareil dans la dernière **[GitHub Release](https://github.com/tanguy-mace/EmaSync/releases/latest)** :

### Windows
1. Téléchargez **`EmaSync-Windows-amd64.exe`**.
2. Double-cliquez dessus : EmaSync démarre en arrière-plan et ouvre automatiquement votre navigateur sur `http://127.0.0.1:8420`.
   *(Au premier lancement, si SmartScreen apparaît : « Informations complémentaires » → « Exécuter quand même ».)*

### macOS
1. Téléchargez **`EmaSync-macOS-arm64.zip`** (puce Apple M1/M2/M3/M4) ou **`EmaSync-macOS-amd64.zip`** (Intel).
2. Décompressez l’archive, glissez `EmaSync.app` dans *Applications* puis ouvrez-le.
   *(Au premier lancement : clic droit → « Ouvrir », ou `xattr -cr EmaSync.app` dans le Terminal.)*

### Linux
1. Téléchargez **`EmaSync-Linux-amd64.AppImage`** (ou le binaire **`EmaSync-Linux-amd64`**).
2. Rendez-le exécutable et lancez-le :
   ```bash
   chmod +x EmaSync-Linux-amd64.AppImage
   ./EmaSync-Linux-amd64.AppImage
   ```

### Android
1. Téléchargez **`EmaSync-Android-arm64.apk`** sur votre téléphone.
2. Ouvrez le fichier pour installer l’application (autorisez l’installation depuis des sources inconnues si demandé).

---

## Connexion

Entrez uniquement votre identifiant (`prenom.nom`) — le suffixe `@etu.mines-ales.fr` est déjà ajouté — et votre mot de passe étudiant habituel.

---

## Compilation depuis les sources (développeurs)

Prérequis : **Go 1.24+**, **Node.js 20+** (et Android SDK + JDK 21 pour l’APK).

```bash
# Compiler et lancer la version desktop (ouvre le navigateur automatiquement)
make run

# Compiler tous les binaires desktop dans dist/release/
make release

# Compiler l'APK Android (et l'installer via ADB avec install-android)
make android
make install-android
```
