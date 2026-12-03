# PLAN — Correctifs des défauts relevés par le contrôle sur preuve de l'artefact des vérifications (2026-12-03)

Statut : **accord du user le 2026-12-03 (« Oui pour les trois » : lancer les correctifs, maquette de l'élimination
liée à un objectif, texte « 343 Mickey > Madina97294 » pour un bot).**

Contrat d'exécution : skill `plan-execution` (complément `levelup-plan`). Statuts : `[x]` fait et vérifié, `[~]`
couvert ailleurs (référence), `[!]` non traité (motif écrit). Aucune case vide à la clôture. Zéro correctif hors
périmètre : toute découverte va dans « Découvertes ». Reprise de session : relire ce fichier, reprendre à la première
case sans statut de l'étape en cours.

## 0. Objectif et critère de succès

Objectif : corriger les défauts certains relevés le 2026-12-02 dans l'artefact des vérifications
(https://claude.ai/artifact/P9VJKKbSDsQu1PUBjyGwTv, lignes à l'état « problème » écrites par le contrôle de Claude),
et présenter au user une maquette pour l'élimination liée à un objectif.

Critère de succès : pour chaque item ci-dessous, la reproduction qui montrait le défaut (script de capture, mesure ou
requête du contrôle du 02/12, sous le scratchpad de la session) ne le montre plus sur la branche intégrée ; les gates
de chaque piste passent ; la ligne correspondante de l'artefact porte « Corrigé le 03/12, à revoir » et repasse à
« à faire ».

## 1. Branches et environnement

- Base : `origin/release/v8.3.0` (28398bcdd5). Branche d'intégration : `fix/verifs-2026-12-03`, dans le worktree
  `C:\Users\Guillaume\Downloads\Scripts\LevelUp-wt-fix-verifs`.
- Une branche et un worktree par piste, sous `C:\Users\Guillaume\Downloads\Scripts\` : `LevelUp-wt-fix-<piste>`,
  branche `fix/verifs-<piste>`. Aucune jonction dans un worktree.
- Serveur de dev : celui du pilote, sur les données du dépôt (`data/`), port 8000, sans authentification, synchro
  automatique coupée pendant le chantier puis rétablie. Chaque piste web sert SON front sur son port (Vite, proxy vers
  8000) : A 5181, B 5182, C 5183, D 5184. Les captures passent par le navigateur sans fenêtre du pilote
  (`scratchpad/tools/pw.mjs`, `BASE` passé par variable d'environnement), jamais par le navigateur MCP.
- Gates par piste : `npx vitest run <dossiers touchés> --maxWorkers=2`, `npm run typecheck`, `npx eslint <fichiers
  touchés>`, `npm run lint:colors` si une couleur bouge ; Go : `go test` des paquets touchés (+ `-tags=integration` si
  un écrivain de fichier ou de base est touché). Avant de pousser, sur la branche intégrée et par le pilote seul :
  `npx vitest run` complet, `npm run typecheck`, `npm run lint`, `go test ./...` des paquets touchés.

## 2. Décisions

- **D-1** (user, 2026-12-03) : une élimination faite par un bot s'écrit dans le fil comme celle d'un humain,
  « 343 Mickey > Madina97294 », avec son arme si le film la donne.
- **D-2** (user, 2026-12-03) : l'aspect d'une élimination liée à un objectif passe d'abord par une maquette (page HTML
  simple qui défile, interactive, chaque état activé avant publication) ; le code n'est écrit qu'après validation
  écrite du user (étape M.2). La ligne isolée « 1:51 Biggreenstik a éliminé un défenseur de base » (Bases Goulet paria)
  est montrée dans la maquette comme cas à trancher.
- **D-3** : le fil montre toutes les éliminations du document de rejeu, y compris celle qui tombe après la fin affichée
  du chrono (elle s'affiche au dernier instant du chrono). Le décompte du fil égale celui de la tuile.
- **D-4** : dans tout tableau à tri commun, une valeur absente est toujours en dernier, dans les deux sens de tri
  (promesse des notes de version 8.2).
- **D-5** : un nom de citation tient sur deux lignes au plus, en français et en anglais, sans être coupé, à 1 100 et
  1 440 px ; moyen : la zone de nom prend la largeur de la carte, puis, s'il le faut, une taille de police plus petite
  d'un cran pour les noms longs. Jamais trois lignes.
- **D-6** : au Cinéma, les menus de la barre de lecture (Caméra, Vitesse) et la fenêtre d'export s'affichent en entier,
  par-dessus la carte.
- **D-7** : au Cinéma, la barre de lecture tient sur deux rangées au plus, à toute largeur où la colonne des équipes est
  à droite (mesuré de 1 104 à 1 373 px).
- **D-8** : le panneau des réglages du rejeu reste dans le bloc de la page, ne recouvre ni son bouton ni la barre de
  lecture, dans les deux cadres, à 1 366, 1 440 et 1 920 px ; s'il manque de hauteur, il défile à l'intérieur.
- **D-9** : le bouton des réglages ne recouvre pas la colonne des équipes (recouvrement mesuré : 0 px).
- **D-10** : les étiquettes des flèches hors cadre restent entières dans le canevas, ne se recouvrent pas, et portent
  l'icône et le compte de l'antagoniste comme devant le nom ; la légende « Probabilité de réapparition » ne se pose pas
  sur le fil posé au Cinéma.
- **D-11** : les préréglages de période (7, 30, 90 jours) envoient la période dans le même format que la période
  choisie à la main, celui que le serveur accepte ; aucun changement côté serveur.
- **D-12** : dans la matrice des Tendances, chaque case mesurée écrit sa valeur (texte déjà formaté par l'API), plus
  jamais « — ».
- **D-13** : les graphiques de la chronologie d'un match partagent le même axe du temps, aligné au pixel près (écart
  ≤ 4 px), sur tous les modes.
- **D-14** : dans le bandeau du joueur de l'Accueil, la rangée de progression (libellé, XP, barre, pourcentage) se lit
  sur un fond uni sombre, comme avant le chantier de la largeur ; l'image ne passe pas dessus.
- **D-15** : dans la barre repliée de la page du match, aucun élément ne se recouvre entre 900 et 1 920 px ; rang,
  résultat, performance et mainmise restent visibles à partir de 1 000 px.
- **D-16** : en thème clair, un texte posé sur une image garde un voile sombre et un texte clair (bandeaux de pass,
  cartes Némésis et Souffre-douleur de la page du match).
- **D-17** : en anglais, la page Achievements n'écrit plus « créés » ni « complétés » (libellés des manifestes). Le
  titre d'un défi enregistré en français à sa création reste tel quel (donnée) : découverte, hors périmètre.
- **D-18** : l'infobulle du fond Relief ne parle plus de « gris teinté » (« tinted grey ») dans la Tactique et
  « Occupation du terrain », comme dans le rejeu.
- **D-19** : quand l'application refait un rejeu, elle supprime le fichier brut `{short8}.json` du même match une fois
  le nouveau `{short8}.json.gz` écrit et relu ; jamais avant, jamais un autre fichier.
- **D-20** : la réponse du serveur sur l'état du suivi en direct ne liste pas deux fois le même joueur ; le tableau
  « Watcher présence Xbox » de l'administration a une clé de ligne unique.

Décisions du pilote après l'étape 0 (2026-12-03, annexe `annexes_correctifs_verifs/localisation.md`) :

- **D-21** (amende D-11) : la période choisie à la main est refusée aussi ; toute période (préréglage, saisie à la
  main, saison) est convertie au format accepté par le serveur au moment de l'envoi, en un seul point du front, sans
  changement serveur.
- **D-22** (précise D-7) : pour tenir en deux rangées dès 1 104 px, la frise partage sa rangée avec le zoom, la
  capture, l'export et les cadres ; la lecture, le temps, la vitesse et le son forment l'autre rangée.
- **D-23** (précise D-9) : on corrige la cause, la carte dessinée trop large (24 px), pas seulement la place du bouton.
- **D-24** (précise D-16) : les cartes Némésis et Souffre-douleur de la page du match gardent en thème clair le fond
  sombre et le texte clair qu'elles ont en thème sombre (lettre de la ligne : « voiles sombres comme avant »).
- **D-25** (précise D-1) : une élimination par un bot s'écrit sans icône d'arme quand le film ne donne pas l'arme.

Réservé au user : validation de la maquette (M.2), fusion dans `main`, publication.

## 3. Étapes et pistes

Effort : R rapide, M moyen. Modèle : Sonnet sauf mention.

### Étape 0 — Localisation (Fable, rapide)

- [x] 0.1 (fait le 03/12, annexe écrite, 18 causes vérifiées, C.3 déduite) Pour chaque item des pistes A à E : fichier et ligne de la cause, recoupés sur la branche de base ; annexe
  `.ai/annexes_correctifs_verifs/localisation.md`. Un item dont la cause n'est pas trouvée est signalé au pilote.
- Gate : chaque item a sa cause (fichier:ligne) et sa reproduction (script ou mesure du 02/12, ou nouvelle).

### Pistes parallèles (après l'étape 0)

**A — Fil du rejeu** (worktree `LevelUp-wt-fix-a`, port 5181)
- [ ] A.1 (M) D-1 : éliminations d'un bot avec leur tueur dans le fil (Detachment Assassin en équipe du 10/11, Illusion
  Super Fiesta, Behemoth). Test d'abord (rouge puis vert).
- [ ] A.2 (M) D-3 : dernière élimination de Behemoth Super Fiesta présente au fil ; décompte fil = tuile sur 10 matchs.

**B — Mise en page du rejeu** (worktree `LevelUp-wt-fix-b`, port 5182)
- [ ] B.1 (R) D-6 menus et export au Cinéma.
- [ ] B.2 (M) D-7 barre sur deux rangées au plus.
- [ ] B.3 (M) D-8 panneau des réglages.
- [ ] B.4 (R) D-9 bouton des réglages.
- [ ] B.5 (M) D-10 étiquettes de bord et légende de probabilité.

**C — Pages : périodes, graphiques, en-têtes** (worktree `LevelUp-wt-fix-c`, port 5183)
- [ ] C.1 (R) D-11 périodes prédéfinies (Sessions, Escouade, toute page à filtres).
- [ ] C.2 (R) D-12 matrice des Tendances.
- [ ] C.3 (M) D-13 axe du temps des graphiques du match (CTF Houseki du 10/11).
- [ ] C.4 (R) D-14 rangée de progression de l'Accueil.
- [ ] C.5 (M) D-15 barre repliée du match.

**D — Pages : tableaux, thème, langues** (worktree `LevelUp-wt-fix-d`, port 5184)
- [ ] D.1 (R) D-4 tri des valeurs absentes (Classement et tout tableau du tri commun).
- [ ] D.2 (R) D-16 thème clair.
- [ ] D.3 (R) D-17 libellés anglais d'Achievements.
- [ ] D.4 (R) D-5 noms de citations.
- [ ] D.5 (R) D-18 texte de l'infobulle du Relief.
- [ ] D.6 (R) D-20 côté web : clé de ligne unique du tableau du suivi en direct.

**E — Serveur** (worktree `LevelUp-wt-fix-e`, Go seulement)
- [ ] E.1 (M) D-19 suppression du fichier brut quand un rejeu est refait (test sur dossier temporaire : brut présent,
  rejeu refait, brut retiré ; échec d'écriture : brut gardé). Gate `-tags=integration` du paquet touché.
- [ ] E.2 (R) D-20 côté serveur : pas de doublon dans l'état du suivi en direct (test).

**M — Maquette de l'élimination liée à un objectif**
- [x] M.1 (M) Maquette publiée (D-2) : https://claude.ai/artifact/KbK5FDFP8Kqw42bAkgnbd4, trois habillages en lecture
  et la ligne isolée à trancher ; ligne ajoutée à l'artefact des vérifications.
- [x] M.2 Décision du user le 2026-12-03 : « on garde comme c'est aujourd'hui, ça me satisfait en l'état ». Aucun
  habillage codé, la ligne de 1:51 reste seule ; lignes de l'artefact passées à « bon » avec la décision.

### Intégration et clôture (pilote)

- [ ] I.1 Fusion des pistes A à E dans `fix/verifs-2026-12-03` ; avant chaque fusion, gardes du front et tests de la
  piste rejoués par le pilote ; branche de piste supprimée après fusion.
- [ ] I.2 Suite complète du front, typecheck, lint, tests Go des paquets touchés, sur la branche intégrée.
- [ ] I.3 Reproductions du 02/12 rejouées sur le front intégré : défaut absent pour chaque item.
- [ ] I.4 Revue adversariale du diff cumulé (Fable, une ronde) ; P0 et P1 corrigés, P2 au backlog.
- [ ] I.5 Poussée sur `release/v8.3.0` (avance rapide ou fusion), CI lue jusqu'au vert.
- [ ] I.6 Artefact des vérifications : chaque ligne corrigée repasse à « à faire » avec « Corrigé le 03/12, à revoir » ;
  journal `.ai/thought_log.md` ; worktrees retirés (sans jonction, recomptage des films avant et après).

## 4. Découvertes

(à remplir pendant l'exécution, une ligne chacune)

- Titre d'un défi enregistré en français à sa création, affiché tel quel en anglais (Achievements) : donnée, hors
  périmètre (D-17).
- Bannière du score absente en haut de la carte sur un BTB à drapeau (Ravin Parasite) : à confirmer par le user, hors
  périmètre.

## 5. Journal du plan

- 2026-12-03 : plan écrit, accord du user.
- 2026-12-03 : maquette publiée ; décision du user : affichage actuel gardé (M clos sans code).
