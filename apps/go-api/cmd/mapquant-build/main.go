// cmd/mapquant-build — produit le catalogue des BORNES DE QUANTIFICATION PAR CARTE à
// partir des .module du jeu installé, et l'écrit dans
// data/titles/{slug}/reference/map_quant_bounds.json (PathResolver).
//
// Le film ne porte que des indices de quantum ; les bornes (`world bounds x/y/z` du tag sbsp
// de la RÉGION JOUÉE de la carte, la 0 sauf déclaration, cf. `himap.BSPQuantification`) ne vivent
// que dans le module de la carte. Sans elles, aucune coordonnée monde n'est produite (refus
// explicite côté décodeur). Chaque entrée porte aussi la table par index de région (regions.go).
//
// Le lien nom de carte affiché -> dossier de module est déclaré ici, EXPLICITEMENT, et
// n'est retenu que lorsqu'il est établi hors de toute mesure (identité du nom, ou preuve
// externe citée). Les cartes dont le module n'est pas établi sont ABSENTES du catalogue :
// l'API préfère refuser que produire une coordonnée fausse.
//
// Usage : CGO_ENABLED=1 go run ./cmd/mapquant-build [--levels DIR] [--title slug] [--out FILE]
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"levelup/go-api/internal/domain/title"

	"github.com/JGtm/halo-infinite-film-decoder/decfilm"

	"github.com/JGtm/halo-infinite-map-images/himap"
)

// deployVariant : les bornes monde du BSP se lisent dans le build serveur dédié. La racine
// de l'installation est résolue par himap.LevelsDir (emplacements connus ou
// LEVELUP_HALO_DEPLOY), jamais écrite en dur ici.
const deployVariant = "ds"

// mapModule associe le nom de carte affiché (celui de match_registry.map_name) au dossier
// du module. Chaque entrée porte la RAISON pour laquelle le lien est tenu pour établi.
//
// Toutes les entrées ci-dessous sauf Cliffhanger sont l'identité du nom (le module porte
// le nom de la carte, éventuellement préfixé par sa famille : ctf_, sgh_, va_, btb_).
// Cliffhanger : le module `ridgeline` est le SEUL dont les bornes reproduisent la capture
// live de DAT_14462cbe0[0] sur le film 000d5950 (x[-41.103,72.109] y[-56.607,57.212]
// z[-84.371,53.180], accord à 2,5e-4 unité près) — preuve externe, pas un appariement de
// largeurs.
//
// Vagabond : le module `fo08_wetland` est établi par le `level_id` du .mvar, pas par le
// nom. `vagabond_fo08_wetland.mvar` porte level_id 88891201 (0x054C5F41) ; balayé sur les
// modules de `deploy/any` + `deploy/ds`, il rend EXACTEMENT UNE occurrence,
// `multi/fo08_wetland/fo08_wetland-rtx-new.module` à +0x28, groupe `levl`. Témoin de la
// méthode : le level_id de Catalyst (−1044063363) rend de même une seule occurrence,
// `multi/catalyst`. Preuve externe à toute mesure de largeur (plan maître §J0.2, 2026-07-31).
// Vagabond est une carte Forge : `fo08_wetland` est sa TOILE, et c'est bien la toile qui
// porte les bornes de déquantification.
//
// Les 6 entrées du 2026-08-13 (Corpo, Deadlock, Oasis, Prism, Recharge, Scarr) sont
// établies par la MÊME méthode level_id, désormais REJOUABLE à la demande par l'instrument
// `TestPreuveLevelIDCartes` (libs/himap/himap/sonde_levelid_research_test.go, `-tags=gamefiles,research`) :
// level_id lu dans `<carte>_map.mvar` (variante par défaut, nom sans module), corroboré par
// le fichier-lien `<carte>_<module>.mvar`, unicité exigée sur les 64 modules de
// `any/levels` + `ds/levels`. Level_id mesurés (2026-08-13, unicité 1/1 chacun) :
//
//	Corpo     426470249  (0x196B6B69) -> fo11_blank (Forge : sa toile porte les bornes)
//	Deadlock  -785503777 (0xD12E29DF) -> btb_drydock
//	Oasis     -611378397 (0xDB8F1B23) -> btb_exiled
//	Prism     2068765158 (0x7B4ED9E6) -> sgh_crystalcaves
//	Recharge  -687782121 (0xD7014717) -> sgh_blueprint
//	Scarr     799711266  (0x2FAAA022) -> btb_engine
//
// Live Fire (level_id 1253388187 / 0x4AB52F9B -> `sgh_interlock`, unicité 1/1, rejouée par
// le même test) : son module ds ne porte AUCUN tag sbsp (mesuré le 2026-08-13,
// `himap.ErrAucunTagSbsp`) — la carte est restée hors catalogue jusqu'au 2026-08-27 (lot C
// catalogues). Ses régions de compression sont portées par `ds/globals/common` et résolues
// par `himap.RegionsBSPExternes` (le levl les référence par GlobalID, deux blocs donnent le
// même ordre — le critère moteur de sbsp_region.go, résolu à travers l'installation). La
// carte déclare 4 régions (index d'i0 sur 2 bits) et la région JOUÉE est la 1 — pas la 0 :
// preuve statique rejouée en continu par `himap.TestPreuveRegionsLiveFire` (les 48 ancres
// d'objectifs du catalogue tombent toutes dans la région 1, qui est aussi la plus petite
// englobante — le contrôle croisé historique), corroborée par ses 2 films (59 376/59 377
// records i0 à l'index 01, découpage lu [13 12 11] au gate 5 = [12 12 11] à l'index près).
// La déclaration vit dans `regionExterneDeclarations` ; toute carte dans ce cas SANS
// déclaration reste refusée : une région choisie par défaut serait une coordonnée devinée.
//
// Les 2 pilotes du lot fonds par map_id (2026-08-13), même méthode level_id, unicité 1/1
// chacun, rejoués en continu par `TestPreuveLevelIDCartes` :
//
//	Starboard -747133697 (0xD377A4FF) -> fo03_space   (Forge : sa toile porte les bornes)
//	Dredge    2123870979 (0x7E97B303) -> fo06_deepsea (Forge : idem)
//
// La MASSE du même lot (33 cartes Forge, 2026-08-13) : même méthode, même sonde. Le
// level_id d'une carte Forge désigne son CANEVAS — les cartes d'un même canevas portent
// donc le MÊME level_id (mesuré, unicité 1/1 par carte via son fichier-lien) :
//
//	fo05_desert  1804860316 (0x6B93FB9C) : Banished Narrows, Cliffside, Domicile,
//	             Fortitude, Kaiketsu, Shiro, Sylvanus
//	fo08_wetland 88891201   (0x054C5F41) : Dynasty, High Ground, Isolation, Kiken'na,
//	             Nemesis, Origin, Perilous, Refuge, Smallhalla (+ Vagabond, témoin)
//	fo09_academy 1437677928 (0x55B13968) : Absolution, Command, Fortress, Houseki,
//	             Obituary, The Pit
//	fo11_blank   426470249  (0x196B6B69) : Critical Dewpoint, Curfew, Elevation,
//	             Empyrean, Goliath, Opulence, Salvation, Shogun, Solitude, Takamanohara
//	             (+ Corpo, témoin)
//	fo13_frost   -992358985 (0xC4D9CDB7) : Snowbound
//
// LE RELIQUAT DU REGISTRE, INSTRUIT LE 2026-08-16 (PLAN_ALERTES_REPLAY_PARTOUT phase 3). Le
// lot du 2026-08-13 n'avait catalogue que les cartes Forge de 9 matchs et plus ; 22 cartes de
// 1 a 8 matchs restaient dehors. Leur module a ete PROUVE par la meme methode level_id (les
// 22 sont dans `preuvesLevelID`, unicite 1/1 chacune). Huit sont entrees le 2026-08-16 ; les
// QUATORZE AUTRES ont ete refusees par le controle `DetectI0Layout`, qui confronte les
// largeurs DEDUITES des bornes du module au decoupage LU dans le film. Verdict par CANEVAS
// (19 films) : ACCORD sur `fo08_wetland` 4/4 et `fo09_academy` 3/3 ; DESACCORD systematique
// sur `fo05_desert` 3/3, `fo11_blank` 7/7 et `fo13_frost` 2/2 — bornes -> [18 18 18], films
// -> [15 15 17].
//
// LA CAUSE, TROUVEE ET CORRIGEE LE 2026-08-16 (PLAN_BORNES_CANEVAS_FORGE) : ce binaire
// retenait `ReadModuleBSPBounds(...)[0]`, c'est-a-dire LE PLUS GROS TAG sbsp du module. La
// taille d'un tag mesure sa geometrie compilee, pas son role. Six modules de l'installation
// portent un DECOR LOINTAIN plus lourd que leur arene — les six canevas Forge `fo03_space`,
// `fo05_desert`, `fo06_deepsea`, `fo10_deadland`, `fo11_blank`, `fo13_frost` — et sur ceux-la
// le catalogue portait les bornes du decor (3 867 x 3 662 x 2 664 unites) quand le jeu
// quantifie dans l'arene (463 x 453 x 1 189). `fo08_wetland` et `fo09_academy` portent LES
// MEMES DEUX AABB : ils tombaient juste parce que leur arene pese plus d'octets, pas parce que
// le critere disait quelque chose de vrai.
//
// LE CRITERE EST DESORMAIS CELUI DU MOTEUR : `himap.BSPQuantification` lit l'ordre des REGIONS
// de compression dans le bloc structure-BSP du tag de niveau (`levl`) et retient la region 0 —
// celle que le composant i0 designe par defaut. Lisible sur les 29 modules porteurs de sbsp de
// l'installation, confirme par un controle croise independant (le plus petit AABB) sur les 29,
// et verrouille par `himap.TestBSPQuantificationTousModules`.
//
// PORTEE DE LA CORRECTION, mesuree sur le registre (snapshot v77+) : 21 entrees vivaient sur
// ces six canevas avec de fausses bornes — 11 sur `fo11_blank`, 7 sur `fo05_desert`, 1 sur
// `fo13_frost`, plus Starboard (`fo03_space`) et Dredge (`fo06_deepsea`) que le controle du
// 2026-08-16 n'avait jamais joues — soit 316 matchs. Les 14 cartes refusees entrent en meme
// temps (41 matchs). Cette correction ferme aussi le report « ecart vertical de ~1 270 m » du
// 2026-08-14 : ses cartes touchees sont sur ces canevas.
//
// Les huit entrees du 2026-08-16, toutes controlees ACCORD (Cole Protocol n'a aucun film : elle
// entre sur le controle de son CANEVAS, 3/3 — les bornes sont celles du module, pas de la
// carte) :
//
//	fo08_wetland  Thunderhead, Ronin, Rat's Nest, Scarlett's Landing
//	fo09_academy  Insolence, Merchant's Square, Urban Raid, Cole Protocol
//
// Les quatorze entrees du 2026-08-16 (PLAN_BORNES_CANEVAS_FORGE phase 2), debloquees par le
// changement de critere et controlees film par film :
//
//	fo11_blank   Ecotone, Threshold, Pharaoh, Credence, Disciple, Nadair, Warehouse
//	fo05_desert  Solution, Flood Gulch, Dawnbreaker, Vallaheim Firefight
//	fo13_frost   Outlook, Lattice - Ranked, 944396dd-5661-4a16-b1d8-a6053f762c55
//
// Detachment et Argyle sont des cartes Forge dont l'asset ne publie AUCUN fichier-lien de
// canevas : leur module se prouve par le level_id seul (`himap.TestSondeCanevasCartesOrphelines`,
// unicité exigée sur les modules `any/levels` + `ds/levels`), la méthode de
// `TestPreuveLevelIDCartes` moins la corroboration par le fichier-lien. Ce sont les mêmes
// canevas que `himap.CartesForge` déclare pour leurs fonds :
//
//	Detachment  1437677928 (0x55B13968) -> fo09_academy
//	Argyle      426470249  (0x196B6B69) -> fo11_blank   (couvre aussi « Argyle - Ranked »,
//	            même level_id, clé normalisée `argyle`)
//
// Serenity - Ranked, Interference et Vacancy - Ranked (2026-10-09) : cartes Forge dont la seule
// variante disponible est celle que la chaîne des films dépose au cache de données
// (`<cache>/mvar/<map_id>/map.mvar`). Même méthode level_id, unicité 1/1 chacune, rejouée par
// `himap.TestPreuveLevelIDCartesDuCache` :
//
//	Serenity - Ranked  88891201    (0x054C5F41) -> fo08_wetland
//	Interference       -992358985  (0xC4D9CDB7) -> fo13_frost
//	Vacancy - Ranked   1437677928  (0x55B13968) -> fo09_academy
//
// Ce sont les canevas que `himap.CartesForge` déclare pour les fonds de Serenity, Interference et
// Vacancy. Les clés normalisées (`serenity`, `interference`, `vacancy`) couvrent la base et sa
// variante « - Ranked ».
//
// Harvest (2026-10-18) : carte Forge (aucun module natif de ce nom sur le poste), variante
// téléchargée hors ligne sous `<cache>/mvar/ff6b8a12-6b95-4eac-8ee1-9ba4c985c2e0/map.mvar` ;
// même méthode, unicité 1/1, rejouée par `himap.TestPreuveLevelIDCartesDuCache` :
//
//	Harvest            426470249   (0x196B6B69) -> fo11_blank   (même level_id qu'Argyle)
//
// Boulevard (2026-12-09) : carte Forge sans module natif. Variante (asset 252e2a45-…) rapatriée
// sans jeton par `mapnav-fetch -fichier map.mvar` ; même méthode, unicité 1/1, rejouée par
// `TestPreuveLevelIDCartesDuCache` :
//
//	Boulevard          426470249   (0x196B6B69) -> fo11_blank   (même level_id qu'Argyle)
//
// Treize cartes Forge sans module natif (2026-12-09) : Alpha Site, Ardent Prayer, Courtyard,
// Diminished, Ghost Town, Ivory Tower, Lone Wolf, Megapolis, Powerhouse, Ruujaya, Security Zone,
// Showdown Arena et Yuletide. Variantes rapatriées sans jeton par `mapnav-fetch -fichier
// map.mvar` ; même méthode, unicité 1/1 sur les modules `any/levels` + `ds/levels`, rejouée par
// `TestPreuveLevelIDCartesDuCache` :
//
//	Megapolis                                         -747133697  (0xD377A4FF) -> fo03_space
//	Ghost Town                                        88891201    (0x054C5F41) -> fo08_wetland
//	Courtyard, Powerhouse, Lone Wolf                  1437677928  (0x55B13968) -> fo09_academy
//	Ivory Tower                                       -1110087915 (0xBDD56715) -> fo10_deadland
//	Showdown Arena, Ruujaya, Security Zone, Diminished,
//	Alpha Site, Ardent Prayer                         426470249   (0x196B6B69) -> fo11_blank
//	Yuletide                                          -992358985  (0xC4D9CDB7) -> fo13_frost
//
// Vacancy (asset 4fb5b69f-…) tombe aussi sur fo09_academy : la clé `vacancy` du catalogue, déjà
// portée par « Vacancy - Ranked », est confirmée sans nouvelle ligne.
//
// Les seize cartes Forge sans module natif encore absentes du catalogue
// (2026-10-26) : Arrival, Beaver Canyon, Canopy, Cold Storage, Exiled, Formation, Foundry,
// Gondolas, Guardian, Immolate, Kusini Bay, Narrows, Perdition, Skyblocks, Thunderbowl et
// Timberland Evolved. Même méthode level_id, unicité 1/1 par variante, rejouée par
// `himap.TestPreuveLevelIDCartesDuCache` (la variante se dépose sous `<cache>/mvar/<map_id>/
// map.mvar`, ou se rapatrie sans jeton par `mapnav-fetch -fichier map.mvar`) ; le canevas
// d'Arrival, Exiled et Kusini Bay est aussi celui de l'inventaire UGC versionné
// (`apps/go-api/cmd/mapcallouts-build/donnees/inventaire_rotation_ugc_2026-08-27.json`) :
//
//	Arrival, Formation                       -747133697  (0xD377A4FF) -> fo03_space
//	Canopy, Exiled, Guardian                 1804860316  (0x6B93FB9C) -> fo05_desert
//	Beaver Canyon, Gondolas, Timberland Evolved
//	                                         88891201    (0x054C5F41) -> fo08_wetland
//	Cold Storage, Foundry, Immolate, Kusini Bay, Perdition, Skyblocks, Thunderbowl
//	                                         426470249   (0x196B6B69) -> fo11_blank
//	Narrows                                  -992358985  (0xC4D9CDB7) -> fo13_frost
//
// Le catalogue est tenu par NOM : toute variante d'une même carte (« - Ranked », autre asset de
// même nom) hérite des bornes de son canevas. Sept assets de ces noms n'ont plus de variante
// publiée (la page UGC répond 404) et ne peuvent donc être rejoués par aucun level_id : Arrival
// 5e3e78c5, Exiled 31051f43, Immolate b3518c8b / 014f85f6 / 8e801fa1, Kusini Bay 7e1cb2dd /
// 6a995886. Leur appartenance au canevas de leur nom est une INFÉRENCE, non une preuve ; elle
// reste à confirmer film par film (`TestControleBornesFilms`) dès qu'un de leurs films existe.
//
// Narrows : le catalogue ne portait que l'identifiant d'asset (`944396dd-…`), clé du temps où
// l'API ne résolvait pas le nom d'affichage. Le registre dit désormais « Narrows » et la
// cuisson du rejeu ne présente que des NOMS au catalogue (`ReplayMapRepo`, jamais le map_id) :
// la clé UUID ne pouvait plus répondre. Les deux restent, la seconde couvrant les lignes du
// registre encore nommées par l'identifiant.
var mapModule = map[string]string{
	"Absolution":          "fo09_academy",
	"Alpha Site":          "fo11_blank",
	"Aquarius":            "ctf_aquarius",
	"Ardent Prayer":       "fo11_blank",
	"Argyle":              "fo11_blank",
	"Arrival":             "fo03_space",
	"Banished Narrows":    "fo05_desert",
	"Bazaar":              "ctf_bazaar",
	"Beaver Canyon":       "fo08_wetland",
	"Behemoth":            "va_behemoth",
	"Boulevard":           "fo11_blank",
	"Breaker":             "ctf_breaker",
	"Canopy":              "fo05_desert",
	"Catalyst":            "catalyst",
	"Chasm":               "chasm",
	"Cliffhanger":         "ridgeline",
	"Cliffside":           "fo05_desert",
	"Cold Storage":        "fo11_blank",
	"Cole Protocol":       "fo09_academy",
	"Command":             "fo09_academy",
	"Corpo":               "fo11_blank",
	"Courtyard":           "fo09_academy",
	"Credence":            "fo11_blank",
	"Critical Dewpoint":   "fo11_blank",
	"Curfew":              "fo11_blank",
	"Dawnbreaker":         "fo05_desert",
	"Deadlock":            "btb_drydock",
	"Detachment":          "fo09_academy",
	"Diminished":          "fo11_blank",
	"Disciple":            "fo11_blank",
	"Domicile":            "fo05_desert",
	"Dredge":              "fo06_deepsea",
	"Dynasty":             "fo08_wetland",
	"Ecotone":             "fo11_blank",
	"Elevation":           "fo11_blank",
	"Empyrean":            "fo11_blank",
	"Exiled":              "fo05_desert",
	"Flood Gulch":         "fo05_desert",
	"Forbidden":           "ctf_forbidden",
	"Forest":              "forest",
	"Formation":           "fo03_space",
	"Fortitude":           "fo05_desert",
	"Fortress":            "fo09_academy",
	"Foundry":             "fo11_blank",
	"Fragmentation":       "btb_fragmentation",
	"Ghost Town":          "fo08_wetland",
	"Goliath":             "fo11_blank",
	"Gondolas":            "fo08_wetland",
	"Guardian":            "fo05_desert",
	"Harvest":             "fo11_blank",
	"High Ground":         "fo08_wetland",
	"Highpower":           "btb_highpower",
	"Houseki":             "fo09_academy",
	"Illusion":            "ctf_illusion",
	"Immolate":            "fo11_blank",
	"Insolence":           "fo09_academy",
	"Interference":        "fo13_frost",
	"Isolation":           "fo08_wetland",
	"Ivory Tower":         "fo10_deadland",
	"Kaiketsu":            "fo05_desert",
	"Kiken'na":            "fo08_wetland",
	"Kusini Bay":          "fo11_blank",
	"Lattice - Ranked":    "fo13_frost",
	"Launch Site":         "va_launchsite",
	"Live Fire":           "sgh_interlock",
	"Lone Wolf":           "fo09_academy",
	"Megapolis":           "fo03_space",
	"Merchant's Square":   "fo09_academy",
	"Nadair":              "fo11_blank",
	"Narrows":             "fo13_frost",
	"Nemesis":             "fo08_wetland",
	"Oasis":               "btb_exiled",
	"Obituary":            "fo09_academy",
	"Opulence":            "fo11_blank",
	"Origin":              "fo08_wetland",
	"Outlook":             "fo13_frost",
	"Perdition":           "fo11_blank",
	"Perilous":            "fo08_wetland",
	"Pharaoh":             "fo11_blank",
	"Powerhouse":          "fo09_academy",
	"Prism":               "sgh_crystalcaves",
	"Rat's Nest":          "fo08_wetland",
	"Recharge":            "sgh_blueprint",
	"Refuge":              "fo08_wetland",
	"Ronin":               "fo08_wetland",
	"Ruujaya":             "fo11_blank",
	"Salvation":           "fo11_blank",
	"Scarlett's Landing":  "fo08_wetland",
	"Scarr":               "btb_engine",
	"Security Zone":       "fo11_blank",
	"Serenity - Ranked":   "fo08_wetland",
	"Shiro":               "fo05_desert",
	"Shogun":              "fo11_blank",
	"Showdown Arena":      "fo11_blank",
	"Skyblocks":           "fo11_blank",
	"Smallhalla":          "fo08_wetland",
	"Snowbound":           "fo13_frost",
	"Solitude":            "fo11_blank",
	"Solution":            "fo05_desert",
	"Starboard":           "fo03_space",
	"Streets":             "sgh_streets",
	"Sylvanus":            "fo05_desert",
	"Takamanohara":        "fo11_blank",
	"The Pit":             "fo09_academy",
	"Threshold":           "fo11_blank",
	"Thunderbowl":         "fo11_blank",
	"Thunderhead":         "fo08_wetland",
	"Timberland Evolved":  "fo08_wetland",
	"Urban Raid":          "fo09_academy",
	"Vacancy - Ranked":    "fo09_academy",
	"Vagabond":            "fo08_wetland",
	"Vallaheim Firefight": "fo05_desert",
	"Warehouse":           "fo11_blank",
	"Yuletide":            "fo13_frost",
	// Repli pour une ligne du registre dont `map_name` vaut encore l'identifiant d'asset (match non
	// enrichi) : meme carte que "Narrows" ci-dessus, dont la preuve level_id est jouee par
	// `TestPreuveLevelIDCartes`.
	"944396dd-5661-4a16-b1d8-a6053f762c55": "fo13_frost",
}

// regionExterneDeclarations : cartes dont le module ne porte aucun tag sbsp — les regions
// vivent dans `ds/globals` et la region JOUEE est DECLAREE ici avec sa preuve (voir le
// paragraphe Live Fire de l'en-tete ; test de preuve `himap.TestPreuveRegionsLiveFire`).
// Une carte `ErrAucunTagSbsp` sans declaration reste REFUSEE.
var regionExterneDeclarations = map[string]uint32{
	"Live Fire": 1,
}

// entreeRegionExterne construit l'entrée d'une carte dont les régions vivent dans
// `ds/globals` (module sans sbsp, région jouée déclarée). La largeur de l'index d'i0 est
// `decfilm.LargeurIndexDePlage` — la loi du moteur (`FUN_140be9a14` : 1 si une seule plage,
// sinon ceilLog2 du compte), transcrite une seule fois depuis le lot 3.4.1.
func entreeRegionExterne(name, mod, modulePath, levels string, region uint32) (decfilm.MapQuantEntry, error) {
	globals, err := filepath.Glob(filepath.Join(levels, "..", "..", "globals", "*.module"))
	if err != nil || len(globals) == 0 {
		return decfilm.MapQuantEntry{}, fmt.Errorf("globals introuvables sous %s (%w)", levels, err)
	}
	regions, err := himap.RegionsBSPExternes(modulePath, globals)
	if err != nil {
		return decfilm.MapQuantEntry{}, err
	}
	if int(region) >= len(regions) {
		return decfilm.MapQuantEntry{}, fmt.Errorf("région déclarée %d hors des %d régions résolues", region, len(regions))
	}
	b := regions[region].BSP
	if !b.Bounds.Valid() {
		return decfilm.MapQuantEntry{}, fmt.Errorf("AABB dégénérée (région %d)", region)
	}
	// LA LOI VIT DANS LE DECODEUR DEPUIS LE LOT 3.4.1 (`profile/loi_largeurs.go`,
	// transcription de `FUN_140be9a14`) : cet outil la recopiait en boucle a la main, et une
	// meme largeur du jeu ne s ecrit qu une fois (CLAUDE.md regle 6).
	bits := decfilm.LargeurIndexDePlage(len(regions))
	e := decfilm.MapQuantEntry{Module: mod, Region: region, RegionIndexBits: bits}
	w := b.Bounds.AxisWidths()
	for ax := 0; ax < 3; ax++ {
		e.Min[ax] = float32(b.Bounds.Min[ax])
		e.Max[ax] = float32(b.Bounds.Max[ax])
		e.AxisWidths[ax] = uint(w[ax])
	}
	if err := poserLesRegionsExternes(&e, regions, int(region)); err != nil {
		return decfilm.MapQuantEntry{}, err
	}
	slog.Info("bornes lues (régions externes)", "carte", name, "module", mod,
		"porteur", regions[region].Module, "region", region, "regions", len(regions),
		"indexBits", bits, "W", fmt.Sprintf("%d/%d/%d", w[0], w[1], w[2]),
		"extent", fmt.Sprintf("%.3f/%.3f/%.3f", b.Bounds.Extent(0), b.Bounds.Extent(1), b.Bounds.Extent(2)))
	return e, nil
}

// methodeDesBornes : la MÉTHODE de dérivation, invariante d'un poste à l'autre. C'est elle qui
// vaut provenance dans le fichier commis ; le dossier n'est qu'une précision.
const methodeDesBornes = "world bounds x/y/z du tag sbsp de la RÉGION 0 " +
	"(ordre du bloc structure-BSP du tag de niveau), lus dans "

// sourceDuCatalogue rend la valeur du champ `source` du catalogue : la méthode, puis le dossier
// des niveaux RELATIF à la racine de l'installation (`ds/levels/multi`).
//
// POURQUOI RELATIF (découverte D2 (3.1.2), 2026-09-16) : le fichier est VERSIONNÉ, et il portait
// le chemin d'installation ABSOLU du poste qui l'a produit
// (`D:\<bibliotheque>\<jeux>\common\Halo Infinite\deploy\ds\levels\multi`). Deux postes qui
// régénèrent le MÊME catalogue rendaient donc deux fichiers différents alors qu'aucune borne
// n'avait bougé — un gate « commis = régénéré » à l'octet rougissait pour une trace de
// fabrication. Le lot 3.1.2 l'avait contourné en excluant `source` de l'empreinte du profil
// (`TestEmpreinteDesBornesIgnoreLaTraceDeFabrication`) ; ceci en retire la cause.
//
// Quand le dossier n'est PAS sous l'installation détectée (`--levels` pointé ailleurs, ou aucune
// installation), aucun chemin n'est écrit : mieux vaut une provenance qui ne dit que la méthode
// qu'une provenance qui dit le disque de quelqu'un.
func sourceDuCatalogue(levels string) string {
	root, err := himap.DeployRoot()
	if err != nil {
		return methodeDesBornes + "le dossier des niveaux passé par --levels"
	}
	rel, err := filepath.Rel(root, levels)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return methodeDesBornes + "le dossier des niveaux passé par --levels"
	}
	return methodeDesBornes + filepath.ToSlash(rel) + " (relatif à la racine de l'installation)"
}

func main() {
	levels := flag.String("levels", "", "racine des dossiers de cartes (.module) ; vide = installation détectée")
	titleSlug := flag.String("title", title.DefaultSlug, "slug du titre")
	out := flag.String("out", "", "fichier de sortie (défaut : PathResolver.MapQuantBoundsPath)")
	flag.Parse()

	if *levels == "" {
		dir, err := himap.LevelsDir(deployVariant)
		if err != nil {
			slog.Error("installation du jeu", "err", err)
			os.Exit(1)
		}
		*levels = dir
		slog.Info("installation détectée", "levels", dir)
	}

	outPath := *out
	if outPath == "" {
		root, err := title.FindRepoRoot()
		if err != nil {
			slog.Error("racine repo", "err", err)
			os.Exit(1)
		}
		outPath = title.NewPathResolver(root).MapQuantBoundsPath(*titleSlug)
	}

	cat := decfilm.MapQuantCatalog{
		SchemaVersion: decfilm.MapQuantSchemaVersion,
		Source:        sourceDuCatalogue(*levels),
		Maps:          map[string]decfilm.MapQuantEntry{},
	}
	names := make([]string, 0, len(mapModule))
	for n := range mapModule {
		names = append(names, n)
	}
	sort.Strings(names)
	missing := 0
	for _, name := range names {
		mod := mapModule[name]
		mods, _ := filepath.Glob(filepath.Join(*levels, mod, "*.module"))
		if len(mods) == 0 {
			slog.Error("module absent", "carte", name, "module", mod)
			missing++
			continue
		}
		// LE BSP DE DÉQUANTIFICATION EST LA RÉGION 0 DU TAG DE NIVEAU, jamais le plus gros
		// tag : `BSPQuantification` refuse plutôt que de deviner quand l'ordre des régions
		// est illisible, et ce refus doit rester une erreur qui arrête le catalogue.
		// Cas EXTERNE (module sans aucun sbsp, régions dans ds/globals) : seulement sur
		// déclaration explicite de la région jouée — cf. `regionExterneDeclarations`.
		q, candidats, err := himap.BSPQuantification(mods[0])
		if err != nil {
			region, declaree := regionExterneDeclarations[name]
			if !errors.Is(err, himap.ErrAucunTagSbsp) || !declaree {
				slog.Error("choix du BSP de déquantification", "err", err, "carte", name, "module", mod)
				missing++
				continue
			}
			e, err := entreeRegionExterne(name, mod, mods[0], *levels, region)
			if err != nil {
				slog.Error("régions externes", "err", err, "carte", name, "module", mod)
				missing++
				continue
			}
			cat.Maps[decfilm.NormalizeMapName(name)] = e
			continue
		}
		if !q.Bounds.Valid() {
			slog.Error("AABB dégénérée", "carte", name, "module", mod)
			missing++
			continue
		}
		e, err := entreeRegionLocale(name, mod, mods[0], q, candidats)
		if err != nil {
			slog.Error("table des régions", "err", err, "carte", name, "module", mod)
			missing++
			continue
		}
		cat.Maps[decfilm.NormalizeMapName(name)] = e
		w := q.Bounds.AxisWidths()
		slog.Info("bornes lues", "carte", name, "module", mod,
			"W", fmt.Sprintf("%d/%d/%d", w[0], w[1], w[2]),
			"extent", fmt.Sprintf("%.3f/%.3f/%.3f", q.Bounds.Extent(0), q.Bounds.Extent(1), q.Bounds.Extent(2)))
	}
	if missing > 0 {
		slog.Error("catalogue incomplet — rien écrit", "manquantes", missing)
		os.Exit(1)
	}
	blob, err := json.MarshalIndent(cat, "", "  ")
	if err != nil {
		slog.Error("sérialisation", "err", err)
		os.Exit(1)
	}
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		slog.Error("création du répertoire", "err", err, "path", outPath)
		os.Exit(1)
	}
	if err := os.WriteFile(outPath, append(blob, '\n'), 0o644); err != nil {
		slog.Error("écriture", "err", err, "path", outPath)
		os.Exit(1)
	}
	slog.Info("catalogue écrit", "path", outPath, "cartes", len(cat.Maps))
}
