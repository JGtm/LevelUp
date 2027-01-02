/**
 * LE CONTRAT DE TEXTE DU SCORE, DES FICHES ET DE L'EXPORT — bandeau de score, manches, points de vue, médias, fiches de joueur et export.
 * Extrait de `i18nContract.ts` (seuil de taille, CLAUDE.md n°5) ; `ReplayText` les compose par `extends`, la parité FR/EN
 * reste tenue par le typage.
 */
import type { EquipmentUsageText } from './equipmentUsage.i18n'

/**
 * Les munitions de l'ARME EN MAIN telles que la tuile compacte les dit en infobulle (I9 du plan
 * fiches compactes) : un compte `mag / res` (arme à chargeur), une charge restante en pour-cent
 * (familles plasma / mêlée / énergie), ou « pleines » (emplacement jamais écrit — flux
 * différentiel, le plein est la valeur par défaut).
 */
export type AmmoHint =
  | { kind: 'count'; mag: number; res?: number }
  | { kind: 'charge'; pct: number }
  | { kind: 'full' }

export interface ReplayTextScore {
  /**
   * LE BANDEAU DE SCORE au-dessus du terrain : deux barres de camp encadrant l'horloge de
   * lecture. Les deux camps s'y nomment par leur RAPPORT au joueur de la page (allié /
   * adverse) et non par leur nom d'équipe, qui est déjà en tête des colonnes de fiches —
   * le bandeau dit un affrontement, la colonne dit une identité.
   *
   * `roundNumberFmt` est le rang seul, affiché sous l'horloge ; `roundOfCountFmt` le
   * situe dans le match pour l'infobulle. Aucun des deux ne porte de valeur : entre deux
   * barres, un nombre sans camp ne se rattacherait à personne.
   */
  scoreBannerLabel: string
  scoreBannerAlly: string
  scoreBannerEnemy: string
  scoreBannerClock: string
  /**
   * La progression de GARDE de la colline (KOTH) : le libelle d'un filet, pas d'un nombre.
   * Il nomme la grandeur — sans lui, un lecteur d'ecran annoncerait un second pourcentage
   * sans dire de quoi, a cote de celui du score.
   */
  hillHoldAlly: string
  hillHoldEnemy: string
  roundNumberFmt: (index: number) => string
  roundOfCountFmt: (index: number, count: number) => string
  /**
   * LES PASTILLES DE MANCHE, au-dessus du score (Oddball et tout mode multi-manche). Une
   * rangée COMMUNE, une pastille par manche jouée, teintée au camp gagnant quand la manche est
   * tranchée — pleine = gagnée, vide = en cours ou à jouer. `roundDotsLabel` nomme la rangée
   * pour les lecteurs d'écran ; les trois formateurs disent l'état de chaque pastille (l'œil lit
   * la couleur, le lecteur d'écran lit le mot). Le camp est nommé par son RAPPORT au joueur de
   * la page (allié / adverse), comme le bandeau — jamais par une couleur ni un nom d'équipe.
   */
  roundDotsLabel: string
  /**
   * LE COMPTE DE MANCHES ÉCRIT EN CLAIR, à côté du rang de manche sous l'horloge (arbitrage
   * utilisateur du 2026-08-29). Les pastilles le disent déjà à l'œil ; ce libellé le dit au
   * lecteur d'écran et à qui compte mal des ronds. Toujours « allié - adverse », l'ordre du
   * bandeau. Il se lit À L'IMAGE COURANTE, comme les pastilles : c'est un compte EN COURS,
   * pas le verdict du match (celui-ci vient de l'API, sur l'écran de fin).
   */
  roundDotAllyFmt: (index: number) => string
  roundDotEnemyFmt: (index: number) => string
  roundDotPendingFmt: (index: number) => string
  /**
   * LE MESSAGE INTER-MANCHE : bref et non bloquant, il paraît à la bascule d'une manche à la
   * suivante et dit la manche qui vient de se TERMINER. Dérivé de la position de lecture comme
   * l'écran de fin — visible dans une courte fenêtre autour de la bascule, il se rejoue si l'on
   * repasse dessus. C'est aussi le point de déclenchement du son « manche terminée ».
   */
  roundOverFmt: (index: number) => string
  /**
   * LE COMPTE À REBOURS DE LA BOMBE (Assaut, schéma 29) : le bandeau affiché pendant la mèche,
   * de l'armement à l'explosion. `remaining` arrive déjà formaté (`formatSeconds`, « 4,9 s ») —
   * le texte ne porte que le fait : la bombe est armée, il reste ce temps.
   */
  bombArmedFmt: (remaining: string) => string
  /** Un délai court (ms) en secondes à une décimale, au séparateur de la langue : « 4,9 s ». */
  secondsFmt: (ms: number) => string
  /**
   * L'ÉCRAN DE FIN DE MATCH, à l'instant où la lecture atteint la fin déclarée.
   *
   * IL N'Y A PAS DE CLÉ DE TITRE ICI, ET C'EST VOULU (amendement utilisateur du 2026-08-26) :
   * le titre est le libellé canonique de l'issue, publié par `outcomes.toml` du titre via
   * `/field-mappings` et déjà localisé (« Victoire » / « Defeat » / « Tie »). Le fabriquer une
   * deuxième fois ici, c'est deux mots pour le même verdict sur deux pages du même match —
   * exactement ce que la règle de réutilisation existe pour empêcher. Ne restent ici que les
   * textes PROPRES à cet écran.
   *
   * `victoryPanelLabel` nomme la région pour les lecteurs d'écran. Le panneau apparaît SANS
   * geste de l'utilisateur (la lecture arrive au bout) : sans nom de région, l'annonce
   * `aria-live` tomberait dans le vide.
   *
   * `victoryScoreLabel` désigne la ligne de score FINAL — celui de la fin du match, pas celui
   * de l'image lue : le bandeau au-dessus dit déjà le second, et les deux se ressemblent trop
   * pour rester anonymes l'un à côté de l'autre.
   */
  victoryPanelLabel: string
  victoryScoreLabel: string
  /**
   * LES QUATRE PISTES DE LA FRISE (planche 2a, 2026-08-28). Les trois premières nomment ce
   * qu'on lit sous le curseur : les éliminations et les morts du joueur regardé, les
   * éliminations de ses coéquipiers, et qui menait à cet instant. Ce sont des ÉTIQUETTES DE
   * LIGNE, pas des titres — d'où des mots seuls, à l'échelle d'une frise haute de quelques
   * pixels.
   *
   * `trackYou` (« Toi ») A DISPARU LE 2026-09-07 (lot L3) : la première rangée ne porte plus une
   * étiquette mais le MENU de point de vue, dont le texte visible est le gamertag choisi. Le mot
   * « Toi » y serait faux dès qu'on regarde quelqu'un d'autre, et la commande se nomme désormais
   * par `viewpointLabel`. Clé retirée plutôt que gardée « au cas où » (règle n° 7 du dépôt) —
   * une string sans lecteur est du texte mort que les deux tables doivent tenir en phase.
   *
   * `trackTeammates` remplace `trackAllies` le 2026-09-07 (décision 5 du plan « frise, point de
   * vue ») : la piste montrait les joueurs marqués AMIS — y compris ceux de l'équipe adverse —
   * et montre désormais les COÉQUIPIERS du point de vue. Deux populations différentes, deux
   * mots différents ; garder « Alliés » aurait fait une doc inversée à l'écran.
   *
   * `dominanceOfFmt` date une bande de dominance dans son infobulle : l'équipe y est nommée
   * par la cascade du scoreboard (`labelOf`), la même que les colonnes et le bandeau. Elle
   * dit AUX FRAGS depuis le 2026-08-28 : la piste ne lit plus le compteur du mode (captures,
   * secondes de balle) mais le nombre d'éliminations de chaque camp — « mène » tout court
   * laisserait croire au score du tableau.
   *
   * `dominanceTied` nomme la bande d'ÉGALITÉ (l'encre `outcome-draw`), qui est l'état du coup
   * d'envoi et de tout retour à parité : sans elle, la bande bleue serait la seule de la piste
   * dont le survol ne dirait rien.
   */
  trackTeammates: string
  trackDominance: string
  /**
   * LE MENU DE POINT DE VUE (2026-09-07, lot L3), à la place du libellé de la première piste.
   *
   * `viewpointLabel` est le NOM ACCESSIBLE de la commande : « Point de vue », pas « Toi ». Le
   * texte visible du menu est un gamertag, qui ne dit pas de quoi il est la réponse — sans ce
   * nom, un lecteur d'écran annoncerait une liste déroulante anonyme au milieu d'une frise.
   *
   * Les sections du menu sont les CAMPS DU FILM, nommés comme les colonnes de fiches : aucune
   * section « sans équipe » (décision du 2026-10-06).
   *
   * `viewpointNoData` est l'infobulle des options INERTES (décision 7 bis) : un joueur sans ligne
   * de tableau de score reste dans le camp que le film lui donne, mais sa piste serait vide quoi
   * qu'il arrive. Le menu le dit au lieu de laisser cliquer sur un choix sans effet.
   */
  viewpointLabel: string
  viewpointNoData: string
  dominanceOfFmt: (team: string) => string
  dominanceTied: string
  /**
   * LA PISTE SCORE (2026-08-28) : la même lecture que la dominance, mais sur le compteur du
   * MODE. Elle n'apparaît pas en Slayer, où le score EST le compte des frags — d'où trois
   * chaînes jumelles et non partagées : « mène aux frags » et « mène au score » sont deux
   * affirmations différentes, et les fondre en une seule (« mène ») rendrait les deux rangées
   * indiscernables au survol, précisément là où on les compare.
   *
   * Les séparateurs de manche de cette piste réutilisent `roundOverFmt` — le même mot que
   * l'écran inter-manche, pour la même chose.
   */
  trackScore: string
  scoreOfFmt: (team: string) => string
  scoreTied: string
  /**
   * LA PISTE DES MÉDIAS, son état VIDE, et la lightbox qui ouvre un média.
   *
   * LA DONNÉE EST ARRIVÉE le 2026-08-28 (phase 2 : l'onglet médias du match, recalé sur l'axe
   * du rejeu) : « aucun média » reste un état honnête, mais c'est désormais un fait DU MATCH
   * et non plus l'attente d'une source. `mediaPausedHint` est la pastille de la lightbox :
   * ouvrir un média met le rejeu en pause, et sans ce mot un lecteur qui referme ne saurait
   * pas pourquoi le film n'a pas avancé.
   *
   * LES DEUX ÉCHECS DE LECTURE SONT DISTINCTS, et le lecteur n'y peut pas la même chose : un
   * navigateur sans HLS ne lira JAMAIS ce clip (il faut en changer), tandis qu'un flux en
   * erreur peut être réessayé. Un message unique les confondrait.
   */
  mediaTrack: string
  mediaEmpty: string
  mediaOpen: string
  mediaClose: string
  mediaPausedHint: string
  mediaHlsUnsupported: string
  mediaHlsError: string
  /**
   * REPLI DE LA FRISE (retour utilisateur du 2026-08-28). Les deux libellés portent le GESTE
   * OFFERT, pas l'état courant : c'est ce que le lecteur va déclencher en cliquant, et c'est la
   * convention des noms accessibles de commandes. L'état, lui, se lit dans `aria-expanded`.
   */
  tracksCollapse: string
  tracksExpand: string
  unknownPlayer: string
  /**
   * `markMe` — dernier vestige textuel des glyphes d'identité du fil. Le rond du joueur actif
   * ne se DESSINE plus nulle part depuis le 2026-08-24 ; le glyphe « ami » qui restait au fil
   * (ex-`PlayerMark.tsx`) est retiré à son tour le 2026-09-02 (décision D5) — sa clé
   * `markFriend` part avec lui. `markMe` ne sert donc plus qu'au libellé lecteur d'écran du
   * joueur de la page (retirer un dessin ne doit pas retirer une information).
   */
  markMe: string
  healthLabel: string
  shieldLabel: string
  abilityLabel: string
  loadoutAge: string
  /**
   * PROVENANCE d'un relevé d'armes lu à la CRÉATION du corps (`loadouts[].src === 'birth'`,
   * schéma 69) : l'infobulle la dit avant l'âge — une dotation de naissance n'est pas une
   * image-clé, et le lecteur doit savoir d'où vient ce qu'il voit.
   */
  loadoutBirth: string
  loadoutAhead: string
  /**
   * LES REPORTS DE LA TUILE COMPACTE (plan fiches compactes 2026-09-06, I9) : ce qui quitte la
   * tuile passe en infobulle AVEC SA VALEUR. `weaponStowedFmt` nomme l'arme rangée (la seconde
   * cellule d'arme n'existe plus) ; `playerScoreLiveFmt` porte le score personnel à l'instant
   * lu (la cellule de score n'existe plus) ; `ammoHintFmt` dit les munitions de la main —
   * compte, charge restante, ou pleines. Rien n'est composé quand rien n'est en main (D=2) :
   * l'appelant (`model/handCellHint.ts`) ne l'appelle pas.
   */
  weaponStowedFmt: (name: string) => string
  playerScoreLiveFmt: (score: number) => string
  ammoHintFmt: (ammo: AmmoHint) => string
  /** Badge de lancer sur la fiche (le `.gic` du POC) : l'auteur est écrit dans le film. */
  grenadeThrown: string
  /** L'encadré de la fiche morte (option 2a) : le mot d'état, puis le décompte lu. */
  eliminatedLabel: string
  respawnIn: string
  goneLabel: string
  goneValue: string
  /** Ligne d'inventaire : grenades, capacité, munitions. */
  inventoryAge: string
  inventoryAhead: string
  grenadeSelected: string
  grenadeSelectedRead: string
  grenadeSelUnknown: string
  /**
   * ÂGE PROPRE À LA BOÎTE DE GRENADES (schéma 20) : l'axe `grenadeReads` ne tombe pas sur les
   * images-clés de l'inventaire, la boîte ne peut donc pas emprunter l'âge de la rangée. Un âge
   * négatif est une lecture À VENIR et se dit comme telle — jamais déguisée en passé.
   */
  grenadeAge: string
  grenadeAhead: string
  /** Type de grenade sans nom au catalogue du document : le rang lu reste écrit, il est la seule chose de vraie. */
  grenadeRank: (rank: number) => string
  /**
   * Capacité absente de la table du titre : la fiche pose un GLYPHE NEUTRE (pas un
   * caractère, décision utilisateur du 16/08) et dit en infobulle ce qu'on ne sait pas —
   * le RANG lu reste écrit, parce qu'il est la seule chose de vraie à cet endroit.
   */
  abilityUnidentified: (rank: number) => string
  abilityAge: string
  abilityAhead: string
  /**
   * LES CHARGES DE LA CAPACITÉ PORTÉE (schéma 38 enrichi, lot P6) : le compte de la lecture
   * la plus récente de la même vie et du même équipement — et « PLEIN » QUALITATIF avant la
   * première lecture (décision utilisateur du 04/09) : le film ne transmet RIEN au ramassage,
   * un chiffre serait inventé. « Plein » ne se lit que dans l'infobulle de la vignette
   * (`abilityChargesFullHint`). Une famille que le canal ne mesure pas n'affiche rien du tout
   * — ni compte, ni « plein » (cf. `abilityChargeLogic.ts`).
   */
  abilityChargesFullHint: string
  abilityChargesCount: (n: number) => string
  abilityChargesAge: string
  /**
   * État ACTIF d'un équipement, par FAMILLE mesurée (jamais un libellé libre) : le
   * camouflage rend la fiche vitreuse, le surbouclier l'encadre d'or (cahier des
   * charges Notion 21.1, rendu par `ui/ReplayPlayerCard.tsx`). La clé est l'identifiant
   * stable publié par le document (`fam`) — une famille inconnue n'a pas de libellé et
   * ne reçoit aucun effet.
   */
  equipmentActive: Record<'camo' | 'overshield', string>
  /**
   * LE PASSAGE PAR TRANSLOCATEUR (mesuré : deux canaux concordants, cf. placementTeleport.ts) —
   * la phrase de l'éclat violet puis jaune-orangé que la fiche porte brièvement après le saut.
   * Hors de `equipmentActive` PARCE QUE la clé n'est pas une famille d'épisode du document :
   * c'est un ÉVÉNEMENT reconstruit des pistes, pas un état mesuré par le canal des épisodes.
   */
  translocationFlash: string
  /** La POSE de la faille (riftPoses) : même éclat de fiche, phrase propre. */
  translocationPose: string
  /**
   * LE JOUEUR DANS UNE ZONE D'ÉQUIPEMENT (cf. equipmentZones.ts) : les trois états que la
   * fiche sait dire — champ de réparation, écran occultant, capteur adverse. Les clés sont
   * les RÈGLES DE RENDU du calque (`PlacementKind`), la même convention que `placementFamily`
   * ci-dessus : la zone de la fiche et le disque de la carte sont le même objet.
   */
  zonePresence: Record<'field' | 'shroud' | 'sensor', string>
  /**
   * LE PORTEUR D'OBJECTIF (cf. objectiveMark.ts) : la phrase que le filigrane de la fiche dit
   * en toutes lettres dans l'infobulle. Les clés sont les GENRES DE MARQUE, jamais les modes —
   * un même objet se retrouve d'un mode à l'autre, et la fiche ne connaît pas le mode.
   *
   * DEUX RÉGIMES DANS LA MÊME TABLE, ET LES LIBELLÉS DOIVENT LE DIRE : `flag`, `skull`, `vip`
   * et `hill` sont des ÉTATS qui durent — « porte », « est » ; `zone` et `bomb` sont des
   * ÉVÉNEMENTS tenus quelques secondes — « vient de » — parce que la donnée n'attribue à un
   * joueur que l'INSTANT, jamais la durée d'une capture ni le port de la bombe.
   */
  objectiveCarry: Record<'flag' | 'skull' | 'vip' | 'hill' | 'zone' | 'bomb', string>
  /**
   * LE TABLEAU DES USAGES D'ÉQUIPEMENT (page match, onglet Chronologie). Bloc à part parce que
   * ces textes ne servent PAS le rejeu lui-même : ils servent son BILAN, une autre surface.
   */
  equipmentUsage: EquipmentUsageText
  /** Pictogramme « munitions pleines » (emplacement jamais écrit) : décision produit 4. */
  ammoFullLabel: string
  drawnUnknown: string
  /**
   * Lecture d'inventaire VIDE (schéma 19, `inventory[].empty`). Le LIBELLÉ se lit à l'écran,
   * l'INDICE porte l'explication et se termine par l'âge de la lecture VIDE — la sienne, pas
   * celle de l'équipement affiché à côté : les deux lectures ne datent pas du même instant, et
   * les confondre ferait passer un état de vingt secondes pour frais.
   *
   * DEUX ÉTATS ET PAS UN : `dead` est corroboré par le fil des éliminations, `empty` ne l'est
   * pas. Les fondre sous un seul mot ferait affirmer une mort qu'aucune pièce n'établit.
   *
   * LA SECONDE MOITIÉ DE L'INFOBULLE DIT CE QUE L'ÉCRAN MONTRE À CÔTÉ, et elle a DEUX formes
   * parce qu'il y a deux situations. `inventoryFallbackHint` (suivi de l'âge de la lecture
   * PLEINE) quand une lecture pleine antérieure est effectivement substituée ;
   * `inventoryNoPriorHint` quand il n'en existe AUCUNE — la fiche n'affiche alors aucun
   * équipement, et promettre « la dernière lecture pleine » serait faux.
   */
  inventoryDeadLabel: string
  inventoryDeadHint: string
  inventoryEmptyLabel: string
  inventoryEmptyHint: string
  inventoryFallbackHint: string
  inventoryNoPriorHint: string
  /**
   * L'EXPORT HORS TEMPS REEL — la commande, son dialogue, et ce qu'il annonce pendant qu'il
   * calcule.
   *
   * `exportHint` dit la SEULE chose qui distingue cette commande de l'enregistrement qu'elle
   * remplace : le fichier ne se paie pas en temps de match. `exportRunningHint` prévient que
   * le terrain va défiler très vite sous les yeux — sans cela, un utilisateur croirait à un
   * emballement du rejeu.
   */
  exportVideo: string
  exportHint: string
  exportDialogTitle: string
  exportFrom: string
  exportTo: string
  exportWithSound: string
  /**
   * LE FORMAT DU FICHIER (2026-09-16) : le libellé du choix, et chaque option — son nom court
   * suivi de ses dimensions (« 1080p (1920 × 1080) »), pour qu'on sache ce qu'on dépose avant
   * de le déposer. Le choix est retenu dans le navigateur.
   */
  exportFormat: string
  exportFormatOptionFmt: (name: string, width: number, height: number) => string
  /**
   * LE CADRAGE DU CLIP (2026-09-16, décision D6) — proposé SEULEMENT sur une carte zoomée :
   * la carte entière (défaut), ou le cadrage de l'écran avec son palier (« Cadrage actuel (2x) »).
   */
  exportFraming: string
  exportFramingWhole: string
  exportFramingCurrentFmt: (zoom: number) => string
  exportStart: string
  exportCancel: string
  exportClose: string
  exportRunningHint: string
  /** « Image 4 200 / 18 000 » : ce que la barre de progression dit en toutes lettres. */
  exportProgressFmt: (done: number, total: number) => string
  /**
   * « Plage exportée : 4:32 » — la durée de MATCH demandée, et non celle du fichier : quand la
   * plage va jusqu'au bout, le clip tient sa dernière image quelques secondes de plus, le temps
   * qu'on lise le verdict et que le son s'achève.
   */
  exportLengthFmt: (clock: string) => string
  /** L'export a ECHOUE : le dialogue le dit au lieu de se vider en silence. */
  exportFailed: string
  /**
   * LA PHASE DE PREPARATION, avant la premiere image encodee : polices, logo, decodage des
   * sons, mixage hors ligne, encodage de la piste. Elle dure plusieurs secondes sur un match
   * charge en sons, et la barre y resterait sinon a zero sans rien expliquer.
   */
  exportPreparing: string
  /** « ~1:20 restantes » — l'estimation, absente tant qu'elle danserait. */
  exportEtaFmt: (clock: string) => string
  /** « Fichier depose : rejeu-....mp4 » — la fin se dit, avec le nom du fichier. */
  exportDoneFmt: (filename: string) => string
  /** Le son etait demande, le navigateur l'a refuse : le clip est muet, et on le DIT. */
  exportMutedFallback: string
  /**
   * LES NOMS DES PISTES SONORES du clip. Ils sont ECRITS DANS LE FICHIER : c'est ce qu'un
   * montage affiche dans sa liste de pistes, et la seule chose qui distingue « bruitages » de
   * « voix » pour qui ouvre le clip six mois plus tard.
   *
   * `exportTrackMix` vient TOUJOURS EN PREMIER : un lecteur ordinaire ne joue que la premiere
   * piste, et un navigateur n'expose meme pas les autres.
   */
  exportTrackMix: string
  exportTrackSfx: string
  exportTrackVoice: string
  exportTrackMusic: string
}
