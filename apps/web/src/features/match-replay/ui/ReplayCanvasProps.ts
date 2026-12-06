/**
 * Les propriétés de `ReplayCanvas`. Extrait de `ReplayCanvas.tsx` (seuil de taille, CLAUDE.md n°5).
 */
import type { ReactNode } from 'react'
import type { Antagonists } from '@/lib/antagonists/antagonists'
import type { HighlightMoment, MatchScoreboardRow } from '@/lib/api/types'
import type { FilmAllegiance } from '@/lib/replay/filmAllegiance'
import type { CalloutZoneReady } from '@/lib/replay/calloutsPaint'
import type { PlaybackStore } from '../model/playbackStore'
import type { ReplayCommandsRender } from './replayTransportCommands'
import type { ReplayLocale } from '../i18n/i18n'
import type { EndMatchSoundSpec } from '../sound/endMatchSound'
import type { ReplayFeedEntry } from '../model/killFeedLogic'
import type { ReplayMediaItem } from '../model/replayTimelineTracksLogic'
import type { PlayerMarkKind } from '../../../lib/replay/playerMarks'
import type { ReplayPlayer } from '../../../lib/replay/rosterLogic'
import type { ExportOutcome } from '../export/exportOverlayPanels'
import type { ReplayDocumentReady } from '../../../lib/replay/replayNormalize'
import type { ReplayWindowBounds } from '../model/replayWindow'
import type { ReplayMapBackgroundLayer } from '../hooks/useReplayView'
import type { ReplayFullscreen } from '../hooks/useReplayFullscreen'
import type { ReplayFrameControl } from '../hooks/useReplayFrame'
import type { CameraFollow } from '../model/cameraMenu'
import type { HiddenPlayers, PlayerFocus } from '../model/playerPanelLogic'

export interface ReplayCanvasProps {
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
