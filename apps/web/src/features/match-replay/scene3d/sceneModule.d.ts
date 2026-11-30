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
 * `.ai/annexes_rejeu_3d/ecart_document.md` dit lesquels demandent un changement du document servi.
 * A reprendre le jour ou le paquet livre ses propres types.
 */
declare module '@jgtm/infinite-theater-3d-scene' {
  import type { ReplayDocumentReady as LevelUpDocument } from '@/lib/replay/replayReadyTypes'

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

  /** Ce que la page hote donne a la scene (L4.3 precise `action`, `playWindow`). */
  export interface SceneHost {
    serverBase: string
    matchId: string
    doc: ReplayDocumentReady
    frameRef: { current: number }
    followedXuid: string | null
    cameraMode: CameraMode3d
    view: SceneView3d
    quality: MeshQuality
    locale: string
    /** Couleurs, calques montres, eliminations et noms calcules par la page (`PageAction3dInputs`). */
    action: unknown
    playWindow?: unknown
    timeLimitMs?: number | null
    autoBuild?: boolean
    onLoadState?: (state: LoadState) => void
    onBuildState?: (state: { phase: string; progress?: number; error?: string }) => void
  }

  /** Ce que `mountScene` rend. */
  export interface SceneHandle {
    update(next: Partial<SceneHost>): void
    exportSource(): unknown
    unmount(): void
  }

  /** Dessine la scene dans `el` ; une seule scene a la fois par page (un second appel leve une erreur). */
  export function mountScene(el: HTMLElement, host: SceneHost): SceneHandle
}
