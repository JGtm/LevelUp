package replay

// ReplayDocument est le rejeu 2D sérialisé d'un match.
type ReplayDocument struct {
	SchemaVersion int    `json:"schemaVersion"`
	MatchID       string `json:"matchId"`
	TitleSlug     string `json:"titleSlug"`
	// FrameCount est le nombre de pas de temps discrets. Les points de trajectoire
	// référencent cet axe via Point.T dans [0, FrameCount).
	FrameCount int     `json:"frameCount"`
	Bounds     Bounds  `json:"bounds"`
	Tracks     []Track `json:"tracks"`
	// --- Champs OPTIONNELS (n'incrémentent pas SchemaVersion) ---
	// FrameIntervalMS est la durée réelle d'un pas de temps, en millisecondes. Absent =
	// axe de temps sans échelle (anciens artefacts) : le client choisit sa cadence.
	// Présent, la vitesse « 1x » vaut 1000/FrameIntervalMS frames par seconde réelle.
	FrameIntervalMS int `json:"frameIntervalMs,omitempty"`
	// DurationMS est la durée réelle couverte par le rejeu, en millisecondes.
	DurationMS int `json:"durationMs,omitempty"`
	// OriginMs est l'instant de la FRAME 0 sur l'horloge du fil des éliminations, en
	// millisecondes — c'est-à-dire sur l'horloge que le client reconstruit par
	// `event_time_ms + t0_ms` (le T0 réel du match, déjà servi par la Match View).
	// CE QU'IL FERME. La frame 0 est calée sur le premier paquet de POSITION du film, un
	// instant qui varie de 3,6 s à 39,8 s après le début du film selon le match (chargement
	// et mise en place). Sans ce champ, poser le fil sur l'axe du rejeu exigeait de mesurer
	// ce décalage par appariement statistique côté navigateur — ce qui suppose des victimes
	// nommées, et échoue quand `killer_victim_pairs` ne couvre pas le match. Avec lui, le
	// recalage est une soustraction : `replayMs = event_time_ms + t0_ms − originMs`.
	//
	// D'OÙ IL VIENT : la différence de deux en-têtes de paquet du MÊME film (premier paquet
	// de position − premier paquet du chunk 1, qui est le zéro du film). Aucune base, aucune
	// horloge murale, aucune estimation. Détail, mesures et témoin indépendant : origin.go.
	//
	// POINTEUR, PAS int : c'est le PIÈGE omitempty. Une origine de zéro (film dont le
	// premier paquet porte déjà une position) serait omise et relue comme « pas d'origine »,
	// donc traitée en repli alors qu'elle est mesurée. ABSENT veut dire, et seulement :
	// l'origine n'est pas établie — le client retombe alors sur son appariement.
	OriginMs *int64 `json:"originMs,omitempty"`
	// T0FilmMs est LE COUP D'ENVOI DU MATCH lu dans le film, sur la MÊME horloge qu'`OriginMs` (celle du
	// fil des éliminations) : l'instant où l'horloge de manche du jeu de la PREMIÈRE manche démarre.
	//
	// CE QU'IL FERME. Le T0 servi jusqu'ici est estimé des `first_joined_time` de l'API ; sur
	// 10-15 % des matchs ces horodatages collent au `start_time` et le T0 tombe à ~0, ce qui
	// fait démarrer le rejeu sur des joueurs statufiés pendant tout le décompte. Ce champ le
	// lit au lieu de l'estimer. Les joueurs partent en médiane 0,36 s après lui.
	//
	// D'OÙ IL VIENT : la première lecture de l'horloge de manche qui court (état 6 ou 19), ramenée à
	// l'instant où la minuterie valait sa valeur de départ (sa limite quand elle descend, zéro quand
	// elle monte), posée sur l'horloge d'`originMs`. Aucune base, aucune horloge murale, aucun seuil,
	// aucune lecture du mouvement des pistes. Règle et refus : t0_horloge.go. Il peut précéder la
	// frame 0 (le film commence après le départ de l'horloge).
	//
	// POINTEUR, PAS int64 : même PIÈGE omitempty que sur `OriginMs` ci-dessus. Un coup d'envoi
	// exactement à zéro serait omis et relu comme « pas de lecture ». ABSENT veut dire, et
	// seulement : aucune lecture de l'horloge ne court (`coverage.t0Film.reason`), ou la passe n'a
	// pas tourné (origine non établie, `coverage.t0Film` absent) ; le client retombe sur le T0 de l'API.
	T0FilmMs *int64 `json:"t0FilmMs,omitempty"`
	// Geometry est le fond de carte : props Forge orientés (repères contextuels, pas les
	// sols). Absent si la géométrie n'a pas été fournie au build.
	Geometry []MapObject `json:"geometry,omitempty"`
	// GeometryBounds est l'étendue XY de Geometry, distincte de Bounds (les props
	// débordent de la zone parcourue). Le client peut cadrer sur l'union des deux.
	GeometryBounds *Bounds `json:"geometryBounds,omitempty"`
	// Structure est la géométrie STRUCTURELLE de la carte : l'emprise au sol de chaque
	// instance de géométrie instanciée du BSP (sols, plateformes, rampes, murs), avec
	// l'altitude de sa face supérieure. C'est le VRAI fond de carte, à distinguer de
	// Geometry (props Forge, 0,25 m² de médiane, 3,4 % de la carte couverts).
	// Absente si la carte n'a pas de fichier de structure figé (cf. cmd/mapstruct-build).
	Structure []Surface `json:"structure,omitempty"`
	// StructureBounds est l'étendue XY de Structure (elle déborde largement de Bounds :
	// la structure couvre toute la carte, les joueurs n'en parcourent qu'une partie).
	StructureBounds *Bounds `json:"structureBounds,omitempty"`
	// Shots est la liste des tirs décodés du film et RATTACHÉS à un slot (cf. shots.go).
	// Absent si le décodage n'a rien pu rattacher. Ce n'est PAS la liste exhaustive des
	// tirs du match : voir Shot pour ce que le champ garantit et ce qu'il ne garantit pas.
	Shots []Shot `json:"shots,omitempty"`
	// Bursts sont les RAFALES DE TIR CONTINU (schema 71, lot M4b, cf. document_fire_bursts.go) :
	// la gachette tenue lue dans la vue de controle, posee sur l arme qui tire, avec la cadence de
	// son tag — le client y pose les coups. Absent quand aucune rafale n est publiee ;
	// `coverage.continuousFire` dit lequel des silences.
	Bursts []FireBurst `json:"bursts,omitempty"`
	// Loadouts est l'inventaire d'armes de chaque slot aux instants de keyframe (cf.
	// loadouts.go). Absent si le film n'a livré aucun loadout.
	Loadouts []Loadout `json:"loadouts,omitempty"`
	// Inventory est l'inventaire complet lu aux images-clés : grenades portées avec leur type,
	// capacité d'armure, munitions et emplacement dégainé (cf. inventory.go). Absent si le film
	// n'a livré aucun état.
	Inventory []Inventory `json:"inventory,omitempty"`
	// GrenadeLabels nomme les RANGS de type de grenade, dans l'ordre des compteurs
	// d'Inventory.G — et c'est LA SEULE table qui les nomme, y compris pour le type d'un
	// lancer (Grenade.Rank y est un index). Deux chaînes indépendantes établissent
	// l'ordre (35 lancers appariés aux décréments, et la table du binaire) : la question
	// est close. Source : replay_labels.toml du titre.
	GrenadeLabels []Label `json:"grenadeLabels,omitempty"`
	// Abilities est le RANG DE PALETTE de la capacité d'armure portée, lu au fil du film
	// (cf. abilities.go). Absent si aucun canal n'a rien rendu.
	Abilities []AbilityRead `json:"abilities,omitempty"`
	// GrenadeReads est l'axe des GRENADES PORTEES, alimente par DEUX canaux : le record de
	// biped des images-cles et les composants i22/i47 des paquets delta, chaque lecture disant
	// d'ou elle vient (cf. grenade_reads.go). Absent si aucun canal n'a rien rendu.
	//
	// IL NE REMPLACE PAS `Inventory` : celui-ci reste la source des munitions, de l'emplacement
	// degaine et du marqueur de lecture vide. Les deux axes coexistent parce qu'ils n'ont pas la
	// meme cadence, et les melanger ferait masquer une lecture pleine par une lecture partielle.
	GrenadeReads []GrenadeRead `json:"grenadeReads,omitempty"`
	GrenadeSwaps []GrenadeSwap `json:"grenadeSwaps,omitempty"` // sélections envoyées sans compteurs (grenade_swaps.go)
	AmmoReads    []AmmoRead    `json:"ammoReads,omitempty"`    // AmmoReads : les munitions portees a chaque changement de valeur, images-cles et trames delta sur un axe (ammo_reads.go).
	// AbilityLabels nomme les RANGS de capacité que le document emploie.
	//
	// LA TABLE EST PARTIELLE, et un rang absent GARDE SON NUMÉRO à l'écran, marqué non
	// interprétable. Combler par le nom d'une capacité voisine se lirait comme une certitude.
	// La table est de surcroît PROPRE À LA PALETTE du match (cf. abilities.go) : deux films
	// peuvent donner deux noms différents au même rang, et un film dont la palette n'est pas
	// classée ne reçoit AUCUN nom.
	AbilityLabels map[string]Label `json:"abilityLabels,omitempty"`
	// EquipmentEpisodes est l'état ACTIF d'un équipement, en épisodes datés par vie
	// (cf. equipment_episodes.go) : camouflage (i28 queue[1], interrupteur mesuré) et
	// surbouclier (i5 non clampé, règle q > 64). Deux familles SEULEMENT, parce que deux
	// seulement sont mesurées — les autres équipements restent sans état plutôt que
	// devinés. Absent si aucune vie publiée ne porte d'épisode.
	EquipmentEpisodes []EquipmentEpisode `json:"equipmentEpisodes,omitempty"`
	// Stances est l'ETAT DE MOUVEMENT du Spartan, en intervalles datés par vie (schéma 66,
	// cf. document_stances.go), chaque intervalle portant son genre dans `kind`.
	//
	// QUATRE GENRES SONT LUS dans un composant du film : `crouch` (accroupi, `i29`), `slide`
	// (glissade, `i62`), `clamber` (escalade de rebord, `i54`) et `sprint` (`i57`, fente de capacité
	// active n° 1). UN GENRE EST DÉRIVÉ : `jumpDerived`, le saut, intégrale de la vitesse verticale
	// d'`i1` reconnue à sa hauteur (`types.SpartanJumpHeightM`) — il n'existe aucun champ du film à
	// lire pour le saut, et le nom du genre le dit pour qu'un client ne le prenne pas pour une lecture.
	// Un genre que le client ne connaît pas ne reçoit AUCUN libellé.
	//
	// ABSENT si aucune vie publiée ne porte d'intervalle — `coverage.stances` dit alors si le
	// balayage a tourné (`scanned`) et si le film déclare les composants (`absent`).
	Stances []Stance `json:"stances,omitempty"`
	// GrappleLines est la liste des TRACTIONS de grappin (cf. grapple_lines.go) : la
	// fenêtre datée [t0, t1] — du tir à l'ARRIVÉE mesurée sur la trajectoire — et le point
	// d'accroche en coordonnées monde. La position du joueur pendant la fenêtre est celle
	// de sa Track : la ligne se trace de la position courante vers l'ancre. Absent si
	// aucune traction n'a été lue (film sans grappin, ou vies non publiées).
	GrappleLines []GrappleLine `json:"grappleLines,omitempty"`
	// EquipmentPlacements est la liste des POSES d'objets d'équipement sur la carte
	// (cf. equipment_placements.go) : position monde, fenêtre [t0, t1], famille
	// (`wall` / `sensor` / `other`), identifiant `eqip` du jeu, poseur mesuré (-1 quand aucun)
	// et cap de visée du poseur quand il a été lu.
	//
	// `t1` EST UNE MISE AU REPOS, PAS UNE DISPARITION : le film ne date la disparition d'aucun
	// objet d'équipement (mesure du 2026-08-18). La fenêtre publiée est donc une BORNE
	// INFÉRIEURE de la présence de l'objet ; effacer la pose à `t1` affirmerait une disparition
	// que rien ne mesure.
	//
	// UNE POSE N'EST PAS RATTACHÉE À UNE Track : c'est un objet du monde, pas un joueur.
	// `owner` désigne la VIE qui l'a posé quand la proximité l'atteste, et rien d'autre.
	// Absent si le film n'a pas tranché la largeur de son bloc de réplication (la couverture
	// le dit alors : `calibrated: false`) ou s'il ne porte aucune pose.
	EquipmentPlacements []EquipmentPlacement `json:"equipmentPlacements,omitempty"`
	// WeaponChanges est la liste des PRISES ET DES LÂCHERS d'arme (cf.
	// document_weapon_changes.go) : qui, quand, quelle arme, et — sur un lâcher — jusqu'à
	// quelle frame le client peut montrer l'arme au sol. Les ré-annonces d'une arme déjà
	// portée au spawn en sont ÉCARTÉES : ce ne sont pas des ramassages. Absent si le film
	// n'en porte aucun.
	WeaponChanges []WeaponChange `json:"weaponChanges,omitempty"`
	// Pickups est la liste des RAMASSAGES NATIFS (cf. document_pickups.go) : l'événement
	// `biped_pickup` de la bobine, daté à la milliseconde, ATTRIBUÉ à son ramasseur et portant
	// l'identifiant de catalogue de l'objet.
	//
	// IL NE REMPLACE PAS `weaponChanges`, IL LE COMPLÈTE — et les deux sont publiés parce
	// qu'ils ne disent pas la même chose. `weaponChanges` sait qualifier (prise, lâcher,
	// échange) et connaît l'emplacement d'arme ; le canal natif ne qualifie rien mais il voit
	// des prises que l'autre rate et il nomme le ramasseur. Là où les deux voient la même
	// prise, ils s'accordent (21/21 et 11/12, arme nommée, à moins de 500 ms).
	Pickups []Pickup `json:"pickups,omitempty"`
	// EquipmentChanges est la liste des RAMASSAGES ET DES CONSOMMATIONS d'équipement (cf.
	// document_equipment_changes.go) : qui, quand, quelle capacité — et, sur une
	// consommation, laquelle vient d'être usée. Les annonces de RÉAPPARITION en sont
	// ÉCARTÉES : ce ne sont pas des ramassages, et ce que le joueur porte à sa naissance est
	// déjà dans `abilities`. Absent si le film n'en porte aucun.
	EquipmentChanges []EquipmentChange `json:"equipmentChanges,omitempty"`
	// Translocations est la liste des TÉLÉPORTATIONS du translocateur (cf. document_translocations.go) :
	// qui saute, à quelle frame, d'où à où — daté et situé par l'événement du film (type 117), le
	// va-et-vient absent en bloc quand sa charge n'est pas lue (`coverage.translocations.positioned`).
	Translocations []Translocation `json:"translocations,omitempty"`
	// Knockbacks : les POUSSÉES d'équipement ; ObjectKnockbacks : celles des objets sans joueur (105 sans 104) ;
	// Pings : les pings, publiés bruts (document_knockbacks.go, document_pings.go).
	Knockbacks       []Knockback       `json:"knockbacks,omitempty"`
	ObjectKnockbacks []ObjectKnockback `json:"objectKnockbacks,omitempty"`
	Pings            []Ping            `json:"pings,omitempty"`
	// CarriedEquipment et RiftPoses : l'ÉQUIPEMENT PORTÉ (énergie, usages restants, activations) et les
	// POSES de faille du translocateur (cf. document_equipement_porte.go).
	CarriedEquipment []CarriedEquipment `json:"carriedEquipment,omitempty"`
	RiftPoses        []RiftPose         `json:"riftPoses,omitempty"`
	// GrenadeItems : les grenades que les distributeurs portent, de leur création à leur fin, et la
	// détonation de celles qu'on a tirées (cf. grenade_items.go).
	GrenadeItems []GrenadeItem `json:"grenadeItems,omitempty"`
	// AbilityImpulses est la liste des IMPULSIONS DE CAPACITÉ (cf.
	// document_ability_impulses.go) : qui, à quelle frame, et de quel ÉQUIPEMENT — l'usage
	// MESURÉ du propulseur, daté par le corps `tag == 1` des composants i57/i59 (le même dont
	// le tag 3 porte le grappin) et attribué par le rang i48 lu dans la MÊME VIE et
	// ANTÉRIEUREMENT. Aucun seuil de vitesse, aucune heuristique : le film enregistre le
	// geste, le canal d'identité dit de quel équipement il vient.
	//
	// CE CALQUE NE COUVRE PAS TOUS LES ÉQUIPEMENTS, et c'est publié comme tel : seules les
	// familles que le titre déclare MESURÉES sur ce canal y entrent (aujourd'hui le
	// propulseur, et lui seul — le RÉPULSEUR n'y est pas, négatif MESURÉ des rapports R8/R9).
	// `coverage.abilityImpulses` porte l'entonnoir complet, `otherFamily` compris. Absent si
	// le film n'en porte aucune, ou si sa palette n'a pas été classée (sans nom de rang, pas
	// d'identité).
	AbilityImpulses []AbilityImpulse `json:"abilityImpulses,omitempty"`
	// AbilityCharges est la liste des CHARGES D'ÉQUIPEMENT RESTANTES (cf.
	// document_ability_charges.go) : qui, à quelle frame, quel ÉQUIPEMENT, et ce qu'il en
	// reste — le quartet haut d'i56, transmis AU CHANGEMENT et attribué par le rang i48 lu
	// dans la MÊME VIE et ANTÉRIEUREMENT. Ce sont les LECTURES du film, jamais un compte
	// d'usages dérivé (une baisse peut valoir plusieurs usages — R11 §2), et RIEN n'est
	// affirmé avant la première lecture : le film ne transmet rien au ramassage.
	//
	// CE CALQUE NE COUVRE PAS TOUS LES ÉQUIPEMENTS, et c'est publié comme tel : seules les
	// familles que le titre déclare MESURÉES sur ce canal y entrent (le grappin et le
	// propulseur, et eux seuls — le RÉPULSEUR n'arme jamais i56, négatif MESURÉ du rapport
	// R11). `coverage.abilityCharges` porte l'entonnoir complet. Absent si le film n'en
	// porte aucune, ou si sa palette n'a pas été classée (sans nom de rang, pas d'identité).
	AbilityCharges []AbilityCharge `json:"abilityCharges,omitempty"`
	// GroundWeapons est la liste des ARMES AU SOL individuelles (cf.
	// document_ground_weapon_items.go) : où chacune gît, de quand à quand l'afficher, qui l'a
	// lâchée et qui l'a prise quand le flux delta le dit. Les fins sont OBSERVÉES (ramassage
	// daté, ou recensement des images-clés) — jamais une durée de table. Les armes de socle
	// restent au calque `weaponPads`. Absent si le film n'en porte aucune.
	GroundWeapons []GroundWeapon `json:"groundWeapons,omitempty"`
	// Vehicles est LA VIE DE CHAQUE VÉHICULE du match (cf. document_vehicles.go) : où il naît,
	// sa trajectoire échantillonnée avec son cap, ses épisodes d'occupation (qui est à bord et
	// quand), et jusqu'à quelle frame l'afficher. La fin est une BORNE de recensement et sa
	// cause vaut `unknown` — la datation de la destruction a été mesurée et RÉFUTÉE. Absent
	// quand le film ne porte aucun véhicule ; `coverage.vehicles` dit lequel des silences.
	Vehicles []VehicleTrack `json:"vehicles,omitempty"`
	// VehicleLabels nomme les FAMILLES de châssis employées par `vehicles` et pointe leur
	// sprite — REMPLI À LA REQUÊTE par le service, jamais écrit dans l'artefact (même règle et
	// même raison que `mapObjectives` : ce qui se résout d'un catalogue du titre se résout au
	// service, sinon les artefacts déjà cuits resteraient muets). Absent quand aucune famille
	// n'est résolue.
	VehicleLabels map[string]VehicleLabel `json:"vehicleLabels,omitempty"`
	// VehicleWeapons est LE REGISTRE DES ARMES DE VÉHICULE employées par `shots` (schéma 69, cf.
	// vehicle_weapons.go), keyé comme `Shot.Weapon` — REMPLI À LA REQUÊTE, même règle que
	// `vehicleLabels`. Absent quand aucun tir n'emploie une arme du registre.
	VehicleWeapons map[string]VehicleWeapon `json:"vehicleWeapons,omitempty"`
	// VehicleScenery est le VERDICT DE DECOR des vies de vehicule posees par la carte hors de la
	// zone jouable (lot M7, cf. vehicle_scenery.go) — REMPLI À LA REQUÊTE : la zone est une
	// reference de carte, que l'artefact ne connait pas. Absent quand aucune vie n'est candidate.
	VehicleScenery *VehicleScenery `json:"vehicleScenery,omitempty"`
	// VehicleCycles est LE CYCLE DE REAPPARITION de chaque EMPLACEMENT de naissance de vehicule
	// (cf. vehicle_cycles.go) : le delai mediane entre la destruction d un vehicule et la
	// naissance du suivant au meme endroit, avec ses deciles et les deux moities de son
	// denominateur. Le film n ecrit AUCUN minuteur de reapparition de vehicule (negatif mesure
	// sur les 294 noms de composant) : le cycle se DEDUIT, exactement comme `PadCycle` pour les
	// socles d arme, et seuls les emplacements dont le cycle est ETABLI y figurent. Absent quand
	// aucun ne l est ; `coverage.vehicles.cycle*` dit lequel des silences.
	VehicleCycles []VehicleCycle `json:"vehicleCycles,omitempty"`
	// WeaponPads (les SOCLES D'ARME du match) et PadPickups (leurs occupations ACHEVÉES) : une
	// donnée de MATCH et non de carte, publiée seulement là où la récurrence est mesurée.
	// Forme, chronique et refus de publication : document_ground_weapons.go.
	WeaponPads []WeaponPad `json:"weaponPads,omitempty"`
	PadPickups []PadPickup `json:"padPickups,omitempty"`
	// PadCandidates sont les grappes à UNE seule apparition que la règle « un socle est une
	// récurrence » écarte de `weaponPads` : un objet que la carte a posé au repos et que personne n'a
	// pris ne réapparaît pas. Ce ne sont pas des socles et le décodeur n'en promeut aucun ; un lecteur
	// qui connaît la carte peut les promouvoir. Même forme qu'un socle, une seule ligne dans `spawns`
	// et `presence`, jamais de `cycle` (ground_weapon_pad_candidates.go). Absent quand aucune grappe
	// n'est écartée.
	PadCandidates []WeaponPad `json:"padCandidates,omitempty"`
	// PadCandidatePicks : occupations achevées de PadCandidates (`pad` l'indexe), datées après celles des socles.
	PadCandidatePicks []PadPickup `json:"padCandidatePicks,omitempty"`
	// Grenades est la liste des LANCERS de grenade rattachés à un slot (cf. grenades.go).
	// Contrairement aux tirs, chaque lancer porte son auteur DANS le film — il n'est pas
	// deviné. Ce n'est pas l'inventaire de grenades (c'est i22, non résolu) : c'est
	// l'événement « ce joueur a lancé cette grenade à cet instant ».
	Grenades []Grenade `json:"grenades,omitempty"`
	// Projectiles est la liste des TRAJECTOIRES de projectile (cf. projectiles.go). Le dernier
	// point est la derniere position REPLIQUEE, pas un impact : le film ne porte aucun
	// evenement de detonation.
	Projectiles []Projectile `json:"projectiles,omitempty"`
	// WeaponLabels nomme les identifiants d'arme employés par le document : famille (8 chiffres
	// hexadécimaux, cf. Loadout.W) ou identifiant global (16 chiffres, cf. Shot.Weapon) -> nom
	// canonique.
	//
	// POURQUOI UNE TABLE ET PAS UN NOM SUR CHAQUE ÉVÉNEMENT : 475 tirs pour 22 armes distinctes.
	// Répéter le libellé alourdirait le document sans rien apprendre.
	//
	// LE TAG BRUT RESTE À CÔTÉ DU LIBELLÉ, jamais à sa place — règle du dépôt : on ne stocke
	// jamais une résolution qui peut s'améliorer. Un identifiant absent de cette table garde
	// donc son hexadécimal à l'écran, et n'emprunte pas le nom d'une arme voisine.
	//
	// Source : `weapon_names.toml` du titre (nom, bilingue) + `replay_labels.toml`
	// (effet de rendu), joints par le weapon_key du registre d'armes.
	WeaponLabels map[string]WeaponLabel `json:"weaponLabels,omitempty"`
	// KillEffects associe un weapon_key du titre à la famille de RENDU de ses effets
	// (mêmes valeurs que WeaponLabel.Fx). C'est la table qui donne leur famille aux
	// EFFETS DE MORT : les kills du feed portent un weapon_key (résolu côté base),
	// jamais un identifiant d'arme film — sans cette table, le client ne peut joindre
	// aucun effet à un kill. Une clé absente = effet neutre, jamais celui d'une voisine.
	// Source : replay_labels.toml du titre ([shot_effects]).
	KillEffects map[string]string `json:"killEffects,omitempty"`
	// NeutralDeaths dit, pour les morts que PERSONNE ne revendique, DE QUOI le joueur est mort (lignes grises du fil, sans tueur ni arme). Absente = aucune mort de ce type etablie : le fil garde son repere neutre, jamais l icone d une autre mort.
	NeutralDeaths []NeutralDeath `json:"neutralDeaths,omitempty"`
	KillCauses    []KillCause    `json:"killCauses,omitempty"` // la cause de chaque kill, fournie par l appelant ; absente = rien fourni (document_kill_causes.go)
	// Medals (document_medals.go), ScoreActions (document_score_actions.go), Hits, Damage et ShotStats (document_hits.go, document_damage.go) : les medailles gagnees,
	// le score personnel par action, les touches (ESTIMATION) et le bilan de tirs par joueur. Datees sur l axe ; absents si rien n est pose.
	Medals []Medal `json:"medals,omitempty"`
	// MedalLabels nomme et dessine les médailles de `Medals` — REMPLI À LA REQUÊTE par l'hôte, jamais
	// écrit dans l'artefact (même règle que `vehicleLabels` ; cf. document_medal_labels.go).
	MedalLabels  map[string]MedalLabel `json:"medalLabels,omitempty"`
	ScoreActions []ScoreAction         `json:"scoreActions,omitempty"`
	Hits         []Hit                 `json:"hits,omitempty"`
	Damage       []Damage              `json:"damage,omitempty"`
	// OffUnitDamage : les messages de dégât sur une cible qui n'est ni un joueur ni un bot, véhicule ou objet (document_off_unit.go).
	OffUnitDamage []OffUnitDamage `json:"offUnitDamage,omitempty"`
	ShotStats     []ShotStat      `json:"shotStats,omitempty"`
	// Reloads : les rechargements d arme lus dans le film, une ligne par (trame, joueur, unite) (document_reloads.go).
	Reloads []Reload `json:"reloads,omitempty"`
	// Chatter : les repliques des Spartans lues dans le film, une ligne par message (document_repliques.go). Announcements : les
	// annonces de l annonceur et des scripts de mode (document_repliques_annonces.go).
	Chatter       []Chatter      `json:"chatter,omitempty"`
	Announcements []Announcement `json:"announcements,omitempty"`
	// Gestures : les gestes du joueur engages dans la vue A, coup de melee et lancer amorce, une ligne par (trame, joueur, geste) (document_gestes.go).
	Gestures []Gesture `json:"gestures,omitempty"`
	// Attachments : les collages de projectile qu aucun vol publie ne porte, une ligne par lecture (projectiles_colles_calque.go). Un collage
	// porte par un vol publie est dans `projectiles[].attach`, jamais ici.
	Attachments []Attachment `json:"attachments,omitempty"`
	// ProjectileCreations : la creation de TOUS les projectiles que le film ecrit (type, createur, fin de vie), une ligne par creation dans le match
	// (projectiles_crees.go).
	ProjectileCreations []ProjectileCreation `json:"projectileCreations,omitempty"`
	// DrawnWeapons : l arme tiree en main a chaque changement, une ligne par (trame, slot) (document_arme_tiree.go).
	DrawnWeapons []DrawnWeapon `json:"drawnWeapons,omitempty"`
	// Vitals : la sante et le bouclier de chaque vie a chaque changement, une ligne par (instant, slot) (vitals_reads.go).
	Vitals []Vital `json:"vitals,omitempty"`
	// Eliminations est une ligne par élimination du tableau des scores : tueur, image, victime quand le film la donne, marques
	// de tir à la tête et de frag parfait à trois états (document_eliminations.go). Absente sans tableau des scores.
	Eliminations []Elimination `json:"eliminations,omitempty"`
	// Roster est la liste des joueurs du film : leur identité et leur index de film.
	//
	// CE QU'IL SERT : le client y trouve l'ensemble des joueurs du match, y compris ceux dont
	// aucune vie n'a pu être nommée. Il lui permet aussi de traduire l'index de film porté par
	// les événements (un lancer de grenade écrit son auteur par index) en identité.
	// Absent quand le film n'a livré ni fil des morts ni table d'index.
	Roster []RosterEntry `json:"roster,omitempty"`
	// MapObjectives est le calque STATIQUE des objectifs du MODE JOUÉ (zones de
	// Bastion/Extraction, apparitions et livraisons de drapeau, socles), joint par
	// map_id au catalogue versionné — REMPLI À LA REQUÊTE par le service, jamais écrit
	// dans l'artefact : l'artefact ne connaît ni sa carte ni son mode (cf.
	// map_objectives.go). Absent quand le mode n'a pas d'objectifs statiques (Slayer),
	// quand map_id est vide ou la carte hors catalogue — jamais une erreur.
	MapObjectives *MapObjectives `json:"mapObjectives,omitempty"`
	// MapWeaponPads est le calque des EMPLACEMENTS DE SOCLE de la carte, CROISÉ avec les
	// socles du match — REMPLI À LA REQUÊTE par le service, jamais écrit dans l'artefact
	// (même règle et même raison que MapObjectives, cf. map_weapon_pads.go).
	//
	// IL NE PORTE QUE LES EMPLACEMENTS ALLUMÉS, et c'est une décision produit du
	// 2026-08-19 : le fichier de carte POSE les socles, le mode les ALLUME. Un emplacement
	// que `weaponPads` ne confirme pas à moins d'un mètre ne part PAS au client —
	// Cliffhanger en porte dix-sept au fichier, dix en CTF et zéro en Super Fiesta.
	//
	// CE QU'IL CHANGE POUR LE CLIENT : la position dessinée devient celle du SPAWNER, connue
	// dès la première image et au centimètre, au lieu du centroïde des apparitions vues. La
	// PRÉSENCE ne change pas : elle reste celle du match, socle par socle. Absent quand
	// map_id est vide, la carte hors catalogue, ou qu'aucun emplacement n'est confirmé — le
	// client retombe alors sur les socles du film seuls.
	MapWeaponPads *MapWeaponPads `json:"mapWeaponPads,omitempty"`

	// WeaponTiers — LES REGLAGES DE NIVEAU D'ARME DU MATCH, resolus A LA REQUETE comme les
	// deux calques de carte ci-dessus, et pour la meme raison : ils dependent du MODE, que
	// l'artefact ne nomme pas. Le SchemaVersion ne bouge pas — rien n'a change dans l'artefact.
	//
	// POURQUOI LE SERVEUR LE SERT PLUTOT QUE LE CLIENT LE DEDUISE : la regle « ce mode
	// distribue-t-il des equipements de depart au hasard » vit dans le TOML du titre, et une
	// copie cote web a derive des sa premiere semaine (revue du 2026-09-14). Servi, il n'y a
	// qu'une verite.
	WeaponTiers *WeaponTiersInfo `json:"weaponTiers,omitempty"`
	// Objectives est la liste des ACTIONS D'OBJECTIF nommées : ce que chaque joueur a
	// accompli (capture de drapeau, retour, prise de zone, porteur stoppé), daté à la
	// milliseconde et attribué à un xuid (cf. objectives.go).
	//
	// CE QU'ELLE APPORTE que les autres calques n'ont pas : les tirs et les positions
	// disent où les joueurs étaient ; celle-ci dit ce qu'ils ont FAIT. Absente quand le
	// mode n'est pas un mode à objectifs, ou quand l'appelant n'a pas fourni les lignes de
	// match nécessaires au pont d'identité.
	Objectives []ObjectiveAction `json:"objectives,omitempty"`
	// ScoreTimeline est LE SCORE DANS LE TEMPS des deux camps et de chaque joueur (forme, oracle
	// et limites : document_score.go). Absente quand l'appelant n'a rien fourni à lire.
	ScoreTimeline *ScoreTimeline `json:"scoreTimeline,omitempty"`
	// FlagCarries est LA VIE DE CHAQUE DRAPEAU de CTF, en intervalles d'état (forme, sources et refus :
	// document_objectives_live.go). Absente hors CTF — `coverage.flagCarries` dit lequel des deux silences.
	FlagCarries []FlagCarry `json:"flagCarries,omitempty"`
	// FlagReturnZone est LA RÈGLE DE RETOUR du mode, telle que le manifeste du titre la donne
	// (schéma 35) : le rayon de la zone autour d'un drapeau tombé, la minuterie qui le ramène
	// tout seul (celle de la variante du film, absente si elle ne l'écrit pas), et la durée quand UN défenseur s'y tient. Le client en tire le cercle et la
	// jauge ; l'occupation, elle, se compte chez lui — l'équipe d'un joueur est publiée par
	// l'artefact depuis le schéma 57 (cf. Track.Team et roster[].team), lue dans le film.
	//
	// ABSENTE quand le titre ne la déclare pas, ou quand le film n'est pas une partie de CTF :
	// rien à dessiner, et surtout pas un cercle sur un mode qui n'en a pas.
	FlagReturnZone *FlagReturnZone `json:"flagReturnZone,omitempty"`
	// ObjectiveObjects est OÙ SE TROUVE L'OBJET D'OBJECTIF QUAND PERSONNE NE LE PORTE — les vies
	// LIBRES du crâne d'Oddball (forme, canal et refus : document_objective_objects.go). Un trou
	// entre deux vies est un portage, mais le document ne dit PAS par qui : l'oracle du porteur a
	// été mesuré et réfuté (phase D4). Absente quand le titre ne déclare aucun objet publiable ou
	// quand le film n'en porte pas — `coverage.objectiveObjects` dit lequel des silences.
	ObjectiveObjects []ObjectiveObjectLife `json:"objectiveObjects,omitempty"`
	// ZoneStates est L'ÉTAT DE CHAQUE ZONE du mode, en intervalles de propriété (forme, sources et
	// refus : document_zones.go). Chaque entrée pointe une zone de `mapObjectives.zones` par son
	// index. Absente hors des modes à zones, et quand l'appelant n'a fourni aucun catalogue de
	// carte — `coverage.zones` distingue les deux silences.
	ZoneStates []ZoneState `json:"zoneStates,omitempty"`
	// ZoneMarkers est L'ETAT DE CHAQUE MARQUEUR D'ECRAN DES ZONES : la lettre, l'equipe qui tient l'objet et
	// l'equipe qui capture, dans le temps (forme et limites : document_zone_markers.go). Sans lien a une zone du
	// catalogue : le film n'en porte aucun. Absente hors des modes a zones, et quand le film ne porte aucun
	// marqueur de zone — `coverage.zones.markers` distingue les silences.
	ZoneMarkers []ZoneMarker `json:"zoneMarkers,omitempty"`
	// VipCrown est LES PERIODES DE PORT DE LA COURONNE VIP, en intervalles de frames nommes par le
	// xuid du VIP (forme, sources et garde de mode : document_vip_crown.go). La couronne est a la
	// position de son porteur — le client la pose sur sa piste. Absente hors VIP —
	// `coverage.vipCrown` dit lequel des silences (film non-VIP contre film VIP sans periode).
	VipCrown []VipPeriod `json:"vipCrown,omitempty"`
	// BombArmings est L'ARMEMENT DE LA BOMBE d'Assaut : le début du hold, l'instant armé et la
	// mèche — le compte à rebours [t, t+fuseMs] se dessine sans autre donnée (forme, provenance
	// et refus : document_bomb_armings.go). Absente hors des variantes d'Assaut couvertes
	// (jamais One Bomb) — `coverage.bombArmings` dit lequel des silences.
	BombArmings []BombArming `json:"bombArmings,omitempty"`
	// SkullCarries est LES PERIODES DE PORTAGE DU CRANE d'Oddball, en intervalles de frames nommes
	// par le xuid du porteur (forme, sources et garde de mode : document_skull_carries.go). Le
	// crane porte est a la position de son porteur — le client le pose sur sa piste, comme la
	// couronne VIP. Absente hors Oddball — `coverage.skullCarries` dit lequel des silences (film
	// non-Oddball contre film Oddball sans portage). Le crane LIBRE (`objectiveObjects`) reste la
	// couche POSITION ; celle-ci est la couche PORTEUR.
	SkullCarries []SkullCarry `json:"skullCarries,omitempty"`
	// BombCarries est LES PERIODES DE PORTAGE DE LA BOMBE d'Assaut, en intervalles de frames
	// nommes par le xuid du porteur (forme, sources et garde de mode : document_bomb_carries.go)
	// — le patron de `skullCarries`, sur le canal des armes tenues. La bombe portee est a la
	// position de son porteur ; entre un lacher et la prise suivante, le client la derive des
	// periodes et des pistes (dernier point du lacheur — la bombe au sol n'a pas de canal
	// mesure). Absente hors de la famille bomb — `coverage.bombCarries` dit lequel des silences.
	BombCarries []BombCarry `json:"bombCarries,omitempty"`
	// BombStats est LES CINQ STATISTIQUES D'OBJECTIF DE L'ASSAUT, par joueur, reconstruites du
	// film (forme, provenance et réserves : bomb_stats.go ; câblage : bomb_stats_document.go).
	// L'API 343 n'en publie AUCUNE pour ce mode — le bundle `Stats` de `GetMatchStats` ne porte
	// ni `bomb` ni la famille `BombStats` du moteur, qui est de la TÉLÉMÉTRIE Bond et n'est
	// jamais répliquée dans le film (mesure Ghidra du 2026-09-04).
	// POURQUOI ELLES SONT DANS L'ARTEFACT ET PAS RECALCULÉES PAR LEUR CONSOMMATEUR : elles
	// naissent de quatre sources que SEULE la cuisson tient en pleine fidélité — la chronologie
	// de portage en MILLISECONDES (le document, lui, la publie en frames sous `bombCarries`),
	// le recalage film -> match, les armements datés et les actions d'objectif nommées. Les
	// re-dériver du document en ferait un SECOND décodeur du même fait, moins précis.
	//
	// ABSENT hors de la famille bomb — `bombStats.coverage` dit, DANS le bloc, quelles sources
	// ont été lues : un champ de joueur à `null` est une source non mesurée, jamais un zéro.
	BombStats *BombMatchStats `json:"bombStats,omitempty"`
	// BombEvents est LES FAITS DATÉS DE LA BOMBE — armements et explosions —, sur l'horloge du
	// FILM, la même que `objectives[].timeMs`. Chacun porte son acteur quand la jointure l'a
	// nommé, et la RÈGLE qui l'a nommé (`actorSource`) : `carry_drop` (la bombe a quitté les
	// mains, un geste observé) ou `carry_active` (personne d'autre ne la tenait, une présence
	// constatée) — deux forces de preuve, jamais confondues. Un fait SANS acteur est publié
	// quand même : l'instant est vrai, le nom manque, et l'inventer serait la seule vraie faute.
	BombEvents []BombEvent `json:"bombEvents,omitempty"`
	// Coverage dit, pour chaque calque, COMBIEN il a rattaché SUR COMBIEN existaient, et
	// pourquoi il a écarté le reste (cf. coverage.go).
	// POURQUOI C'EST DANS LE DOCUMENT ET PAS SEULEMENT DANS LES JOURNAUX : publier 147 tirs
	// sans dire que 519 existent laisse croire à l'exhaustivité. L'écart doit être lisible
	// là où le résultat l'est. Absent des artefacts construits avant cette version.
	Coverage          *Coverage          `json:"coverage,omitempty"`
	RoundClock        []ClockSample      `json:"roundClock,omitempty"`        // document_horloges.go
	OvertimeClock     []ClockSample      `json:"overtimeClock,omitempty"`     // document_horloges.go
	RespawnCountdowns []RespawnCountdown `json:"respawnCountdowns,omitempty"` // document_horloges.go
	Rules             *MatchRules        `json:"rules,omitempty"`             // document_regles.go
	ControlSpans      []ControlSpan      `json:"controlSpans,omitempty"`      // control_spans.go
	// Identity est LE REGISTRE D'IDENTITÉ du film (schéma 50, lot P2) : chaque lien entre une
	// entité du film et un joueur, avec sa PROVENANCE (`direct` / `catalogue` / `externe` /
	// `deduit` / `non_resolu`), la voie exacte qui l'a produit, et les BORNES entre lesquelles
	// il vaut (cf. identity_registry_section.go).
	// POURQUOI ELLE EST PUBLIÉE. Le document disait DÉJÀ qui porte une trace (`tracks[].xuid`)
	// sans jamais dire SUR QUOI ce nom repose : une lecture du film, un pont par morts, une
	// fermeture, une déduction par élimination — quatre forces de preuve que rien ne
	// distinguait. La section les sépare, et son récapitulatif (`identity.coverage`) est ce que
	// le gate corpus compare : une régression d'un lien `direct` vers un lien `deduit` y devient
	// visible, alors qu'elle était jusqu'ici indétectable. Absente des artefacts construits avant le schéma 50.
	Identity *IdentitySection `json:"identity,omitempty"`
	// Layers dit, CALQUE PAR CALQUE, SOUS QUELLE REVISION DE COUCHE il a ete produit (schema 62,
	// lot 4.2.1 du PLAN_DECODEUR_FILM ; ADR 0034, D-6 et D-7).
	//
	// La cle est la BALISE JSON du calque a cette racine ; la valeur est la revision de la couche
	// qui a decode ce que le calque publie — `source-...`, `profile-...`, `grammar-...`,
	// `killsource-...` (la couche des faits) ou `publication-<SchemaVersion>`. La table, la regle
	// d attribution et ses deux limites ecrites vivent dans `layers.go`.
	//
	// REGIME, IDENTIQUE A CELUI DE `coverage` :
	//
	//	objet ABSENT       artefact anterieur au schema 62
	//	entree ABSENTE     ce calque n a PAS ete produit — une REPONSE, pas un trou
	//	entree PRESENTE    produit, sous la revision nommee
	//
	// CE QU IL AJOUTE A `coverage`, ET POURQUOI CE N EST PAS LA MEME GRANDEUR : `coverage` dit CE
	// QUI a ete lu et ce que la lecture a coute ; `layers` dit SOUS QUELLE REVISION. C est la
	// seconde que la recuisson selective (lot 4.4) interroge — un artefact dont seule la
	// `publication` a bouge se republie depuis les faits au lieu de se redecoder.
	Layers map[string]string `json:"layers,omitempty"`
}
