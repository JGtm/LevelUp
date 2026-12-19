/**
 * i18nContract.ts — LE CONTRAT DE TEXTE du rejeu 2D : un champ par string affichée, et la
 * raison d'être de chacune en commentaire.
 *
 * EXTRAIT DE `i18n.ts` LE 2026-08-18 (lot R2-V) : le fichier portait le contrat ET les deux
 * tables de traduction, et il avait franchi le seuil de taille du dépôt (CLAUDE.md n°5, 505
 * lignes). La découpe tombe sur une ligne qui se dit en une phrase — d'un côté ce que l'UI
 * PROMET d'afficher, de l'autre ce que chaque langue en DIT.
 *
 * LA PARITÉ FR/EN RESTE TENUE PAR LE TYPAGE : `Record<ReplayLocale, ReplayText>` dans
 * `i18n.ts` refuse toute langue à laquelle il manque un champ.
 */
import type { FeedCategoryId } from '../model/feedFilterLogic'
import type { ObjectiveFeedStat } from '../model/objectiveFeedLogic'
import type { FeedLinesText } from './feedLines.i18n'
import type { FramesText } from './frames.i18n'
import type { HillSequenceText } from './hillSequence.i18n'
import type { ChatterText } from './chatter.i18n'
import type { LivesText } from './lives.i18n'
import type { ReliefText } from './relief.i18n'
import type { PlayerInstantText } from './playerInstant.i18n'
import type { PlayerPanelText } from './playerPanel.i18n'
import type { RespawnForecastText } from './respawnForecast.i18n'
import type { RosterText } from './roster.i18n'
import type { Scene3dText } from './scene3d.i18n'
import type { SettingsText } from './settings.i18n'
import type { ReplayTextLayers } from './i18nContract.layers'
import type { ReplayTextScore } from './i18nContract.score'
export type { AmmoHint } from './i18nContract.score'

export interface ReplayText extends ReplayTextLayers, ReplayTextScore {
  title: string
  back: string
  play: string
  pause: string
  restart: string
  loading: string
  empty: string
  /**
   * LE REJEU N'A PAS PU ÊTRE CHARGÉ (erreur autre qu'un 404, cf. `model/replayLoadState`) : le
   * match a un rejeu, le serveur ne l'a pas servi. Titre, explication et bouton pour réessayer.
   */
  loadErrorTitle: string
  loadErrorDescription: string
  loadErrorRetry: string
  /**
   * LE BADGE ADMIN « version de schéma » (lot A, 2026-09-11) : visible UNIQUEMENT quand
   * `useAppShellStore((s) => s.isAdmin)` est vrai (règle produit — un non-admin ne voit rien,
   * pas même un badge vide). Cinq formes, une par état de `ReplaySchemaStatus`
   * (`model/replaySchemaStatusLogic.ts`) :
   *  - `schemaBadgeUpToDateFmt` : l'artefact porte déjà la version que le producteur écrirait
   *    aujourd'hui ;
   *  - `schemaBadgeStaleFmt` : l'artefact est en retard — le second nombre est la version
   *    COURANTE du producteur, à recuire ;
   *  - `schemaBadgeStalePublicationFmt` (2026-09-18, lot 4.4.2, schéma 62) : l'artefact est en
   *    retard ET le module PROUVE que seule la couche de PUBLICATION a bougé — sa révision est
   *    `publication-<schemaVersion>`, donc la comparaison des deux nombres suffit. Les quatre
   *    couches de décodage ne sont PAS nommables : leurs révisions courantes ne sont pas
   *    transportées (§4 du plan, non retenu). UNE SEULE clé de plus, et AUCUN cinquième état :
   *    c'est le même `stale`, dit plus précisément ;
   *  - `schemaBadgeStaleNoTargetFmt` (2026-09-13, lot 0.B) : l'artefact est SOUS la version
   *    minimale que ce client déclare afficher, et aucune version de producteur n'est
   *    connue (en-tête absent). Il est à recuire, mais on ne peut nommer aucune cible :
   *    l'écrire quand même ferait passer un seuil de compatibilité pour la version du jour ;
   *  - `schemaBadgeUnknownFmt` : aucune comparaison possible (en-tête `X-Replay-Latest-
   *    Schema-Version` absent — artefact antérieur à ce lot, ou réponse mise en cache) : le
   *    badge dit la seule chose qu'il sait, la version LUE, sans jamais affirmer un statut ;
   *  - `schemaBadgeInvalidFmt` (2026-09-13, lot 0.B) : le document ne respecte pas le contrat
   *    (`lib/replay/replayDocumentSchema.ts`, validé à la frontière de transport). Le second
   *    argument est le PREMIER manquement, chemin compris — un badge qui dirait seulement
   *    « invalide » obligerait à rouvrir le réseau pour savoir quoi. Le DÉTAIL lui-même se dit
   *    par les trois entrées `contract*` ci-dessous, une par genre de manquement
   *    (`ReplayContractIssue`) : le module de schéma rend des DONNÉES, jamais une phrase — une
   *    phrase fabriquée là-bas ne passerait par aucune table de langue, et c'est exactement le
   *    défaut qu'a trouvé la ronde 2 de la revue (fragment FR au milieu d'une phrase EN).
   *    `contractInvalidFieldFmt` reçoit le texte de zod, en anglais et NON traduit : c'est un
   *    diagnostic technique d'administrateur, pas une phrase de produit.
   */
  schemaBadgeUpToDateFmt: (schemaVersion: number) => string
  schemaBadgeStaleFmt: (schemaVersion: number, latestSchemaVersion: number) => string
  schemaBadgeStaleNoTargetFmt: (schemaVersion: number) => string
  schemaBadgeStalePublicationFmt: (schemaVersion: number, latestSchemaVersion: number) => string
  schemaBadgeUnknownFmt: (schemaVersion: number) => string
  schemaBadgeInvalidFmt: (schemaVersion: number, detail: string) => string
  contractUnknownKeysFmt: (keys: string) => string
  contractInvalidFieldFmt: (path: string, detail: string) => string
  contractMalformed: string
  /**
   * L'ÉTIQUETTE DE LA FLÈCHE HORS CADRE (plan escouade hors cadre, chantier B, décision D2,
   * 2026-09-10) : le nom du joueur (ou du porteur d'objectif) ET la distance jusqu'à sa
   * position réelle, hors du cadre visible à zoom serré (2x/3x). La distance reçue est en UNITÉS DU
   * JEU (positions du rejeu) : elle s'écrit en mètres (`gameUnitsToMeters`). Le symbole du mètre (« m »)
   * est IDENTIQUE en français et en anglais — ce n'est pas un anglicisme à traduire — mais la
   * composition passe quand même par ce contrat pour garder la parité de typage (règle
   * CLAUDE.md n°1 : toute string UI en FR ET EN).
   */
  offscreenMarkerFmt: (name: string, gameUnits: number) => string
  /**
   * LA MÊME ÉTIQUETTE, PLUSIEURS OCCUPANTS SANS CONDUCTEUR NOMMÉ (lot 4.4, véhicule hors
   * cadre, 2026-09-10) : un véhicule à plusieurs occupants dont aucun nom ne peut porter seul
   * l'étiquette (cf. `vehiclesPaint.vehicleOffscreenText`) affiche un COMPTE plutôt qu'un nom.
   */
  offscreenGroupMarkerFmt: (count: number, gameUnits: number) => string
  /**
   * AVIS « INSTANT NON CALÉ » : un lien tactique demandait un instant sur l'horloge du MATCH,
   * mais l'artefact de ce match n'a pas d'origine du film (`matchClock` rend `null`). Le rejeu
   * s'ouvre quand même, au DÉBUT — jamais sur un saut approximatif présenté comme exact.
   * Cf. `lib/replay/replayLogic.resolveTacticalOpenAtFrame`.
   */
  openAtNoOriginTitle: string
  openAtNoOriginDescription: string
  speed: string
  time: string
  /**
   * LES SAUTS DE LA BARRE (planche 2a, 2026-08-28) : le libellé PORTE LA DURÉE plutôt que de
   * la répéter à côté du bouton — l'icône dit le sens, le nom accessible dit combien. La
   * valeur vient de `SKIP_SECONDS` (replayCanvasConfig.ts) : changer la convention à un seul
   * endroit change les deux libellés.
   */
  skipBackFmt: (seconds: number) => string
  skipForwardFmt: (seconds: number) => string
  /**
   * LES DEUX NOTES DU MENU DE VITESSE. `speedNormal` marque la vitesse de référence (on
   * cherche « comment je reviens à la normale ? », pas « qu'est-ce que 1× »). `speedMuted`
   * marque celles où le son se tait — le menu ne la pose que sur les vitesses que
   * `soundPlaysAtSpeed` (replaySoundCursor.ts) refuse, donc la borne n'est écrite nulle part
   * dans le texte : elle se lit sur les entrées qui portent la note.
   */
  speedNormal: string
  speedMuted: string
  /**
   * LE NOM DE LA BARRE D'ESPACE, et c'est la SEULE touche du lecteur qui se traduit. Les autres
   * rappels de la barre — R, M, ←, → — sont des touches physiques : leur nom est le glyphe
   * gravé dessus, identique dans les deux langues. « Espace » ne l'est pas ; l'écrire en dur
   * aurait laissé un mot français dans une interface anglaise.
   */
  keySpace: string
  /** Kill feed synchronisé sur l'horloge du rejeu. */
  /**
   * Le MENU DU FIL : le titre est le bouton qui ouvre la liste des cases à cocher, et dit ce qui est coché (« Tout »,
   * « Aucune » ou « n sur m »). Un libellé par catégorie (`FeedCategoryId`) ; le typage refuse une catégorie sans nom.
   */
  feedFilterLabel: Record<FeedCategoryId, string>
  /** Nom accessible du menu des catégories du fil (déclencheur et liste). */
  feedFilterMenuLabel: string
  feedFilterTitle: string
  /** L'en-tête de la liste, et ses deux raccourcis : tout cocher, tout décocher (ils servent aussi de mots du titre). */
  feedFilterHeading: string
  feedFilterAll: string
  feedFilterNone: string
  feedFilterSomeFmt: (on: number, total: number) => string
  /** Pourquoi une case reste grisée : le match n'a aucune ligne de cette famille. */
  feedFilterUnavailable: Record<'objectives' | 'replies', string>
  /**
   * LES DEUX ÉTATS VIDES DU FIL, DEUX TEXTES (le bloc vide en pointillé du projet). « Rien à cet
   * instant » : le match a des lignes pour ce filtre, mais plus tard dans la lecture. « Aucune
   * entrée pour ce match » : aucune ligne de ce filtre dans tout le match — ne pas les confondre,
   * le premier se résout en lisant, le second jamais.
   */
  killFeedEmpty: string
  killFeedEmptyHint: string
  feedEmptyMatch: string
  feedEmptyMatchHint: string
  /** Aucune case cochée : le fil est vide par choix. */
  feedNoneChecked: string
  feedNoneCheckedHint: string
  /**
   * L'action d'une ligne d'OBJECTIF, après le nom du joueur : un libellé pour CHAQUE action de la
   * liste fermée du décodeur (`ObjectiveFeedStat`, tenue par un garde-rail qui relit `named.go`).
   * Strongholds se dit « bases » ; aucun possessif, aucun anglicisme.
   */
  feedObjectiveAction: Record<ObjectiveFeedStat, string>
  /** La prise d'une arme ou d'un bonus sur un socle : `name` est le nom de ce qui a été pris. */
  feedPickupAction: (name: string) => string
  /** La montée à bord d'un véhicule : `name` est le nom du véhicule. */
  feedVehicleAction: (name: string) => string
  /** Une arme ramassée au sol (pas sur un socle) : `name` est le nom de l'arme. */
  feedGroundPickupAction: (name: string) => string
  /** La destruction d'un véhicule par un auteur connu, nommé devant la phrase : `name` est le véhicule. */
  feedVehicleDestroyedBy: (name: string) => string
  /** La destruction d'un véhicule sans auteur connu : `name` est le véhicule. */
  feedVehicleDestroyed: (name: string) => string
  /** Le joueur mort avec le véhicule (le seul que le film nomme), en fin de phrase : `who` est son nom. */
  feedVehicleKilledWho: (who: string) => string
  /**
   * Plusieurs joueurs morts avec le véhicule : leur nombre `{n}`, à la forme de pluriel `one` ou
   * `other` de la langue (`Intl.PluralRules`). Sans possessif.
   */
  feedVehicleKilledOne: string
  feedVehicleKilledOther: string
  killFeedUnknownWeapon: string
  /**
   * L'infobulle d'une ligne de frag, qui est un BOUTON : ce que le clic fait — poser la lecture en
   * pause à l'instant du frag et mettre le tueur et la victime en valeur sur la carte. Elle précède
   * l'éventuelle explication d'absence d'assistant.
   */
  killFeedFocusHint: string
  /** Le panneau de joueur (lot 4) : ses textes vivent dans `playerPanel.i18n.ts`. */
  playerPanel: PlayerPanelText
  /** Les deux cadres du lecteur : `frames.i18n.ts`. */
  frames: FramesText
  /** La vue 3D (bandeau de préparation, haute définition, caméra) : `scene3d.i18n.ts`. */
  scene3d: Scene3dText
  /** Les joueurs dans la colonne et la rangée : `roster.i18n.ts`. */
  roster: RosterText
  /** La fiche du joueur à l'instant lu : `playerInstant.i18n.ts`. */
  playerInstant: PlayerInstantText
  /** Les répliques des Spartans (bulles, icône de voix, fil, familles, fréquence, voix) : `chatter.i18n.ts`. */
  chatter: ChatterText
  /** Les traces des vies du panneau de la vue (apparitions, morts, tueurs, qui, quand) : `lives.i18n.ts`. */
  lives: LivesText
  /** Le panneau de la vue (rubriques, préréglages souples, Mes vues, accès rapide, pied) : `settings.i18n.ts`. */
  settings: SettingsText
  /** Le fond « Relief », ses traits et la commande d'étage du panneau de la vue : `relief.i18n.ts`. */
  relief: ReliefText
  /** La probabilité de réapparition (interrupteur du groupe « Vies » et textes du calque) : `respawnForecast.i18n.ts`. */
  respawnForecast: RespawnForecastText
  /** La suite des collines jouées du Roi de la colline (pastille posée sur la carte) : `hillSequence.i18n.ts`. */
  hillSequence: HillSequenceText
  /** Les lignes d'objectif du fil hors action nommée (badge, assistances, manche, crâne, colline) : `feedLines.i18n.ts`. */
  feedLines: FeedLinesText
  killFeedNoAssistHint: string
  killFeedKillerShare: (pct: number) => string
  /** Infobulle de la zone nommée où se trouvait la victime, à son instant : le nom complet. */
  killFeedVictimZone: (zone: string) => string
  /**
   * L'ASSISTANCE EST UN PICTOGRAMME, PAS UN MOT (décision utilisateur du 16/08) : le fil
   * n'écrit plus « assisté par », il pose une marque puis le nom. Ce libellé est ce que la
   * marque DIT (infobulle + lecteur d'écran) — elle ne se lit pas toute seule.
   */
  killFeedAssistMark: string
  /** Ligne de mort NEUTRE (suicide, chute, sortie) : le mot affiché et son infobulle. */
  killFeedDeathLabel: string
  killFeedDeathHint: string
  /**
   * Le TYPE de la mort neutre, quand le film l'établit. Clés = les identifiants stables
   * publiés par le document (`kind`) — un type inconnu n'a pas de libellé et n'affiche
   * aucune icône, la ligne garde son repère neutre.
   */
  killFeedDeathKind: Record<'environment' | 'suicide', string>
  /**
   * Lignes d'ENTRÉE/SORTIE de partie du fil (presenceFeed.ts, 2026-09-02). UN SEUL jeu de
   * libellés (« a rejoint / a quitté la partie »), deux infobulles selon la source : la
   * PARTICIPATION API (drapeaux joined/left_in_progress, précise) et le REPLI dérivé des
   * bornes de vie du film (matchs sans les colonnes), dont l'infobulle porte la réserve : le
   * film ne distingue pas un départ d'une élimination définitive sur un mode à manches.
   */
  presenceJoined: string
  presenceLeft: string
  presenceJoinedHint: string
  presenceLeftHint: string
  presenceJoinedDerivedHint: string
  presenceLeftDerivedHint: string
  /** Sons du rejeu (lot 5 parité) : COUPÉ PAR DÉFAUT, l'utilisateur l'active. */
  sound: string
  soundHint: string
  soundVolume: string
  /**
   * LE CURSEUR DE VOLUME QUAND LE SON EST COUPÉ (demande utilisateur du 2026-08-25 : « couper
   * le son ne doit plus faire disparaître la barre de volume »). Le curseur RESTE, à zéro et
   * inerte ; ce texte est ce qui l'empêche de se lire comme un réglage cassé — il dit l'état
   * (zéro) ET ce que fera le retour du son (le niveau réglé revient, il n'est pas perdu).
   */
  soundVolumeMutedHint: string
  /** Le son est activé mais tu par la vitesse de lecture — le dire, pas le cacher. */
  soundFastHint: string
  soundCategory: Record<'weapon' | 'grenade' | 'melee' | 'equipment', string>
  /**
   * LA CAPTURE D'IMAGE (2026-08-26) : un bouton en icône dans la barre de lecture, qui
   * télécharge la scène courante en PNG. Le libellé dit le GESTE, pas la technique — « PNG »,
   * « export » ou « canvas » ne veulent rien dire pour qui regarde un match.
   *
   * PAS D'INFOBULLE SÉPARÉE : ce que la commande fait tient dans son nom, et une phrase
   * d'explication sous un bouton d'une évidence pareille serait du bruit. Le
   * bouton d'enregistrement, lui, en a une — parce que son comportement, LUI, surprend.
   */
  captureImage: string
  /**
   * L'ENREGISTREMENT VIDÉO (2026-08-26) : un bouton à état, comme lecture/pause — le nom
   * accessible dit ce que le CLIC va faire, pas où l'on en est.
   */
  recordVideo: string
  stopRecording: string
  /**
   * L'INFOBULLE DU BOUTON, et elle porte deux faits qui SURPRENNENT (décisions 3 et 4) :
   *
   *  1. on filme l'écran tel qu'il défile — changer de vitesse ou déplacer le curseur
   *     pendant l'enregistrement SE VOIT dans le fichier ;
   *  2. mettre en pause, ou laisser le film finir, arrête l'enregistrement ET télécharge.
   *
   * Sans cette phrase, le second point se découvre en perdant un clip qu'on croyait encore
   * en cours. Le nom du bouton, lui, reste dans `recordVideo`/`stopRecording` : cette
   * infobulle explique le COMPORTEMENT, elle ne double pas le libellé (même partage que
   * `sound` / `soundHint`).
   */
  recordHint: string
  /**
   * LES PASTILLES DE SORTIE (planche 2a, 2026-08-28) : les trois commandes portent désormais
   * un TEXTE COURT à côté de leur icône. Il ne remplace pas le nom accessible — `captureImage`,
   * `recordVideo` et `stopRecording` restent en aria-label, et ce sont eux qu'un lecteur
   * d'écran annonce. Ce mot-ci est ce que l'ŒIL lit sans survoler : trois icônes muettes côte
   * à côte se ressemblent toutes, un mot les départage d'un coup.
   */
  /**
   * LE BOUTON « VUE » et son panneau (plan « maquettes du rejeu », lot 3) : ils remplacent le
   * tiroir de réglages. Bouton et panneau partagent le même intitulé — ouvrir dit ce qu'on va
   * trouver derrière : les préréglages de calques, puis les calques, les effets, la chaleur, la
   * couleur des points et le son.
   */
  viewClose: string
  /**
   * LE MODE PLEIN ÉCRAN (bouton de la barre de lecture : le plein écran du système ; la touche F ouvre le Cinéma) : un bouton à état, comme
   * lecture/pause — le nom accessible dit ce que le CLIC va faire. L'infobulle y ajoute le
   * raccourci entre parenthèses, comme les autres commandes de la barre.
   */
  fullscreenEnter: string
  fullscreenExit: string
  /**
   * LA LECTURE : la seule section du tiroir qui parle du LECTEUR et non de ce qu'il montre
   * (demande utilisateur du 2026-08-29, point 22 — « lecture automatique dans les réglages,
   * avec persistance du choix »).
   *
   * L'INFOBULLE PORTE LA RÉSERVE, et elle n'est pas décorative : ce réglage ne commande pas le
   * rejeu ouvert, il décide de son état de DÉPART. Sans cette phrase, on l'essaierait comme un
   * bouton « Lecture » et on conclurait qu'il ne marche pas.
   */
  autoPlay: string
  autoPlayHint: string
}
