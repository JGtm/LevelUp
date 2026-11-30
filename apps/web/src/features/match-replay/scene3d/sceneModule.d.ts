/**
 * sceneModule.d.ts - le contrat de type du paquet web de la scene 3D (`@jgtm/infinite-theater-3d-scene`).
 *
 * LE PAQUET NE LIVRE AUCUN TYPE (build bibliotheque `npm run build:embed` : un module, une feuille de
 * style, deux fichiers du transcodeur). Ce fichier transcrit a la main la surface de
 * `web/src/embed/index.ts` du fork (`mountScene`, `SceneHost`, `SceneHandle`), et du document de rejeu
 * seulement ce qui s'ecarte du document de LevelUp : le reste est le type de LevelUp lui-meme, jumeau de
 * celui de la scene.
 *
 * LES ECARTS DU DOCUMENT sont ceux qu'une compilation du vrai type du fork contre celui de LevelUp a
 * trouves ; `sceneDocument.types.test.ts` les fige (un ecart refermé ou neuf fait rougir le typage), et
 * un écart qui demande un changement du document servi est une décision du produit.
 * A reprendre le jour ou le paquet livre ses propres types.
 */
declare module '@jgtm/infinite-theater-3d-scene' {
  import type { ReplayDocumentReady as LevelUpDocument } from '@/lib/replay/replayReadyTypes'
  import type { FilmAllegiance } from '@/lib/replay/filmAllegiance'
  import type { ReplayLocale } from '@/features/match-replay/i18n/i18n'
  import type { ObjectiveElementReady } from '@/features/match-replay/layers/objectivesLayer'
  import type { ReplayInks } from '@/features/match-replay/layers/useReplayInks'
  import type { ReplayKill } from '@/features/match-replay/model/killFeedLogic'
  import type { ReplayWindowBounds } from '@/features/match-replay/model/replayWindow'
  import type { ShotFxEntry } from '@/features/match-replay/model/shotFx'

  /** Un tir, avec le decalage `o` dans l'image (rempli a 0 par la frontiere de la scene). */
  export type SceneShot = LevelUpDocument['shots'][number] & { o: number }
  /** Une ligne de degats attribuee : `slot` (victime) est obligatoire, `by` (auteur) optionnel. */
  export type SceneDamage = NonNullable<LevelUpDocument['damage']>[number] & { slot: number; by?: number }

  /** Le document de rejeu tel que la scene le lit. */
  export type ReplayDocumentReady = Omit<LevelUpDocument, 'shots' | 'gestures' | 'reloads'> & {
    shots: SceneShot[]
    /** Gestes avec leur instant en ms (`ms`), que la scene range en actions. */
    gestures: { kind: string; ms: number; place: number; t: number }[]
    /** Rechargements avec leur instant en ms (`ms`) et le nombre de copies. */
    reloads: { copies?: number; ms: number; place: number; t: number }[]
    /** Lectures de munitions par arme (calque du schema 127 du decodeur). */
    ammoReads: { gauge?: number; mag?: number; ms: number; res?: number; slot: number; src: string; t: number; w: number }[]
    /** Arme sortie ou rangee (calque du schema 127). */
    drawnWeapons: { d?: number; d2?: number; slot: number; t: number }[]
    /** Cause de chaque mort, cle racine que le serveur ajoute au document du decodeur. */
    killCauses: { feedMs: number; killer: string; victim?: string; class: string; category?: string }[]
    /** Degats lus dans `damage[]`, une ligne par victime attribuee. */
    damages: SceneDamage[]
    /** Actions du film (gestes et rechargements) en ms, derivees par la scene du document. */
    actions: { t: number; ms: number; slot: number; kind: string }[]
    /** Pieces accrochees au corps (calque du schema 127) ; absent = aucune. */
    attachments?: { node: number; parentSlot: number; pose: number[]; t: number }[] | null
  }

  /** Mode de camera de la scene. */
  export type CameraMode3d = 'fp' | 'tp' | 'free'
  /** Vue de la scene : en 3D ou du dessus. */
  export type SceneView3d = '3d' | 'top'
  /** Qualite des textures de la carte et de la couche des variantes. */
  export type MeshQuality = 'standard' | 'high'

  /** Etat de chargement de la vue. */
  export type LoadState =
    | { kind: 'loading'; fraction: number; phase: string; done: number; total: number }
    | { kind: 'ready' }
    | { kind: 'error'; stalled?: string }

  /** Les calques de la page que la vue 3D suit (les memes bascules que la 2D : masquer les tirs les masque partout). */
  export interface Action3dShow {
    shots: boolean
    kills: boolean
    weaponPads: boolean
    groundWeapons: boolean
    groundWeaponsSpecialOnly: boolean
    groundWeaponsStarting: boolean
    placements: boolean
    vehicles: boolean
    objectives: boolean
    flags: boolean
    vipCrown: boolean
    bombCarrier: boolean
  }

  /**
   * Ce que la page a deja calcule pour la 2D et que la 3D ne recalcule pas (`PageAction3dInputs` du fork) :
   * tirs, eliminations alignees, objectifs, encres du theme, bascules de calques, resolveurs d'identite.
   */
  export interface PageAction3dInputs {
    shotFx: readonly ShotFxEntry[]
    kills: readonly ReplayKill[]
    mapObjectives: readonly ObjectiveElementReady[]
    /** Allie ou adverse, du point de vue de la page (couleurs des zones). */
    allegiance: Pick<FilmAllegiance, 'ofTeam' | 'ofXuid'>
    /** Allie ou adverse du point de vue du joueur DE LA PAGE, quel que soit le joueur suivi (contour d'equipe, lueur du bouclier). */
    pageAllegiance: Pick<FilmAllegiance, 'ofXuid'>
    inks: ReplayInks
    show: Action3dShow
    shotHoldFrames: number
    framesPerSecond: number
    deathHoldFrames: number
    colorOfSlot: (slot: number, frame: number) => string | null
    colorOfXuid: (xuid: string) => string | null
    nameOfSlot: (slot: number, frame: number) => string | null
    nameOfXuid: (xuid: string) => string | null
    seatedOfXuid: (xuid: string, frame: number) => boolean
    locale: ReplayLocale
  }

  /** Un joueur etiquete dans l'image exportee, en pixels du fichier. */
  export interface ExportTag3d {
    x: number
    y: number
    name: string
    color: string
    opacity: number
  }

  /** La taille, la camera et le joueur suivi d'un export 3D. */
  export interface Export3dSetup {
    width: number
    height: number
    camera: CameraMode3d
    pov: string | null
    /** La premiere image du clip : la camera libre prise pour l'export y est posee. */
    frame: number
    /** Millisecondes de match par image du document (`doc.frameIntervalMs`). */
    frameMs: number
    supersample?: 1 | 2
  }

  /** Une sous-image d'une image exportee avec flou de mouvement. */
  export interface ExportSubframe3d {
    frame: number
    render: boolean
    center: boolean
    before?: () => void
  }

  /** Ce que la scene prete a l'export de LevelUp (image par image, hors temps reel). */
  export interface Replay3DExportSource {
    readonly players: readonly { xuid: string; name: string }[]
    /** Prend la scene : rendu a la taille du fichier, ecran muet. */
    beginExport(setup: Export3dSetup): void
    /** Pose l'image, la rend, et rend un canvas 2D lu du tampon de dessin, valable jusqu'au prochain appel. */
    exportFrame(frame: number, subframes?: readonly ExportSubframe3d[]): HTMLCanvasElement
    /** Les etiquettes visibles de la derniere image rendue. */
    exportTags(): readonly ExportTag3d[]
    /** `null` quand rien ne charge plus ; sinon une promesse resolue quand les chargements en cours sont termines (`true` : abandon). */
    exportPendingLoads(): Promise<boolean> | null
    /** Rend la scene a l'ecran. */
    endExport(): void
  }

  /** Ce que la page hote donne a la scene. */
  export interface SceneHost {
    /** Ou la scene lit ses donnees (`/api/v1/scene3d`) ; lu au montage seulement. */
    serverBase: string
    matchId: string
    doc: ReplayDocumentReady
    frameRef: { current: number }
    followedXuid: string | null
    cameraMode: CameraMode3d
    view: SceneView3d
    quality: MeshQuality
    locale: string
    action: PageAction3dInputs
    playWindow?: ReplayWindowBounds | null
    timeLimitMs?: number | null
    /** Construit la carte de la scene quand le serveur la dit absente ; faux par defaut (LevelUp prepare par sa propre file). */
    autoBuild?: boolean
    /** Seuls ces joueurs (xuid, ou `bot:<nom>` pour un bot) sont montres, avec ce qui n'appartient a personne ; vide ou absent : pas de « Seul ». */
    solo?: string[]
    /** Ces joueurs (xuid, ou `bot:<nom>` pour un bot) ne sont pas montres ; un joueur dans les deux listes est cache. */
    hidden?: string[]
    /** Ces joueurs (xuid, ou `bot:<nom>` pour un bot) ont un contour plus fort. */
    highlighted?: string[]
    /** Faux masque la mini-carte propre a la scene (LevelUp dessine la sienne, sa vue 2D reduite). */
    minimap?: boolean
    /** Vrai marque d'un losange le joueur qui porte une arme de puissance ou un bonus actif. */
    carriers?: boolean
    onLoadState?: (state: LoadState) => void
    onBuildState?: (state: { phase: string; progress?: number; error?: string }) => void
  }

  /** Ce que `mountScene` rend. */
  export interface SceneHandle {
    update(next: Partial<SceneHost>): void
    /** La scene chargee, pour l'export image par image ; `null` tant que la vue n'a pas charge sa carte. */
    exportSource(): Replay3DExportSource | null
    unmount(): void
  }

  /** Dessine la scene dans `el` ; une seule scene a la fois par page (un second appel leve une erreur). */
  export function mountScene(el: HTMLElement, host: SceneHost): SceneHandle
}
