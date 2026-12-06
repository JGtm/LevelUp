/**
 * vehiclesPaintTypes.ts — LES TYPES DU CALQUE DES VÉHICULES : l'instant (`VehicleTime`), la taille d'une famille
 * (`VehicleSpriteSize`) et ce que le calque emprunte au thème, au document et aux vignettes (`VehicleStyle`). Extraits de
 * `vehiclesPaint.ts` (seuil de taille, CLAUDE.md n°5) ; `vehiclesPaint.ts` les réexporte.
 */
import type { QuarterTurns } from '@/lib/replay/orientation'

import type { FocusFilter } from '../model/focusFilter'
import type { FxInk } from './fxInk'
import type { OccupantLabel } from './occupantTitles'

/** Ce que le calque a besoin de savoir de l'instant courant. */
export interface VehicleTime {
  frame: number
  /** Densité de pixels : toutes les tailles d'écran de ce tracé la suivent. */
  k: number
  /**
   * Durée RÉELLE d'une frame, en ms de match (`frameToMs(1, doc)`, même source que
   * `RestWindow.frameMs` des grenades) — l'explosion de destruction a une timeline en TEMPS, pas
   * en frames, EXACTEMENT le même besoin que `explosionFx`/`grenadeRestLayer`. Un artefact sans
   * échelle temporelle reçoit déjà le repli de `frameToMs` en amont ; ce champ ne le redevine pas.
   */
  frameMs: number
  /**
   * Durée d'une image pour convertir une DURÉE en images (maintien de visée, interpolation de cap) : le pas du
   * document, sinon le pas historique. Absent = `frameMs`.
   */
  durationFrameMs?: number
  /**
   * La rotation de la carte (quarts de tour horaires) : le sprite, le cône et le montage des
   * armes suivent le terrain. Posée par `drawVehiclesLayer` d'après le cadrage (`view.orient`),
   * jamais par l'appelant : une seule source. Absent = 0.
   */
  turns?: QuarterTurns
}

/**
 * Dimensions natives + échelle manifeste d'UNE famille — indépendant de la teinte.
 *
 * `naturalWidthPx` a rejoint `naturalHeightPx` le 2026-09-03 : ce calque n'en avait besoin que
 * pour la longueur (l'axe de mise à l'échelle), mais `vehicleWeaponMounts.vehicleShotPlacement`
 * a besoin des DEUX pour placer une ancre latérale (`ax`) dans le repère du sprite — même
 * source, zéro requête de plus. Boîte du véhicule, bordure exclue (`vehicleBodyPx`, 2026-09-16).
 */
export interface VehicleSpriteSize {
  naturalWidthPx: number
  naturalHeightPx: number
  mmPerPx: number
}

/** Ce que le calque emprunte au thème, au document et aux vignettes déjà cuites. */
export interface VehicleStyle {
  /** Encre du « aucun occupant connu » (token sémantique, résolu par l'appelant). */
  neutralInk: string
  /**
   * Encre d'un ÉLÉMENT DE CARTE non jouable (nature `map_element`) : le gris « aucun camp »
   * (token `zone-neutral`, résolu par l'appelant). La règle qui l'attribue est
   * `vehiclePaintColor` (model/vehiclesLayer.ts).
   */
  mapElementInk: string
  /** Encre du CONTOUR des noms — même contrat que `replayMarkers`/`replayLabels`. */
  labelStroke: string
  /** Calque des NOMS (bouton « Noms » partagé avec les pions, décision de cadrage). */
  showNames: boolean
  /**
   * Calque de la VISÉE (bouton « Visée », le MÊME que celui des pions) : le cône du conducteur
   * le suit. Un utilisateur qui éteint les cônes les éteint partout — un cône de véhicule qui
   * survivrait à ce geste serait un calque sans interrupteur.
   */
  showAim: boolean
  /**
   * Vignette DÉJÀ TEINTE (family × couleur résolue), ou `null` — l'image source ou sa teinte
   * n'ont pas encore fini de charger : RIEN NE LA REMPLACE, elle apparaît après coup (même
   * contrat que les vignettes de socle, `useReplayWeaponPads`).
   */
  spriteOf: (family: string, color: string) => CanvasImageSource | null
  /** Dimensions natives + mm/px du manifeste pour une famille, ou `null` si pas encore chargées. */
  sizeOf: (family: string) => VehicleSpriteSize | null
  /**
   * NATURE d'une famille telle que le document la publie (`vehicleLabels[famille].kind`) —
   * `undefined` pour un véhicule, le cas général. C'est ce qui permet au calque de dessiner un
   * ÉLÉMENT DE CARTE avec son pictogramme dédié plutôt qu'avec le losange neutre d'un châssis
   * non résolu (lot 1.9.9). Le calque ne décide JAMAIS seul qu'une famille n'est pas un
   * véhicule : c'est le serveur qui le dit, depuis le manifeste du titre.
   */
  kindOf: (family: string) => string | undefined
  /**
   * LIBELLÉ d'une famille dans la langue du lecteur, ou `null` (le cas général : un nom propre
   * du jeu ne se traduit pas, et la clé EST le nom). RÉSOLU PAR L'APPELANT depuis ce que le
   * DOCUMENT publie (`vehicleLabels[famille].en`/`.fr`) — ce calque ne connaît aucune langue,
   * même règle que `offscreenLabelOf`.
   *
   * IL NE SERT QU'AUX POSTES DE TIR JOUABLES VIDES (tourelle fixe), et seulement quand le calque
   * des NOMS est allumé : sa ligne de nom est libre, et l'écrire répond à « c'est quoi, ce
   * pictogramme ». Un élément de carte NON JOUABLE (`map_element`) ne porte jamais de libellé, et
   * un véhicule garde ses noms d'occupants — on ne lui écrit jamais « Warthog » à la place de
   * qui le conduit.
   */
  labelOfFamily: (family: string) => string | null
  colorOfSlot: (slot: number, frame: number) => string | null
  /**
   * Couleur d'équipe d'un joueur PAR XUID — la SOURCE PRIORITAIRE de la teinte d'un occupant,
   * pour la raison EXACTE de `nameOfXuid` ci-dessous et sur les mêmes films : pendant l'épisode
   * le bipède ne réplique plus, le pont `colorOfSlot` est donc muet là où le document, lui,
   * nomme l'occupant (`VehicleRide.xuid`). Le contrat serveur promettait déjà cette couleur
   * (`document_vehicles.go` : « c'est lui qui donne sa couleur au véhicule ») ; la jointure par
   * slot ne la tenait pas. Le pont reste le repli.
   */
  colorOfXuid: (xuid: string) => string | null
  nameOfSlot: (slot: number, frame: number) => string | null
  /**
   * Nom d'un joueur PAR XUID — la SOURCE PRIORITAIRE de l'étiquette d'un occupant.
   *
   * POURQUOI IL FALLAIT L'AJOUTER (diagnostic du 2026-09-02, sur le film que l'utilisateur a
   * réellement visionné). L'étiquette ne se résolvait que par le PONT SLOT->JOUEUR
   * (`nameOfSlot` -> `ownerAtFrame`), c'est-à-dire par la vie de BIPÈDE qui occupe le slot à
   * l'image. Or `rosterLogic.buildPlayers` écarte toute trace SANS xuid (`if (!track.xuid)
   * continue`) : quand le film n'a pas joint le bipède à un joueur, le pont ne rend rien — et
   * le nom disparaissait alors même que le DOCUMENT nomme l'occupant lui-même
   * (`VehicleRide.xuid`, posé côté serveur). On lit donc d'abord ce que le document affirme, et
   * le pont ne sert plus que de repli.
   */
  nameOfXuid: (xuid: string) => string | null
  /**
   * BORNAGE HORS CADRE (plan escouade hors cadre, lot 4.4, 2026-09-10) : le texte de la flèche
   * hors fenêtre pour UN SEUL occupant identifié — nom ET distance jusqu'à sa position réelle.
   * MÊME contrat que `MarkerStyle.offscreenLabelOf` (replayMarkers.ts, joueur à pied) :
   * RÉSOLU PAR L'APPELANT (`REPLAY_TEXT[locale].offscreenMarkerFmt`), ce calque ne connaît
   * aucune langue.
   */
  offscreenLabelOf: (name: string, meters: number) => string
  /**
   * MÊME BORNAGE, PLUSIEURS OCCUPANTS SANS CONDUCTEUR NOMMÉ (décision du lot, cf. l'en-tête de
   * `drawVehicleOffscreenSignal`) : « N joueurs · distance » — repli quand aucun nom ne peut
   * porter seul l'étiquette d'un véhicule à plusieurs occupants.
   */
  offscreenGroupLabelOf: (count: number, meters: number) => string
  /**
   * Teintes de nature des effets (fxInk.ts, MÊME source que les tirs/grenades) : l'explosion de
   * destruction (demande utilisateur, cf. `drawVehicleDestructionFx`) y puise sa couleur PLASMA
   * (Covenant/Bannis) ou NORMALE (UNSC/humains) — jamais la couleur d'équipe de l'occupant, la
   * déflagration dit ce qui explose, pas qui le conduisait (même doctrine que `fxInk.ts`).
   */
  explosionInk: FxInk
  /** Sous « mouvement réduit », l'explosion de destruction ne se joue pas (même contrat que
   *  `explosionFx.ExplosionShape.reduced` et `GrenadeRestStyle.reducedMotion`). */
  reducedMotion: boolean
  /**
   * SEUL ET MASQUER (panneau de joueur) : le véhicule, ses occupants nommés et son explosion de destruction.
   * Un véhicule vide n'est à personne et se dessine toujours. Absent = tout se dessine.
   */
  shown?: Pick<FocusFilter, 'vehicleAt' | 'occupant' | 'vehicleDestruction'>
  antagonists?: OccupantLabel['antagonists'] // titres d'antagoniste devant le nom d'un occupant (`occupantTitles.ts`) ; absent = aucun
}
