# Étape 0 — item 0.9 : mesures au navigateur (2026-12-06)

Conditions : site construit en version de production (`vite build`, branche d'intégration), serveur de la release
lancé sur une copie des bases (port 8137, sans jetons, chemins des réglages vers des dossiers vides), Chrome piloté,
fenêtre 1600 x 900. Les captures montrent des pseudos de joueurs : elles ne sont pas versionnées.

## 1. Bannière du score en Grand combat à drapeau (C.9) : REPRODUIT

- Match de capture du drapeau en Grand combat en équipe sur Ravin Parasite : aucune bannière de score au-dessus de la
  carte, à 0:00. Sur le même écran, un Assassin en équipe sur Detachment affiche la bannière (score, chrono, score).
- Sur ce match, la liste des joueurs n'affiche pas non plus la colonne F / M / A ni les armes portées, et la frise n'a
  pas de piste « Temps forts ». À chercher par C.9 : ce que le document de ce rejeu ne porte pas (calque du score).

## 2. Bulles et noms à 100 % et à 200 % (C.1) : REPRODUIT

- À 100 % (un pixel d'écran par pixel CSS), les noms sur la carte ont à peu près la taille du texte de la liste.
- À 200 %, la toile passe de 1119 x 472 à 2238 x 944 pixels, et les noms sur la carte sortent environ deux fois plus
  grands que le texte de la liste voisine (qui, lui, garde sa taille CSS). Les noms se chevauchent au départ.

## 3. Légende « Probabilité de réapparition » (C.4) : REPRODUIT, selon la largeur

- À 1600 de large, la légende ne recouvre aucune étiquette : rien à voir.
- À 1150 de large, la légende recouvre la carte ; le fond de carte et les étiquettes de zone (« Plateforme nord »,
  « Grande cour nord ») se lisent au travers. La légende est dessinée sur la toile, pas en HTML.

## 4. Changement de fond et d'étage (C.10) : aucun blocage du fil principal, mais une attente visible

Mesure : à chaque clic, plus longue image, tâches longues (plus de 50 ms) et instant où la toile cesse de changer
(empreinte de la toile relevée à chaque image, rejeu à l'arrêt). Carte : Ravin Parasite (grande carte).

| Geste | Premier changement | Toile stable | Tâche longue |
|---|---|---|---|
| vers Relief (premier) | 1 ms | 197 ms | aucune |
| Relief vers Plan | 16 ms | 1 032 ms | aucune |
| vers Rendu (premier) | 21 ms | 2 932 ms | aucune |
| Rendu vers Relief | 11 ms | 907 ms | aucune |
| premier étage (Bas) | 277 ms | 540 ms | aucune |
| étage suivant | 310 ms | 590 ms | aucune |
| retour à « Tout » | 50 ms | 58 ms | aucune |
| étage, deuxième passage | 50 ms | 306 à 316 ms | aucune |
| Relief vers Plan, deuxième fois | 32 ms | 1 032 ms | aucune |

- Aucune tâche longue, plus longue image à 38 ms : le fil principal ne se bloque jamais. Sur Detachment (petite carte),
  même constat.
- La console ne porte pas `[replay-relief] worker indisponible` : pas de repli sur le fil principal.
- L'attente ressentie vient donc d'ailleurs : le retour au Plan met 1 032 ms les deux fois (durée fixe, à chercher :
  fondu ou attente), le premier Rendu 2,9 s (chargement de l'image), un premier étage 0,3 s avant tout changement.
- Non mesuré : l'étage sur une carte tournée (le choix « 90° » n'a rien changé à la toile sur cette carte), donc le
  candidat « clé des tranches qui inclut l'orientation » reste sans mesure.

Conséquence pour C.10 : pas de correctif du moteur du relief sur ces mesures ; chercher la durée fixe d'une seconde
du retour au Plan et l'attente de 0,3 s du premier étage, corriger seulement si la cause est un délai posé à la main.
