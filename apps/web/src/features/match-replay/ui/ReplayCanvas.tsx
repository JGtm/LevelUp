/**
 * ReplayCanvas — rejeu 2D animé (vue du dessus) des trajectoires joueurs décodées du film.
 * Rendu canvas (animation fluide) ; toute la logique est pure dans replayLogic.ts et le
 * dessin dans replayDraw.ts (anti-pattern « logique dans le composant »).
 *
 * Trois traits du document sont exploités ici :
 * - frameIntervalMs : la vitesse « 1× » suit le TEMPS RÉEL du match (avant : 60 frames/s
 *   sur un axe qui n'était qu'un index de record → rejeu très court et figé) ;
 * - geometry : fond de carte (props Forge) dessiné SOUS les trajectoires ;
 * - bounds.minZ/maxZ + points[].z : indication d'étage (opacité du décor, anneaux du marqueur).
 *
 * Couleurs = tokens sémantiques résolus en valeurs concrètes (getSeriesColors/resolveToken),
 * re-résolus au changement de thème/palette via useColorPaletteVersion (règle color-tokens).
 *
 * LES JOUEURS PORTENT LA COULEUR DE LEUR ÉQUIPE, celle que l'utilisateur a choisie dans les
 * réglages d'accessibilité (`team-ally` / `team-enemy`) — décision D1 du plan d'habillage,
 * amendée par l'utilisateur le 2026-08-16. Elle est attribuée AU JOUEUR : jusque-là, une
 * couleur de série était indexée sur la TRACE, c'est-à-dire sur la VIE (99 traces pour 8
 * joueurs sur le film témoin), et un joueur changeait donc de teinte à chaque réapparition.
 * Les tokens de série ne servent plus qu'aux ZONES NOMMÉES, qui sont des lieux, pas des gens.
 */
import { useCallback, useEffect, useMemo, useRef, useState, type ReactNode } from 'react'

import { useColorPaletteVersion } from '@/lib/accessibility/useColorPaletteVersion'
import type { Antagonists } from '@/lib/antagonists/antagonists'
import type { HighlightMoment, MatchScoreboardRow } from '@/lib/api/types'

import { buildFilmAllegiance, type FilmAllegiance } from '@/lib/replay/filmAllegiance'
import { meXUIDOf } from '@/features/match-view/xuidMeta'
import { useReliefInks } from '@/lib/replay/useReliefInks'

import type { CalloutZoneReady } from '@/lib/replay/calloutsPaint'

import { ReplayHeatmapLegend } from './ReplayHeatmapLegend'
import { canvasWidthOf, legendCornerOf } from '../model/planLayout'
import type { PlaybackStore } from '../model/playbackStore'
import { useReplayTransportCommands, type ReplayCommandsRender } from './replayTransportCommands'
import { barPlacement } from '../model/transportBarLogic'
import { useTeamCascades } from '../hooks/useTeamCascades'
import { normalizeMapObjectives } from '../layers/objectivesLayer'
import { useReplayAbilityFx } from '../layers/useReplayAbilityFx'
import { Replay3dStage } from '../scene3d/Replay3dStage'
import { useReplay3dLayer } from '../scene3d/useReplay3dLayer'
import { useVue3dBackground } from '../scene3d/useVue3dBackground'
import { useScene3dAction } from '../scene3d/useScene3dAction'
import { ReplayCanvasBlock } from './ReplayCanvasBlock'
import { ReplayCanvasTips } from './ReplayCanvasTips'
import { useReplayPlacements } from '../layers/useReplayPlacements'
import { EMPTY_FEED, EMPTY_MEDIA, EMPTY_MOMENTS, EMPTY_PLAYERS, EMPTY_ZONES, MINIMAP_CLASS, minimapStyle, NO_VIEWPOINT_SELECT } from '../layers/replayCanvasConfig'
import { useDistinctPlayerColors, useZoneSeriesColors } from '../layers/useSeriesColors'
import { useReplayObjectiveObjects } from '../layers/useReplayObjectiveObjects'
import { useReplayVipCrown } from '../layers/useReplayVipCrown'
import { useReplayBombCarrier } from '../layers/useReplayBombCarrier'
import { useReplaySkullCarrier } from '../layers/useReplaySkullCarrier'
import { useReplayBombBlast } from '../layers/useReplayBombBlast'
import { useReplayGrenadeRest } from '../layers/useReplayGrenadeRest'
import { useReplayFlagCarries } from '../layers/useReplayFlagCarries'
import { useZoneStates } from '../layers/useZoneStates'
import { useReplayWeaponPads } from '../layers/useReplayWeaponPads'
import { useReplayKillFocus } from '../layers/useReplayKillFocus'
import { useReplayAntagonistMarks } from '../layers/useReplayAntagonistMarks'
import { useReplayLives } from '../layers/useReplayLives'
import { useReplayChatter } from '../layers/useReplayChatter'
import { useChatterVoices } from '../hooks/useChatterVoices'
import { useReplayRespawnForecast } from '../layers/useReplayRespawnForecast'
import { useReplayGroundWeapons } from '../layers/useReplayGroundWeapons'
import { useReplayVehicles } from '../layers/useReplayVehicles'
import { REPLAY_TEXT, type ReplayLocale } from '../i18n/i18n'
import type { EndMatchSoundSpec } from '../sound/endMatchSound'
import { killsOfFeed, type ReplayFeedEntry } from '../model/killFeedLogic'
import type { ReplayMediaItem } from '../model/replayTimelineTracksLogic'
import { useReplayFx } from '../layers/useReplayFx'
import { NO_MARKS, type PlayerMarkKind } from '../../../lib/replay/playerMarks'
import type { ReplayPlayer } from '../../../lib/replay/rosterLogic'
import { useReplayViewMenu } from '../settings/useReplayViewMenu'
import { filmLayerAvailability } from '../settings/filmLayerAvailability'
import { useReplayHighlights } from '../hooks/useReplayHighlights'
import { useReplayTimeline } from '../hooks/useReplayTimeline'
import { useSlotIdentity } from '../layers/useSlotIdentity'
import { ReplayViewMenu } from '../settings/ReplayViewMenu'
import { useReplayHeatmap } from '../layers/useReplayHeatmap'
import { useReplayInks } from '../layers/useReplayInks'
import { hoverHandlers } from '../layers/hoverLayers'
import type { ExportOutcome } from '../export/exportOverlayPanels'
import { isCaptureBusy } from '../export/captureBusy'
import { useReplayCapture } from '../export/useReplayCapture'
import { useReplayClock } from '../hooks/useReplayClock'
import { useReplayPlayback } from '../hooks/useReplayPlayback'
import { useReplayStaticLayers } from '../layers/useReplayStaticLayers'
import { useSceneLayers } from '../layers/useSceneLayers'
import { useReplaySettings } from '../settings/useReplaySettings'
import { useReplayOrientation } from '../settings/useReplayOrientation'
import { useReplaySound } from '../sound/useReplaySound'
import { usePlanClipMask } from '../layers/usePlanClipMask'
import type { ReplayDocumentReady } from '../../../lib/replay/replayNormalize'
import type { ReplayWindowBounds } from '../model/replayWindow'
import { paintReplayFrame, type ReplaySceneInputs } from '../layers/replayRenderer'
import { useReplayTiming } from '../hooks/useReplayTiming'
import { useReplayRelief } from '../hooks/useReplayRelief'
import { useReplayView, type ReplayMapBackgroundLayer } from '../hooks/useReplayView'
import { FOLD_MS } from '../hooks/useFoldPresence'
import { useReplayViewport } from '../hooks/useReplayViewport'
import type { ReplayFullscreen } from '../hooks/useReplayFullscreen'
import type { ReplayFrameControl } from '../hooks/useReplayFrame'
import { useReplayWheelZoom } from '../hooks/useReplayWheelZoom'
import { useMinimapFraming } from '../hooks/useMinimapFraming'
import { fitStageBox } from '../model/stageBox'
import { overlaysOfView } from '../model/viewOverlays'
import { useReplayDrag } from '../hooks/useReplayDrag'
import { useReducedMotion } from '../hooks/useReducedMotion'
import { useReplayPlayerFocus } from '../hooks/useReplayPlayerFocus'
import { NO_CAMERA_FOLLOW, type CameraFollow } from '../model/cameraMenu'
import type { HiddenPlayers, PlayerFocus } from '../model/playerPanelLogic'

interface ReplayCanvasProps {
  doc: ReplayDocumentReady
  locale: ReplayLocale
  /**
   * CE QUI SE POSE SUR LA CARTE, et rien d'autre (2026-09-08) : l'écran de fin, le message
   * inter-manche, le compte à rebours de la bombe.
   *
   * Ce composant les rend DANS le conteneur de la toile, dont les bornes sont celles du terrain.
   * La page les montait en frères de lui, où leur `inset-0` couvrait la bannière de score, la
   * carte ET la barre de lecture — 106 px de décalage mesurés sur l'écran de fin.
   */
  mapOverlays?: ReactNode
  /**
   * LA FENÊTRE DE GAMEPLAY, calculée UNE fois par la page (`replayWindow.ts`) : elle borne la
   * lecture et la frise, et recale l'horloge affichée. `null` = pas de cadrage établi (artefact
   * sans origine, en-tête sans durée jouable) : le film se lit entier, comme avant.
   */
  playWindow: ReplayWindowBounds | null
  /**
   * LE MAGASIN DE LECTURE (`model/playbackStore`) : le canvas y ECRIT la position, tout le
   * reste de la page l'y LIT. C'est la seule representation de « quelle image on regarde ».
   */
  playbackStore: PlaybackStore
  /**
   * OUVRIR LE REJEU À UNE FRAME PRÉCISE (lot M1b, 2026-09-08) : posé par la route depuis un
   * lien tactique déjà converti (`resolveTacticalOpenAtFrame`, jamais ici —
   * ce composant ne fait QUE positionner). Appliqué UNE SEULE FOIS au chargement, borné à la
   * fenêtre de gameplay comme tout autre saut (cf. `useReplayPlayback`). `null`/`undefined` =
   * comportement d'avant ce lot (cadrage au coup d'envoi, `playWindow.leadInFrame`).
   */
  openAtFrame?: number | null
  /**
   * Fond de carte figé. Absent = pas d'image CALÉE pour cette carte, et le rejeu retombe sur
   * le sol reconstruit. C'est une LACUNE, pas un mode : `map_structure` ne contient que DEUX
   * fichiers, et 129 vues du dessus dessinées dorment dans `static/maps` sans le calage qui
   * les rendrait utilisables ici. (Il a longtemps dit « seules 21 en ont » : il y en a 106.)
   */
  background?: ReplayMapBackgroundLayer | null
  /**
   * L'identité de la carte (`header.map_id`) : la clé sous laquelle l'orientation choisie est
   * retenue (`useReplayOrientation`). Absente = pas de commande d'orientation.
   */
  mapId?: string | null
  /**
   * LA PORTÉE DU RADAR du mode joué, en mètres (`header.radar_range_m`) : la mini-carte du rejeu 3D ne montre que
   * cette portée autour du joueur que la scène suit. Absente = inconnue : la mini-carte montre la carte entière.
   */
  radarRangeM?: number | null
  /**
   * Zones nommées de la carte (callouts officiels), déjà normalisées par la route —
   * la même liste nomme la zone du tueur dans le fil des éliminations. Vide = la carte n'en a pas (cas
   * Forge, par construction) : pas de calque, pas de bouton.
   */
  callouts?: CalloutZoneReady[]
  /**
   * Le scoreboard du match : il donne aux vies du film le NOM de leur propriétaire (jointure
   * par xuid, et par nom pour un bot — cf. `buildPlayers`). Ni l'équipe ni l'encre n'en
   * viennent : elles se lisent dans le film (`allegiance`). Absent = aucun nom de feuille, la
   * carte reste lisible — jamais une erreur.
   */
  scoreboard?: MatchScoreboardRow[]
  /**
   * ALLIÉ OU ADVERSE, LU DANS LE FILM et vu du point de vue (`model.allegiance`) : la seule
   * source d'allégeance du canvas — pions, calques d'objectif, piste sonore, frise, export.
   * REQUISE, comme le point de vue qu'elle porte.
   */
  allegiance: FilmAllegiance
  /** Marques d'identité par xuid (« moi », « ami ») : elles décident de la FORME du point. */
  marks?: ReadonlyMap<string, PlayerMarkKind>
  /**
   * PAR LES YEUX DE QUI (2026-09-06, plan « frise, point de vue ») : le joueur dont le camp
   * fait référence. La page le résout une fois (`model.viewpoint`) et le canvas le RELAIE,
   * sans jamais le redécouvrir — à la frise et à l'export (décision 12) ; les calques d'objectif
   * et la piste sonore (décision 11) le reçoivent par l'allégeance, qui le porte. `null` : la
   * ligne « moi » du tableau de score, c'est-à-dire le comportement d'origine.
   *
   * OBLIGATOIRE DEPUIS LE 2026-09-07 (revue ronde 2), `null` compris — et c'est le maillon qui
   * manquait. Les six relais INTERNES du canvas étaient devenus requis la veille (revue F4),
   * mais la PORTE D'ENTRÉE de la chaîne restait optionnelle : retirer `viewpoint={viewpoint.xuid}`
   * de `replay.tsx` compilait, et laissait toute la suite verte, pendant que la carte, la frise,
   * les calques et le clip repartaient tous ensemble sur le joueur de la page. Un maillon requis
   * derrière une porte facultative ne garde rien.
   */
  viewpoint: string | null
  /**
   * LE PLEIN ÉCRAN DU SYSTÈME, tenu par la page : le canvas n'en relaie que la commande, au bouton
   * de la barre de lecture.
   */
  fullscreen: ReplayFullscreen
  /** Le cadre et ses gestes : la toile câble la touche F (Cinéma) et remet le tout à sa barre. */
  frameControl: ReplayFrameControl
  /**
   * LE ROSTER JOINT DU MATCH (`model.players`) et le geste qui pose le point de vue : les deux
   * ne servent qu'au MENU de la frise (2026-09-07, lot L3). Ils traversent le canvas comme le
   * fil et les médias — assemblés une fois par la page, jamais reconstruits ici. Roster vide et
   * geste absent = un menu sans option, ce qui est exactement l'état d'une page sans vue match.
   */
  players?: readonly ReplayPlayer[]
  onSelectViewpoint?: (xuid: string | null) => void
  /**
   * LE FIL ALIGNÉ ET LES MÉDIAS, assemblés une fois par la page (`buildFeedEntries`,
   * `buildReplayMedia`) : un second recalage ici divergerait de ce qu'on lit à côté.
   */
  feedEntries?: readonly ReplayFeedEntry[]
  media?: readonly ReplayMediaItem[]
  /**
   * LES TEMPS FORTS DU MATCH, lus une fois par la page (`lib/highlights`) : un repère par moment sur la frise des deux
   * barres ; un clic saute au début du moment et fait suivre son joueur par la caméra. Absents ou vides = pas de repère.
   */
  highlightMoments?: readonly HighlightMoment[]
  /** La règle déclarée de la piste Score (`header.score_timeline_kind`) : `hidden` = pas de piste, `undefined` = en-tête en chargement. */
  scoreTimelineKind?: string
  /**
   * LA FIN DE PARTIE SONORE (lot C) : l'issue du joueur de la page et la langue, lues UNE fois
   * par la page — la même lecture que l'écran de fin (`endMatchSound.ts`). Le canvas ne fait
   * que la relayer au lecteur, qui préchargera les prises et les jouera quand la lecture
   * atteindra la borne de fin. Absente = aucune conclusion sonore, le reste est inchangé.
   */
  endMatch?: EndMatchSoundSpec | null
  /**
   * LE VERDICT DU MATCH, pour l'EXPORT seul : c'est lui qui permet de peindre l'ecran de fin
   * DANS la toile, la ou l'ecran affiche (`ReplayVictoryOverlay`) est du DOM qu'aucun encodeur
   * ne voit. Absent = clip sans ecran de fin, exactement comme une page sans libelle d'issue.
   */
  outcome?: ExportOutcome | null
  /** LES ANTAGONISTES DU POINT DE VUE (`ReplayAntagonists.forViewpoint`) : icône et compte devant le nom de la némésis et du souffre-douleur ; absent = aucun titre. */
  antagonists?: Antagonists
  /** LA FICHE OUVERTE (anneau du pion, « Suivre le joueur ouvert » du relief) et LES JOUEURS MASQUÉS, qui filtrent le dessin (cf. `useReplayPlayerFocus`) ; absents = rien n'est filtré. */
  playerFocus?: PlayerFocus | null
  hiddenPlayers?: HiddenPlayers | null
  /** LA CAMÉRA : le joueur que la carte suit, fiche ouverte ou non, et le geste « Suivre » du menu de la barre ; absent = personne. */
  cameraFollow?: CameraFollow
  /** Un geste MANUEL de zoom ou de déplacement a eu lieu : la page éteint Suivre. */
  onFollowStop?: () => void
  /** Le match affiché : il désigne la probabilité de réapparition à charger. Absents = pas de calque. */
  playerSlug?: string
  matchId?: string
  /** LA BARRE DE LECTURE, fournie par le cadre : rendue sous le bloc au Standard (dans la colonne que mesure `useReplayViewport`), sur le bas du plan au Cinéma. */
  transport: ReplayCommandsRender
  /** CE QUI SE POSE DANS LE BLOC, après la légende (commande de zoom, commutateur de vue) ; absent = rien. */
  blockOverlays?: ReplayCommandsRender
  /** CE QUI SE POSE DANS LA BOÎTE DU PLAN (la toile en 2D, la scène en 3D), au-dessus de la carte : le fil des éliminations ; absent = rien. */
  stageOverlays?: ReplayCommandsRender
  /** Le cadre peut poser le fil des éliminations dans `stageOverlays` : l'option « Fil des éliminations » de la vue existe. */
  planFeed?: boolean
}

export function ReplayCanvas({
  doc, locale, playWindow, playbackStore, openAtFrame, background, mapId, radarRangeM, callouts, scoreboard, marks,
  allegiance, viewpoint, fullscreen, frameControl, endMatch, outcome, feedEntries = EMPTY_FEED, media = EMPTY_MEDIA, highlightMoments = EMPTY_MOMENTS, scoreTimelineKind,
  players = EMPTY_PLAYERS, onSelectViewpoint = NO_VIEWPOINT_SELECT, mapOverlays = null, playerFocus = null, hiddenPlayers = null, cameraFollow = NO_CAMERA_FOLLOW, onFollowStop,
  playerSlug, matchId, transport, blockOverlays, stageOverlays, planFeed = false, antagonists,
}: ReplayCanvasProps) {
  // LE POINT DE VUE N'A PLUS DE DÉFAUT (2026-09-07, revue ronde 2) : il est REQUIS à l'entrée,
  // `null` compris, et ses destinataires (son, zones, drapeaux, déflagration — par l'allégeance
  // qui le porte —, frise, export) le reçoivent en paramètre obligatoire (revue F4). La chaîne est
  // donc requise de bout en bout — un maillon oublié, à l'entrée comme au milieu, est une erreur
  // de compilation, là où il laissait silencieusement ces surfaces sur le camp du joueur de la
  // page pendant que la carte suivait le joueur choisi. Un `= null` ici rouvrait la porte.
  // LES KILLS VIENNENT DU FIL, DÉJÀ RECALÉS (2026-09-05, J2) : la carte et la piste sonore
  // lisaient les kills BRUTS et rejouaient chacune `alignFeed` — quatre exécutions du même
  // recalage par chargement, et deux chemins qui divergeraient le jour où le canvas ne
  // recevrait plus exactement les mêmes kills que le fil. Ils partagent désormais sa sortie.
  const feedKills = useMemo(() => killsOfFeed(feedEntries), [feedEntries])
  const canvasRef = useRef<HTMLCanvasElement>(null)
  const containerRef = useRef<HTMLDivElement>(null)
  // LA BOÎTE DONT ON RÈGLE LA HAUTEUR (la toile en 2D, la scène en 3D) : le viewport en déduit le chrome. Jamais la toile
  // elle-même, qui devient la mini-carte, sortie du flux, quand la scène est à l'écran.
  const boxRef = useRef<HTMLDivElement>(null)
  // LA CELLULE DE DESSIN : la boucle l'avance a la cadence de l'ecran et les calques
  // survolables la lisent sans rendu. C'est la SOURCE de la position ; ce que la page qui
  // entoure le canvas en voit passe par `playbackStore.publish` (cf. model/playbackStore).
  const frameRef = useRef(0)
  // L'HORLOGE AFFICHÉE et la publication bridée vivent dans useReplayClock (dixième extraction).
  const { clockRef, tick: clockTick } = useReplayClock({ doc, playWindow, publish: playbackStore.publish })

  // CE QUE L'ÉCRAN OFFRE (useReplayViewport) ; ce que la carte en retient, c'est useReplayView.
  const { width, freeHeight, refitting } = useReplayViewport(containerRef, boxRef)
  // L'OBJET DE RÉGLAGES RESTE ENTIER (2026-08-28) : le panneau de la vue en consomme la quasi-totalité ;
  // le dessin ne lit que les valeurs — d'où cette destructuration-là (cf. useReplayViewMenu).
  const settings = useReplaySettings()
  const planFeedShown = planFeed && settings.showPlanFeed
  // LE CHOIX D'ORIENTATION, retenu par carte (null = Auto) : le cadrage le résout, le panneau de la vue le commande.
  const orientation = useReplayOrientation(mapId)
  const {
    showAim, showZones, showTrail, showHeatmap, heatmapMode, heatmapSpan,
    showShotFx, showKillFx, showPlacements, showDroppedPlacements,
    showWeaponPads, showGroundWeapons, showGroundWeaponsSpecialOnly, showGroundWeaponsStarting, showModeObjectives, showFlagCarries, showVipCrown, showSkullCarrier, showBombCarrier, showVehicles, backgroundStyle, speed: multiplier,
    markerColors,
  } = settings
  // SON : coupé par défaut, câblage dans le hook (replaySound.ts, lecture replayAudio.ts, camps
  // objectiveSound.ts, fin endMatch, « manche terminée » locale-aware — la `locale` ne sert qu'à lui).
  // LES VOIX DES RÉPLIQUES entrent dans la piste : mêmes filtres et même masquage que leurs bulles (cf. useChatterVoices).
  const chatterVoices = useChatterVoices(doc, locale, hiddenPlayers)
  const sound = useReplaySound(doc, feedKills, multiplier, {
    allegiance, endMatch: endMatch ?? null, locale, chatterVoices,
  })

  const paletteVersion = useColorPaletteVersion()
  // TOUTES LES ENCRES DU REJEU, résolues une fois par palette — voir l'en-tête d'useReplayInks.
  const inks = useReplayInks(paletteVersion)
  const {
    teamColorOf, geometry: geometryColor, shot: shotColor, grenade: grenadeColor, neutral: neutralInk, pad: padInk,
    floor: floorStyle, fx: fxInk, grapple: grappleInk, labelStroke, scrim, self: selfInk, markerOutline, wall: wallInk, rift: riftInk, shroud: shroudInk, mark: markInk,
    zone: zoneInk, onScrim, bubble: bubbleInk,
  } = inks
  // Les deux encres du fond Relief (teinte de base, liseré), les mêmes que celles de la Tactique et d'« Occupation du terrain ».
  const reliefInk = useReliefInks()
  // COULEURS DISTINCTES PAR JOUEUR (option du panneau de la vue, 2026-08-24) : une série stable par joueur
  // à la place de la couleur d'équipe — le camp reste dit par les fiches, le fil et le bandeau.
  const distinctColors = useDistinctPlayerColors(markerColors === 'player' ? doc.roster.length : null, paletteVersion)
  // Identité PAR SLOT ET PAR IMAGE : strict pour marqueurs/vies, `OrLast` pour la frontière — cf. useSlotIdentity.
  const { colorOfSlot, colorOfSlotOrLast, colorOfXuid, markOfSlot, nameOfSlot, ownerKeyOfSlot, nameOfXuid, campOfSlot, seatedAtSlot, seatedOfXuid } = useSlotIdentity({
    doc,
    players,
    allegiance,
    marks,
    teamColorOf,
    neutral: floorStyle.edge,
    distinctColors,
  })

  // PRÉFÉRENCE DE MOUVEMENT RÉDUIT : un canvas dessiné en JS n'est atteint par aucune règle CSS.
  const reducedMotion = useReducedMotion()

  // LA VUE 3D EN AMONT DU CADRAGE (D-8, D-34) : la toile se cadre autrement quand elle est la mini-carte (joueur suivi,
  // portée de son radar), donc la couche 3D se décide AVANT `useReplayView`. Ses entrées — durées, effets du film,
  // identités — ne dépendent d'aucun cadrage.
  // Les OBJECTIFS STATIQUES du mode arrivent AVEC le document (`mapObjectives`, servi à
  // la requête) : normalisés une fois, comme les callouts. Absents = pas de calque.
  const mapObjectives = useMemo(() => normalizeMapObjectives(doc.mapObjectives), [doc.mapObjectives])
  // Traînée, cône, croix de mort, apparition, rémanences et fins de vol : toutes les durées
  // du rejeu, converties une fois pour ce document (useReplayTiming).
  const { baseFps, timing, eventHoldFrames, shotHoldFrames, restWindow } = useReplayTiming(doc)
  // LES EFFETS PRÉCALCULÉS DU FILM (tirs, « ! » du tireur, morts, fins de vol, pulses
  // d'objectif) : cinq listes en coordonnées monde, cuites une fois pour ce document. Elles
  // vivent dans `useReplayFx` — onzième extraction imposée par le cliquet de taille. LE
  // GRAPPIN N'Y EST PLUS depuis le 2026-09-03 : il a rejoint le dash du propulseur juste
  // au-dessous, où les deux gestes de capacité sont bâtis ET peints ensemble.
  const { shotFx, fireMarks, killFx, grenadeRestFx, objectivePulses } =
    useReplayFx(doc, feedKills, timing.aimHold, mapObjectives, { seatedAtSlot, seatedOfXuid })
  // LA VUE 3D, À LA PLACE DE LA TOILE (D-8) : la page lui donne ce que la 2D a déjà calculé (même action, mêmes
  // joueurs masqués, même horloge) ; la toile 2D devient sa mini-carte quand la scène est à l'écran (D-34).
  const pageAllegiance = useMemo(() => buildFilmAllegiance(players, meXUIDOf(scoreboard ?? [])), [players, scoreboard])
  const sceneAction = useScene3dAction({
    shotFx, kills: feedKills, mapObjectives, allegiance, pageAllegiance, inks, baseFps,
    shotHoldFrames, deathHoldFrames: timing.death, colorOfSlot, colorOfXuid, nameOfSlot, nameOfXuid, seatedOfXuid, locale,
    show: {
      shotFx: showShotFx, killFx: showKillFx, weaponPads: showWeaponPads, groundWeapons: showGroundWeapons,
      groundWeaponsSpecialOnly: showGroundWeaponsSpecialOnly, groundWeaponsStarting: showGroundWeaponsStarting,
      placements: showPlacements, vehicles: showVehicles, modeObjectives: showModeObjectives,
      flagCarries: showFlagCarries, vipCrown: showVipCrown, bombCarrier: showBombCarrier,
    },
  })
  const layer3d = useReplay3dLayer({
    playerSlug, matchId, frameRef, locale, action: sceneAction, playWindow, players, viewpoint, cameraFollow,
    playerFocus, hiddenPlayers,
  })
  // LE CADRAGE — fond retenu ou écarté, bornes de la scène, largeur de dessin, amplitude
  // verticale, projection partagée et trame d'altitudes : une seule chaîne de décision, qui
  // vit dans `useReplayView` (neuvième extraction imposée par le cliquet de taille). Les noms
  // sortent inchangés : le dessin en dessous lit exactement les mêmes valeurs qu'avant.
  // LA MINI-CARTE : toile réduite dans la vue 3D, cadrée sur le joueur suivi par la scène (le zoom de la 2D n'est pas touché).
  const minimap = useMinimapFraming({
    doc, active: layer3d.minimap, followedXuid: layer3d.followedXuid, players, radarRangeM, frameRef,
  })
  // LA BOÎTE DE LA SCÈNE 3D : le 16:9 entier (`fitStageBox`, sans la forme de la carte). Avec elle,
  // la règle unique (`overlaysOfView`) dit la mini-carte (carré posé dans cette boîte) et le décalage du fil des éliminations ;
  // elle retire aussi les cadres de la carte 2D (commande de zoom, probabilité de réapparition) quand la scène est à l'écran.
  // La barre posée sur le bas du plan (Cinéma) rapporte sa hauteur (`useBarReserve`) : les calques du bas se posent au-dessus d'elle.
  const [barReserve, setBarReserve] = useState(0)
  // LA LARGEUR DE LA ZONE DU PLAN, pas celle de la colonne mesurée (`canvasWidthOf`) : la toile 2D et la boîte 3D s'y posent toutes deux.
  const planWidth = canvasWidthOf(width, frameControl.frame)
  const stageBox = fitStageBox(planWidth, freeHeight)
  const overlays = overlaysOfView(layer3d.minimap, stageBox.height, barReserve)
  const { mapImage: baseImage, turns, bounds, renderWidth, renderHeight: viewH, screen, zRange, canvasView, zoom } = useReplayView({
    doc, background, turns: orientation.retained, scopeKey: matchId, width: planWidth, freeHeight, onManualMove: onFollowStop, minimap,
    minimapSidePx: layer3d.minimap ? overlays.minimapSidePx : null,
  })
  const box = layer3d.minimap ? stageBox : screen
  // LE FOND RELIEF, SES TRAITS ET LA COUPE PAR ÉTAGE : le fond de base (rendu ou plan) devient le relief teinté,
  // ou reste posé, modulé par la coupe. Ni les bornes ni l'orientation n'en dépendent ; la coupe ne masque aucun joueur.
  const relief = useReplayRelief({
    base: baseImage, playerSlug, matchId, scopeKey: mapId ?? matchId ?? '', style: backgroundStyle, turns, zRange, ink: reliefInk,
    follow: { doc, player: playerFocus?.player ?? null, frameRef },
  })
  const mapImage = relief.background
  const followStep = relief.followStep // le pas de « Suivre le joueur ouvert » : appelé par `draw`, à chaque image lue
  const { shownAtSlot, shownProjectile, shown: focusShown, openPlayer } = useReplayPlayerFocus({ doc, focus: playerFocus, hidden: hiddenPlayers, followPlayer: minimap ? null : cameraFollow.player, frameRef, zoom, turns })

  // Une couleur de série PAR grande zone : la rotation de teinte du POC, en tokens.
  const calloutZones = callouts ?? EMPTY_ZONES
  const zoneColors = useZoneSeriesColors(calloutZones, paletteVersion)

  // L'ÉTAT VIVANT DES ZONES (schémas 16-18) : encres, jointure du catalogue, tenue de la jauge (useZoneStates).
  // L'ENCRE DU « AUCUN CAMP » DES ZONES N'EST PLUS `neutralInk` DEPUIS LE 2026-09-08 : celui-ci
  // vaut `divergent-neutral`, que la palette par défaut rend BLEU — indistinguable de l'allié sur
  // une carte (retour utilisateur). `zoneInk.fill` est achromatique dans toutes les palettes.
  // Les autres lecteurs de `neutralInk` (marques, socles, véhicules) ne sont PAS touchés : leur
  // neutre ne se pose pas sur un fond de carte en face d'une couleur d'équipe.
  const zones = useZoneStates(mapObjectives, allegiance, teamColorOf, zoneInk.fill, doc)

  const teamCascades = useTeamCascades(scoreboard, allegiance, locale)

  // LES GESTES DE CAPACITÉ SUR LEUR PORTEUR (grappin, propulseur) : bâtis et peints par un
  // seul hook — ils ne posent rien au sol, ils se lisent sur le pion (cf. useReplayAbilityFx).
  const abilityFx = useReplayAbilityFx({ doc, view: canvasView, grappleInk, colorOfSlot, shownAtSlot, focusFilter: focusShown, reducedMotion })
  // La CARTE DE CHALEUR : grille cuite, rampe du thème et lecture réellement servie —
  // toute la logique vit dans le hook, le canvas ne fait que poser le calque.
  useReplayWheelZoom(canvasRef, zoom, canvasView) // molette : memes paliers que les boutons
  const drag = useReplayDrag(zoom, canvasView)
  const heat = useReplayHeatmap(doc, bounds, killFx, {
    show: showHeatmap,
    mode: heatmapMode,
    span: heatmapSpan,
    frameRef,
    shown: focusShown,
  })

  // LE REDESSIN, PAR RÉFÉRENCE : les calques statiques doivent pouvoir repeindre la scène
  // apres cuisson, mais ils se declarent AVANT `draw` — ils lisent donc la version courante
  // au moment de l'appel, jamais une capture figee (l'assignation vit avec le redraw plus bas).
  const drawRef = useRef<() => void>(() => {})
  const redraw = useCallback(() => drawRef.current(), [])
  // LA MISE EN VALEUR D'UNE ÉLIMINATION (clic sur une ligne de frag) : demande lue au magasin, deux
  // calques tout en haut de la scène, et le nom du pion qui lui cède la place (cf. le hook).
  const killFocus = useReplayKillFocus({
    doc, view: canvasView, store: playbackStore, scrimInk: scrim, plateInk: bubbleInk,
    seatedOfXuid, colorOfXuid, nameOfXuid, reducedMotion, shownAtSlot, redraw,
  })
  // LES TITRES D'ANTAGONISTE du point de vue, devant le nom des deux joueurs qui les tiennent (cf. le hook).
  const antagonistMarks = useReplayAntagonistMarks({ doc, antagonists, ownerKeyOfSlot, reducedMotion, redraw })
  const planDuFond = mapImage?.zonesClip ?? null // image plan (null sans vue plan) : rogne zones nommées et probabilité, quel que soit le fond
  // LES CALQUES STATIQUES (sol, zones nommées, chaleur, objectifs), cuits hors écran et
  // recopiés par la boucle : quatre effets qui partageaient la même amorce et recopiaient
  // chacun le cadrage — ils vivent dans useReplayStaticLayers, qui lit `canvasView`.
  const { reliefLinesRef, zonesRef, heatRef, objectivesRef, cookedRef } = useReplayStaticLayers({
    view: canvasView,
    redraw,
    frozen: drag.dragging,
    follow: cameraFollow.player !== null || minimap?.at != null,
    zones: { zones: calloutZones, bigColors: zoneColors, fineInk: floorStyle.edge, locale, plan: planDuFond },
    heat: { grid: heat.grid, ramp: heat.ramp },
    reliefLines: relief.linesLayer,
    objectives: { elements: zones.staticElements, colorOfTeam: zones.colorOfTeam, neutralOutline: zoneInk.outline, z: zRange },
  })

  // LES EMPLACEMENTS D'ARME (schéma 11) : tracé, survol et infobulle dans un seul hook. Ils
  // NE SONT PAS un calque statique — leur position ne bouge pas, mais leur ÉTAT change avec
  // l'image (plein, incertain, vide), donc ils se peignent dans la boucle comme les poses.
  const weaponPads = useReplayWeaponPads({
    doc,
    view: canvasView,
    frameRef,
    enabled: showWeaponPads,
    ink: { neutral: floorStyle.edge, fill: markInk.fill, outline: markInk.outline, family: padInk },
    locale,
    redraw,
  })
  // LES ARMES AU SOL (schéma 27) : les armes ABANDONNÉES — un socle est un LIEU qui réapprovisionne,
  // une arme au sol un OBJET qui ne revient pas. Liseré à l'encre du « aucun camp » (cf. le hook).
  // SURVOL ET FILTRE « ARMES SPÉCIALES » (lot 6.5, 2026-09-10) : `nameOfSlot` est la MÊME
  // résolution frame-aware que celle des poses d'équipement — le lâcheur et le ramasseur sont
  // des vies de bipède comme un poseur, jamais une identité à part.
  const groundWeapons = useReplayGroundWeapons({
    doc, view: canvasView, enabled: showGroundWeapons, specialOnly: showGroundWeaponsSpecialOnly,
    includeStarting: showGroundWeaponsStarting,
    ink: { fill: markInk.fill, outline: neutralInk }, redraw,
    frameRef, nameOfSlot, locale, shown: focusShown?.groundWeapon,
  })
  // `showNames: true` : le calque des noms a quitte les réglages le 2026-09-02 (toujours allume).
  // BORNAGE HORS CADRE (lot 4.4, 2026-09-10) : `offscreenLabelOf`/`offscreenGroupLabelOf`
  // resolvent le texte de la fleche ICI (langue de la page) — le calque, lui, ne connait
  // aucune locale (meme convention que `offscreenLabelOf` du calque des pions ci-dessous).
  const vehicles = useReplayVehicles({
    doc, view: canvasView, enabled: showVehicles, locale, showNames: true, showAim, colorOfSlot,
    colorOfXuid, nameOfSlot, nameOfXuid,
    offscreenLabelOf: REPLAY_TEXT[locale].offscreenMarkerFmt, offscreenGroupLabelOf: REPLAY_TEXT[locale].offscreenGroupMarkerFmt, // stables par langue : une lambda ici changerait la scène à chaque rendu
    neutralInk, mapElementInk: zoneInk.fill, labelStroke, markInk, explosionInk: fxInk, reducedMotion, redraw, frameRef, shown: focusShown, antagonists: antagonistMarks,
  }) // schéma 39 ; prédicat embarqué C7 ; cône du conducteur + nom ET couleur par xuid (2026-09-02) ; explosion de destruction (2026-09-03, en avance de phase).
  // LES TRACES DES VIES (apparitions, morts, tueurs) : marques bâties une fois, filtre qui / quand des réglages.
  const lives = useReplayLives({
    doc, view: canvasView, feedEntries, settings, allegiance, marks, ink: labelStroke, shownAtSlot,
    identity: { colorOfSlot, colorOfXuid, campOfSlot, markOfSlot, seatedOfXuid },
  })
  // LES RÉPLIQUES DES SPARTANS : bulles et icônes de voix sur le joueur qui parle (familles, fréquence et masquage lus dans le hook).
  const chatter = useReplayChatter({
    doc, locale, view: canvasView, showBubbles: settings.showBubbles, showIcon: settings.showIcon, ink: bubbleInk,
    fallbackColor: neutralInk, identity: { colorOfXuid }, shownAuthor: focusShown?.author, reducedMotion, speed: multiplier,
  })
  // LA PROBABILITÉ DE RÉAPPARITION d'un joueur mort : chargée dès que la carte a des zones (la réponse décide de l'interrupteur), teinte sous les pions et repères au-dessus.
  const respawnForecast = useReplayRespawnForecast({
    doc, view: canvasView, enabled: settings.showRespawnForecast && overlays.respawnForecast, draw: settings.respawnForecastDraw,
    legendCorner: legendCornerOf(frameControl.frame), heatLegendShown: heat.grid !== null, bottomInsetPx: barReserve,
    playerSlug, matchId, locale, callouts: calloutZones,
    clipMask: usePlanClipMask(planDuFond), // la teinte est rognée au plan, comme les zones nommées
    identity: { colorOfXuid, nameOfXuid }, ink: { scrim, onScrim, labelStroke, neutral: neutralInk, plate: bubbleInk }, shownAuthor: focusShown?.author,
  })
  // LES POSES D'ÉQUIPEMENT (schéma 10) : comptes, axe de temps, bascules et survol dans un
  // seul hook (useReplayPlacements). Les LÂCHÉS DE PUISSANCE suivent leur bascule, et rien
  // d'autre — plus de garde de mode par-dessus (2026-08-20).
  const placements = useReplayPlacements({
    doc, view: canvasView, frameRef, enabled: showPlacements,
    showDropped: showDroppedPlacements,
    focusFilter: focusShown,
  })

  // LA VIE DES DRAPEAUX (schéma 15) : tracé, survol et infobulle dans un seul hook — et pas un
  // calque statique, le drapeau porté suit son porteur image par image.
  const flags = useReplayFlagCarries({
    doc, view: canvasView, frameRef, enabled: showFlagCarries,
    scoreboard, allegiance, teamColorOf, neutral: floorStyle.edge, outline: markInk.outline, reducedMotion,
    shownAuthor: focusShown?.author,
  })

  const objectiveObjects = useReplayObjectiveObjects({
    doc, view: canvasView, ink: neutralInk, outline: markInk.outline,
  })
  // LA COURONNE VIP (schéma 22) : marqueur sur le VIP courant, relu image par image (useReplayVipCrown).
  const vipCrown = useReplayVipCrown({ doc, view: canvasView, enabled: showVipCrown, allegiance, teamColorOf, neutral: floorStyle.edge, outline: markInk.outline, reducedMotion, shownCarrier: focusShown?.author })
  // LE PORTEUR DU CRÂNE d'Oddball (schéma 23) : crâne sur le porteur courant, relu image par image.
  const skullCarrier = useReplaySkullCarrier({ doc, view: canvasView, enabled: showSkullCarrier, ink: neutralInk, outline: markInk.outline, reducedMotion, shownCarrier: focusShown?.author })
  // LA BOMBE d'Assaut (schéma 30) : portée sur son porteur, au sol au dernier point du lâcheur.
  const bombCarrier = useReplayBombCarrier({ doc, view: canvasView, enabled: showBombCarrier, ink: neutralInk, outline: markInk.outline, reducedMotion, shownCarrier: focusShown?.author })
  // LA FIN DE VOL des grenades (dix-septième extraction — elle paie la déflagration ci-dessous).
  const grenadeRest = useReplayGrenadeRest({ doc, view: canvasView, fx: grenadeRestFx, window: restWindow, ink: fxInk, smoke: floorStyle.edge, halo: grenadeColor, reducedMotion, shownAtSlot })
  // LA DÉFLAGRATION D'ASSAUT, où et quand elle a eu lieu — seul un match d'Assaut publie la stat.
  const bombBlast = useReplayBombBlast({ doc, view: canvasView, allegiance, teamColorOf, neutral: floorStyle.edge, reducedMotion, shownAuthor: focusShown?.author })

  /**
   * `scene` rassemble ce que le moteur de la toile (`layers/replayRenderer`) lit pour peindre une
   * image : le composant ne fait que lier les hooks à cette entrée, le moteur ne connaît pas React.
   *
   * TOUT CE QUI DÉPEND DE L'IMAGE arrive en argument du peintre : la scène ne se recalcule que
   * quand les données, le cadrage ou le thème changent.
   */
  const sceneLayers = useSceneLayers({
    weaponPads, groundWeapons, vehicles, abilityFx, grenadeRest, flags, objectiveObjects,
    vipCrown, skullCarrier, bombCarrier, bombBlast, killFocus, lives, respawnForecast, chatter,
  })
  const scene = useMemo<ReplaySceneInputs>(
    () => ({
      doc,
      locale,
      reducedMotion,
      view: canvasView,
      size: { width: renderWidth, height: viewH },
      zRange,
      background: mapImage,
      cooked: { origin: cookedRef, reliefLines: reliefLinesRef, zones: zonesRef, heat: heatRef, objectives: objectivesRef },
      timing,
      eventHoldFrames,
      shotHoldFrames,
      show: {
        zones: showZones, shotFx: showShotFx, placements: showPlacements, killFx: showKillFx,
        modeObjectives: showModeObjectives, aim: showAim, trail: showTrail,
      },
      ink: {
        geometry: geometryColor, grenade: grenadeColor, shot: shotColor, fx: fxInk, floorEdge: floorStyle.edge,
        wall: wallInk, rift: riftInk, shroud: shroudInk, self: selfInk, labelStroke, markerOutline,
      },
      identity: { colorOfSlot, colorOfSlotOrLast, markOfSlot, nameOfSlot, campOfSlot, seatedAtSlot },
      focus: { shownAtSlot, shownProjectile, shown: focusShown, openPlayer },
      antagonists: antagonistMarks,
      fx: { shotFx, fireMarks, killFx, objectivePulses },
      zones,
      placements: {
        all: placements.all, windowTime: placements.windowTime, toggles: placements.toggles,
        rift: placements.rift, drawableCount: placements.counts.drawable,
      },
      // Le TRACÉ seul, jamais l'objet `hover` d'un hook : il change à chaque mouvement de pointeur,
      // et le mettre ici ferait recuire `draw` (donc toute la scène) pour une infobulle.
      layers: sceneLayers,
    }),
    [
      doc, locale, reducedMotion, canvasView, renderWidth, viewH, zRange, mapImage,
      // Refs STABLES : la règle de dépendances ne le sait pas d'un hook maison.
      cookedRef, reliefLinesRef, zonesRef, heatRef, objectivesRef,
      timing, eventHoldFrames, shotHoldFrames,
      showZones, showShotFx, showPlacements, showKillFx, showModeObjectives, showAim, showTrail,
      geometryColor, grenadeColor, shotColor, fxInk, floorStyle.edge, wallInk, riftInk, shroudInk, selfInk, labelStroke, markerOutline,
      colorOfSlot, colorOfSlotOrLast, markOfSlot, nameOfSlot,
      campOfSlot, seatedAtSlot, shownAtSlot, shownProjectile, focusShown, openPlayer, antagonistMarks,
      shotFx, fireMarks, killFx, objectivePulses, zones,
      placements.all, placements.windowTime, placements.toggles, placements.rift, placements.counts.drawable,
      sceneLayers,
    ],
  )

  /**
   * draw peint l'image courante sur la toile, puis fait avancer l'horloge — et rien d'autre : la
   * liaison des calques, l'ordre et les bascules vivent dans le moteur (`paintReplayFrame`).
   */
  const draw = useCallback(() => {
    const frame = frameRef.current
    followStep(frame) // « Suivre le joueur ouvert » : la coupe prend l'étage du joueur à l'image lue (rien si éteint)
    if (!paintReplayFrame(canvasRef.current, frame, scene)) return

    // L'HORLOGE ET LA PUBLICATION DE L'IMAGE, en dernier : elles disent ou en est la scene
    // qu'on vient de peindre (cf. useReplayClock).
    clockTick(frame)
  }, [scene, clockTick, followStep])


  // Redraw hors animation (thème, resize, données, pause), et publication de la version
  // courante de `draw` aux calques statiques (cf. drawRef plus haut).
  useEffect(() => {
    drawRef.current = draw
    draw()
  }, [draw])

  // LA LECTURE (état lu/pause, boucle rAF, curseur de la frise, ARRÊT SUR L'ÉTAT FINAL) vit
  // dans useReplayPlayback : le canvas garde le DESSIN, le hook porte le TEMPS.
  const playback = useReplayPlayback({
    doc, playWindow, baseFps, speed: multiplier, renderWidth, frameRef, draw, openAtFrame,
    soundTick: sound.tick, soundSeek: sound.seek, onStarted: sound.intro,
    onEnded: sound.endMatch, onTransportGesture: sound.wake, onPlayingChange: sound.setTransportPlaying,
    // LE CANAL DE SAUT DE LA PAGE et l'effacement de la mise en valeur à tout geste manuel (cf. le hook).
    onSeekRequest: playbackStore.onSeekRequest, onUserMove: playbackStore.clearFocus,
    onAdvance: antagonistMarks?.advance, // les pas de lecture lancent la pulsation d'un changement de titre
  })
  // LES TEMPS FORTS SUR LA FRISE ET LE GESTE D'UN CLIC (saut, caméra sur le joueur) : le saut est celui de la lecture, la
  // caméra celle de la page (2D) et de la scène (3D).
  const highlightMarks = useReplayHighlights({
    doc, playWindow, moments: highlightMoments, locale, players, seekToFrame: playback.seekToFrame, cameraFollow,
    settleCamera: layer3d.settleCamera,
  })
  // LA FRISE ET SON CLAVIER (planche 2a) vivent dans useReplayTimeline — treizième extraction
  // imposée par le cliquet : pistes, dominance, médias, horloges et raccourcis sont LA FRISE.
  const timeline = useReplayTimeline({
    doc, playWindow, feedEntries, media, scoreTimelineKind, marks: marks ?? NO_MARKS, renderWidth, locale,
    highlights: highlightMarks.highlights, onSelectHighlight: highlightMarks.onSelect,
    lead: teamCascades, playback, toggleSound: sound.toggle, zoom,
    toggleCinema: frameControl.toggleCinema,
    // LE MENU DE POINT DE VUE (2026-09-07) : le canvas RELAIE, il ne résout rien. L'allégeance
    // est celle des calques (`model.allegiance`, lue dans le film et vue du point de vue) —
    // c'est elle qui dit qui est coéquipier du joueur regardé.
    viewpoint: viewpoint ?? null, allegiance, players, onSelectViewpoint,
  })
  // LE BOUTON « VUE » ET SON PANNEAU, groupés de même (useReplayViewMenu) : les disponibilités
  // viennent des calques, les bascules de `useReplaySettings`, et l'ouverture du hook lui-même.
  const viewMenu = useReplayViewMenu({
    settings, orientation, sound, locale, planFeedAvailable: planFeed, dimension: layer3d.dimension,
    feed: { doc, entries: feedEntries, allegiance }, matchKey: `${playerSlug ?? ''}/${matchId ?? ''}`,
    // LE FOND ET SON RELIEF : les fonds proposés et la commande d'étage.
    relief,
    heat: { mode: heat.mode, killsAvailable: heat.killsAvailable },
    available: filmLayerAvailability({
      zoneCount: calloutZones.length, placements, weaponPads, groundWeapons, objectiveCount: mapObjectives.length, flags, vipCrown, skullCarrier,
      bombCarrier, vehicles, lives: lives.available, chatter: chatter.available,
      // L'interrupteur et le motif de refus ne se proposent que là où le calque agit (`overlaysOfView`).
      respawnForecast: overlays.respawnForecast ? respawnForecast : { available: false, refusal: null },
    }),
  })
  // CE QUI SORT DU REJEU (image, vidéo) vit dans useReplayCapture : le canvas prête sa TOILE, son
  // HORLOGE et sa lecture. `play` reçoit `togglePlay` — appelé sur une PAUSE seule, il vaut lecture.
  const capture = useReplayCapture({
    canvasRef, doc, frameRef, playing: playback.playing, play: playback.togglePlay,
    audioTrack: sound.recordingTrack, soundTrack: sound.exportTrack, soundVolume: sound.volume, soundOn: sound.on,
    redraw, playWindow, scoreboard, allegiance, outcome, viewpoint, locale, zoomLevel: zoom.level, scene3d: layer3d.exportTarget,
  })

  // L'IMAGE « VUE 3D » DE LA CARTE (bureau) : produite par la scène, au repos, la première fois que la carte s'ouvre en 3D.
  useVue3dBackground({
    playerSlug, matchId, scene: layer3d.scene, idle: !playback.playing && !capture.recording && !isCaptureBusy(capture),
    background: baseImage, relief,
  })

  const commands = useReplayTransportCommands({
    playback, settings, clockRef, timeline, sound, capture, locale, fullscreen, frameControl, zoom, cameraFollow,
    planFeedShown, planFeedOffsetPx: overlays.planFeedOffsetPx, zoomControlShown: overlays.zoomControl,
  })

  const placement = barPlacement(frameControl.frame) // LA BARRE SUR LE PLAN (Cinéma) : posée en bas du bloc, elle ne compte plus dans le chrome que mesure le viewport.

  return (
    <ReplayCanvasBlock containerRef={containerRef} placement={placement} transport={transport(commands)} onBarReserve={setBarReserve}>
      {/* QUATRE CALQUES SURVOLABLES SUR UNE SEULE BALISE (poses, emplacements d'arme, drapeaux, armes au sol) :
          chacun rejoue le survol sur SA donnée, le canvas passe le geste. */}
      <div ref={boxRef} className="relative mx-auto" style={{ width: box.width || '100%', height: layer3d.minimap ? box.height : undefined }}>
        <canvas
          ref={canvasRef}
          className={layer3d.minimap ? MINIMAP_CLASS : 'block'}
          // LA BOÎTE D'ÉCRAN, PAS LA TAILLE DE DESSIN : pendant un export la toile se dessine en
          // 16:9 et `contain` l'y inscrit sans la déformer (cf. `ReplayView.screen`). Quand une zone se replie
          // (`refitting`), la boîte rejoint sa nouvelle hauteur en `FOLD_MS` : la scène est dessinée une fois, à la
          // hauteur finale, et `contain` la grossit sans la déformer pendant le trajet.
          style={layer3d.minimap ? minimapStyle(overlays.minimapSidePx ?? 0, overlays.minimapBottomPx) : {
            width: screen.width || '100%',
            height: screen.height,
            objectFit: 'contain',
            transition: refitting ? `height ${FOLD_MS}ms ease` : undefined,
          }}
          aria-label={layer3d.minimap ? REPLAY_TEXT[locale].scene3d.minimapLabel : undefined}
          {...hoverHandlers([placements.hover, weaponPads, flags, groundWeapons, vehicles], drag)}
        />
        {layer3d.stage && <Replay3dStage {...layer3d.stage} locale={locale} />}
        {/* Les infobulles des CINQ calques survolables (cf. ReplayCanvasTips). */}
        <ReplayCanvasTips
          locale={locale} width={renderWidth} ownerNameOf={nameOfSlot} playWindow={playWindow}
          placement={placements.hover.hover} pad={weaponPads.hover} flag={flags.hover}
          groundWeapon={groundWeapons.hover} vehicleCycle={vehicles.cycleHover}
        />
        {/* LES SURCOUCHES DE LA CARTE (2026-09-08) : écran de fin, message inter-manche,
            compte à rebours de la bombe. Elles arrivent de la page, mais elles se posent
            ICI — dans le conteneur de la TOILE, le seul dont les bornes sont celles du
            terrain.

            ELLES ÉTAIENT SŒURS DE CE COMPOSANT dans la page, et leur `inset-0` couvrait
            donc la bannière de score, la carte ET la barre de lecture : mesuré à la fin
            d'un rejeu, le bloc « DÉFAITE » tombait 106 px sous le centre de la carte
            (retour utilisateur : « ça prend la hauteur du lecteur en compte, ce qui n'est
            pas correct »). Les remonter d'un cran dans la page ne suffisait pas — ce
            composant rend AUSSI la barre de lecture. Le seul ancrage juste est celui-ci. */}
        {mapOverlays}
        {/* LE FIL DES ÉLIMINATIONS, quand le cadre le pose sur le plan : dans la boîte du plan (la toile en 2D, la scène en 3D),
            au bord gauche et centré en hauteur ; en 3D il laisse la place de la mini-carte (`overlaysOfView`). */}
        {stageOverlays?.(commands)}
        {/* LE BOUTON « VUE » : coin haut droit de la carte. Son panneau se rend en portail,
            sous lui, et laisse libre le coin BAS-GAUCHE de la légende de la chaleur. */}
        <ReplayViewMenu {...viewMenu} />
      </div>
      {/* LA LÉGENDE S'ANCRE AU BLOC, PLUS À LA TOILE (le conteneur `mx-auto` est centré, souvent plus étroit que
          la colonne) : en bas à gauche, ou en haut quand le bas porte la barre de lecture (Cinéma), cf. `legendCornerOf`. */}
      {heat.grid && <ReplayHeatmapLegend locale={locale} mode={heat.grid.mode} corner={legendCornerOf(frameControl.frame)} />}
      {blockOverlays?.(commands)}
    </ReplayCanvasBlock>
  )
}
