/**
 * Textes des clips des temps forts : la colonne « État », la case à cocher, la barre d'action « Générer les clips »,
 * la ligne d'état de la file et les phrases des vues en lecture seule. Un dictionnaire par langue, typé
 * `Record<Locale, …>` : une langue de `config/locales.toml` manquante ne compile pas.
 *
 * Les motifs de pause et le texte d'avertissement du disque arrivent du serveur déjà résolus (`message`) : ils ne
 * sont pas écrits ici.
 */
import type { Locale } from '@/lib/i18n/locale'

export interface ClipsText {
  /** En-tête de la colonne d'état et son aide. */
  stateHeader: string
  stateHelp: string
  /** Nom accessible de la miniature animée d'un clip prêt. */
  preview: string
  /** Infobulle et nom accessible de chaque état. */
  state: {
    none: string
    queued: (position: number) => string
    paused: string
    running: (percent: number) => string
    ready: string
    failed: string
    cancelled: string
  }
  /** Case à cocher d'un moment, et case « tout cocher » de l'en-tête. */
  pick: (moment: string) => string
  pickAll: string
  /** Barre d'action. */
  bar: {
    ariaLabel: string
    hint: string
    pickedNoun: (count: number) => string
    readOnly: string
    seconds: (seconds: number) => string
    viewQueue: string
    clear: string
    generate: string
    generating: string
    running: (percent: number) => string
    waiting: (count: number) => string
  }
  /** Titre replié de la section d'un match : « Temps forts · 6 · 2 cochés ». */
  sectionPicked: (count: number) => string
  /** Résultat d'une demande. */
  requested: (created: number, already: number) => string
  refused: (count: number) => string
  requestFailed: string
  /** Phrases des vues sans génération. */
  notices: {
    /** Hors application de bureau : le rendu se fait sur le poste. */
    desktopOnly: string
    /** Application de bureau, sans droit de génération : lecture seule. */
    readOnly: string
  }
  /** Pastille de l'onglet « Galerie » : nom accessible. */
  galleryBadge: (count: number) => string
  /** Symbole d'un clip généré sur la vignette de la galerie. */
  generatedBadge: string
}

function plural(n: number, one: string, other: string): string {
  return n === 1 ? one : other
}

export const CLIPS_TEXT: Record<Locale, ClipsText> = {
  fr: {
    stateHeader: 'État',
    stateHelp: 'État du clip de ce moment',
    preview: 'Aperçu du clip',
    state: {
      none: 'Pas de clip',
      queued: (p) => `Clip en file d'attente : position ${p}.`,
      paused: 'En attente de la fin de la partie ou de la préparation en cours.',
      running: (p) => `Génération du clip : ${p} %`,
      ready: 'Le clip est prêt.',
      failed: 'La génération du clip a échoué.',
      cancelled: 'Annulé',
    },
    pick: (m) => `Retenir pour un clip : ${m}`,
    pickAll: 'Cocher les moments de la page',
    bar: {
      ariaLabel: 'Génération des clips',
      hint: 'Cocher des moments pour générer des clips.',
      pickedNoun: (n) => plural(n, 'moment coché', 'moments cochés'),
      readOnly: 'Lecture seule',
      seconds: (s) => `environ ${s} s de vidéo`,
      viewQueue: 'Voir la file',
      clear: 'Tout décocher',
      generate: 'Générer les clips',
      generating: 'Envoi…',
      running: (p) => `Rendu en cours : ${p} %`,
      waiting: (n) => `${n} en attente`,
    },
    sectionPicked: (n) => `${n} ${plural(n, 'coché', 'cochés')}`,
    requested: (created, already) =>
      already > 0
        ? `${created} ${plural(created, 'clip mis en file', 'clips mis en file')}, ${already} déjà ${plural(already, 'demandé', 'demandés')}.`
        : `${created} ${plural(created, 'clip mis en file', 'clips mis en file')}.`,
    refused: (n) => `${n} ${plural(n, 'moment refusé', 'moments refusés')} : ${plural(n, 'il', 'ils')} ne se ${plural(n, 'trouve', 'trouvent')} plus dans les temps forts.`,
    requestFailed: "La demande de clips n'a pas abouti.",
    notices: {
      desktopOnly:
        "La génération de clips demande l'application de bureau : le rendu se fait sur le poste, avec le rejeu 3D. Les temps forts restent consultables ici.",
      readOnly:
        "La génération de clips demande l'application de bureau. Les temps forts et l'état de la file se consultent ici, en lecture seule.",
    },
    galleryBadge: (n) => `${n} ${plural(n, 'clip dans la file', 'clips dans la file')}`,
    generatedBadge: 'Clip généré depuis le rejeu 3D',
  },
  en: {
    stateHeader: 'State',
    stateHelp: 'State of the clip for this moment',
    preview: 'Clip preview',
    state: {
      none: 'No clip',
      queued: (p) => `Clip in the queue: position ${p}.`,
      paused: 'Waiting for the game to end or for the current preparation.',
      running: (p) => `Generating the clip: ${p}%`,
      ready: 'The clip is ready.',
      failed: 'Generating the clip failed.',
      cancelled: 'Cancelled',
    },
    pick: (m) => `Pick for a clip: ${m}`,
    pickAll: "Tick the page's moments",
    bar: {
      ariaLabel: 'Clip generation',
      hint: 'Tick moments to generate clips.',
      pickedNoun: (n) => plural(n, 'moment ticked', 'moments ticked'),
      readOnly: 'Read-only',
      seconds: (s) => `about ${s} s of video`,
      viewQueue: 'View the queue',
      clear: 'Untick all',
      generate: 'Generate clips',
      generating: 'Sending…',
      running: (p) => `Rendering: ${p}%`,
      waiting: (n) => `${n} waiting`,
    },
    sectionPicked: (n) => `${n} ticked`,
    requested: (created, already) =>
      already > 0
        ? `${created} ${plural(created, 'clip queued', 'clips queued')}, ${already} already requested.`
        : `${created} ${plural(created, 'clip queued', 'clips queued')}.`,
    refused: (n) => `${n} ${plural(n, 'moment refused', 'moments refused')}: no longer in the highlights.`,
    requestFailed: 'The clip request did not go through.',
    notices: {
      desktopOnly:
        'Generating clips needs the desktop app: the rendering happens on the PC, with the 3D replay. The highlights can still be browsed here.',
      readOnly:
        'Generating clips needs the desktop app. The highlights and the state of the queue can be browsed here, read-only.',
    },
    galleryBadge: (n) => `${n} ${plural(n, 'clip in the queue', 'clips in the queue')}`,
    generatedBadge: 'Clip generated from the 3D replay',
  },
}
