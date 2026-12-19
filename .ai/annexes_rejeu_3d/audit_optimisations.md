# Audit d'optimisation de la préparation d'un rejeu 3D (item 0.8)

Date : 2026-11-29. Auditeur : agent Fable, lecture seule. Code : dépôt public du contributeur
(`llampwall/installation-08`), HEAD `2b783f4a` du 2026-11-23. Chemins relatifs à ce dépôt.
Mesures : journaux de son application sur le poste du user, versions du 17 au 19/11 (fichiers au
format 3 ; le HEAD est au format 7, les durées ont pu bouger). Les cinq matchs mesurés sont sur des
cartes Forge ; pour les cartes natives, seuls les chiffres du contributeur (Streets : environ 2 min en
Standard, 8 min en High, `docs/KNOWN-ISSUES.md`).

Écart avec le plan : l'item 0.8 devait suivre 0.2 (source reçu) et 0.3 (mesures M-1). Le source est
public, et les mesures viennent du journal de l'application (règle du contributeur : pas de mesure
avant / après, un gain se rapporte depuis le journal sur un lancement normal).

## Ce que sont les jobs (vérifié)

- Job « carte » : maillage du monde, `maps/<clé>.glb` (`cmd/infinite-theater-3d/serve_mapmesh.go:47-60`).
  Pour une carte Forge, seulement le canevas : 2,8 s.
- Job « variant:<match> » : objets posés par la variante, écrits par match dans
  `matches/<id>/variant.glb` (`variantroutes.go:81-122`). Sur une carte Forge, tout le poids :
  3 086 à 4 945 objets, 428 à 961 images.
- Suffixe « .high » : même job, textures de côté double (`third_party/map-images/himap/textures_monde.go:34-37`).
- Chaîne en trois passes (`internal/mapmesh/mapmesh.go:228-257`) : lecture du jeu et GLB intermédiaire
  aux images encodées en PNG ou JPEG 85, sur un seul cœur (`himap/glb_couches.go:46`, `:278-322`) ;
  puis redécodage et encodage KTX2 (UASTC 1, Zstandard 19) sur la moitié des cœurs
  (`internal/texcompress/texcompress.go:124-134`, `:549-582`) ; puis meshoptimizer, négligeable.
- Une seule file, un job à la fois, jamais interrompu (`internal/meshjobs/runner.go:360-365`, `:440-443`).

## Coût d'ouverture d'un match

| Variante | Lecture du jeu | GLB intermédiaire | Passe textures | Total |
|---|---|---|---|---|
| Standard, 428 images | 1,8 s | 8,8 s | 13,9 s | 24,7 s |
| Standard, 961 images | 8,0 s | 19,5 s | 30,1 s | 58 s |
| High, 428 images | 2,7 s | 32 s | 55,6 s | 90,5 s |

Autres étapes : décodage du film 5 à 6 s (vérifié) ; attente derrière un build de bibliothèque, jusqu'à
1 min 57 mesurée (armes), « dix minutes » selon un commentaire de `runner.go:362` ; chargement dans le
navigateur 11 à 20 s à froid (mesures du contributeur). Carte déjà construite : décodage puis
navigateur, environ 30 s. Autre mode sur la même carte Forge, ou après une mise à jour de l'application :
build complet de la variante (le mode et l'empreinte de l'exécutable sont dans la clé,
`variantroutes.go:53-79`). Sur le poste, tout ce qui est construit est au format 3, le HEAD attend 7 et
la mise à niveau sur place est désactivée (`mapmesh.go:319`) : tout se reconstruira.

## Propositions

| # | Proposition | Où | Gain rattaché à une mesure | Coût | Risque |
|---|---|---|---|---|---|
| P1 | Cache des KTX2 par empreinte du contenu, dossier borné | `texcompress.go:549-600` | 41 à 62 % des octets de texture identiques entre deux variantes Forge, 3 à 8 % de doublons dans un fichier (vérifié par lecture des GLB) ; jusqu'à toute la passe textures quand seul le mode ou le format change | M | Rendu nul ; disque à borner |
| P2 | Le match attendu passe devant un build de bibliothèque (annulé, remis en file) | `runner.go:360-390`, `:440-480` | Attente jusqu'à 1 min 57 mesurée ; cause probable du blocage de plus de 10 min du 17/11 (déduit) | S à M | Reprise des bibliothèques à vérifier ; fichier touché le 18/11 |
| P3 | Clé du cache de variantes sans empreinte de l'exécutable (builds publiés), lien physique au lieu de copie, purge des orphelins | `variantroutes.go:53-79`, `:102`, `:117`, `internal/store/store.go:262` | 24,7 s à 1 min 30 évités après chaque mise à jour | S | Empreinte ajoutée exprès le 17/11 : à discuter |
| P4 | Supprimer l'aller-retour PNG/JPEG : version S (PNG rapide, sortie identique) ou M (pixels bruts, plus fidèle, tout se reconstruit) | `himap/glb_couches.go:278-322`, `texcompress.go:575-582` | Part de la phase à un cœur (8,8 à 32 s) : à mesurer d'abord | S ou M | Code de notre brique `halo-infinite-map-images` |
| P5 | Plus de cœurs pour la passe textures d'un build attendu | `texcompress.go:549-553` | À mesurer d'abord | S | Mémoire, plafond de pixels à poser |
| P6 | Index de collision commun à Standard et High | `serve_bvh.go`, `web/.../scene3d/mapModel.ts:678-720` | 1,9 s par carte, 5,7 à 21 Mo par carte | S | Faible |
| P7 | Préparer la carte dès le téléchargement du dernier match, option désactivée par défaut, jamais en High | `remote_routes.go:277-278` | Tout le build sort du chemin d'ouverture (24,7 à 58 s) | S | Revient sur un retrait du 18/11 (37 min, 8 Go de pointe pour 17 matchs) : accord du contributeur requis |
| P8 | Téléchargement du film en parallèle borné | `fetch.go:214-243`, `:281-295` | Aucune durée journalisée : à mesurer d'abord | S | Faible |
| P9 | Navigateur : sondage de la variante toutes les 2 s (`web/src/screens/useVariantLayer.ts:51`) | | Jusqu'à 2 s par build | S | Faible |

Écartés : chargement partiel de la géométrie (GLB lu d'un bloc, `Replay3DView.tsx:90`,
`mapModel.ts:470-473` ; format découpé, coût L, aucune mesure, conflit avec ses chantiers) ; mise en
commun Standard / High des textures (6 % seulement). Cache des textures d'armes entre matchs : déjà
dans son `docs/TODO.md`.

Ordre recommandé : P1 (avec une ligne de journal « GLB écrit » pour mesurer P4), P2, P3.
Statut : propositions à retenir ou écarter par le user.

## Seconde passe (2026-11-29) : repenser l'enchaînement

Question : rendre un match regardable le plus tôt possible après sa fin, quitte à changer l'ordre.
Conclusion : le gain principal vient de sortir le build du chemin d'ouverture, pas de l'accélérer.

| Piste | Verdict | Preuve | Coût |
|---|---|---|---|
| Afficher tôt, améliorer ensuite | Faisable : la vue pose et remplace la couche d'objets sans recharger | `replayScene3d.ts:455-458` (relu par le pilote) ; repli Standard pendant un High `screens/useVariantLayer.ts:44-49` ; l'état « en attente » retient l'écran (`screens/MatchViewScreen.tsx:376-380`) | S (ne plus retenir l'écran), M (couche provisoire géométrie aux teintes unies : 2 à 9 s au lieu de 24,7 s à 1 min 30) |
| Catalogue d'objets Forge construit une fois | Réfutée : géométrie déjà instanciée (186 à 404 maillages pour 5 761 à 9 736 placements), 21 % de réemploi entre variantes, matériaux propres à chaque variante | Comptage des GLB du poste | — |
| Dépôt de textures partagé, nommé par empreinte, pour les couches Forge | Retenue à la place : 42 % des octets de texture communs, textures = 59 à 74 % du fichier en Standard, 85 à 91 % en High ; mécanisme déjà employé pour armures et première personne (`himap/glb_images_externes.go`, `internal/firstperson/library.go:275`) | Empreintes des GLB | M, montée de format |
| Lancer avant le film | Faisable : la carte et sa version sont dans les statistiques dès la fin du match ; aujourd'hui film, puis statistiques, puis build (`fetch.go:159-167`, relu par le pilote) ; obstacle : le build lit la fiche écrite après décodage (`variantroutes.go:82-98`) | `stats-full.json` des matchs | M, accord du contributeur (retrait du 18/11) |
| Un fichier par carte tous modes | Possible : moins de 3 % des objets exclus par mode (105 sur 3 901, 24 sur 5 384) ; marquer puis filtrer au chargement | Journal | M, accord du contributeur |
| Préparer au repos | Très borné : 81 cartes et 465 paires carte-mode en Quick Play ; 37 min et 5,5 Go pour 17 matchs mesurés par le contributeur | `playlist.json`, `serve_startup.go:15-18` | M, après le dépôt de textures |
| High à la demande | Déjà fait ; reste : ouvrir en Standard puis passer en High sans recharger ; index de collision différable (1,9 s) | `docs/REFERENCE.md` | S |
| Cache navigateur entre ouvertures | Déjà dans son `docs/TODO.md` : le lui laisser | | — |

Enchaînement cible (durées déduites des mesures, non mesurées) : statistiques et variante dès la fin du
match ; build en arrière-plan pendant le téléchargement et le décodage du film (5 à 6 s) ; regardable à
« film + 6 s + 11 à 20 s de navigateur », en teintes unies si les textures ne sont pas finies, au lieu de
« film + 6 s + 27 s à 1 min 40 + 11 à 20 s » ; complet 10 à 45 s plus tard en Standard.
Non mesuré : le délai de mise à disposition du film par le service, plancher externe.

PR dans l'ordre proposé : (1) priorité au match attendu ; (2) statistiques et variante avant le film, build
lancé au téléchargement ; (3) ne plus retenir l'écran sur la couche Forge ; (4) dépôt de textures partagé
(remplace P1) ; (5) couche géométrie d'abord ; (6) un fichier par carte tous modes.
