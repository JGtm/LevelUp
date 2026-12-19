/**
 * Textes de l'onglet « Temps forts » de Médias et des onglets de la page. Un dictionnaire par langue,
 * typé `Record<Locale, …>` : une langue de `config/locales.toml` manquante ne compile pas.
 *
 * Les libellés des colonnes du match (Date, Carte, Mode, Résultat, F, D, A, FDA, Perf, Rang) viennent du
 * tableau de l'Explorer ; ceux du moment (type du moment, nom du joueur) sont servis dans la langue de la
 * requête. Ne figurent ici que les textes propres à cet onglet.
 */
import type { Locale } from '@/lib/i18n/locale'

export interface HighlightsText {
  /** Onglets de la page Médias. */
  tabs: {
    ariaLabel: string
    gallery: string
    highlights: string
  }
  /** Barre de filtres : libellés des contrôles de cascade (même vocabulaire que l'onglet Tactique). */
  filterLabels: {
    experience: string
    experienceAll: string
    experienceRanked: string
    experienceUnranked: string
    playlists: string
    modes: string
    reset: string
  }
  sessions: string
  /** Colonnes du moment et leur aide. */
  columns: {
    moment: string
    momentHelp: string
    kind: string
    player: string
    clip: string
    clipHelp: string
    viewInReplay: string
  }
  /** Pied de tableau : « 12 temps forts dans 4 matchs ». */
  count: (moments: number, matches: number) => string
  /** Chargement et échec de lecture. */
  loading: string
  error: string
  /** Aucun moment, sans filtre : le calcul n'a encore rien produit. */
  emptyNone: { title: string; description: string }
  /** Aucun moment sous les filtres courants. */
  emptyFiltered: { title: string; description: string }
  /** Matchs du périmètre sans temps forts calculés (rejeu pas encore généré). */
  awaiting: (matches: number) => string
  /** Périmètre plus grand que la borne de lecture. */
  truncated: string
  /** Coéquipiers de la composition que l'annuaire ne sait pas traduire. */
  unknownTeammates: (names: string) => string
  /** Le sélecteur de composition n'a aucun ami à proposer : la raison, et le lien vers l'écran des amis. */
  friendsEmpty: {
    noFriend: string
    noTeammateFriend: string
    unreadable: string
    addFriends: string
  }
}

function plural(n: number, one: string, other: string): string {
  return n === 1 ? one : other
}

export const HIGHLIGHTS_TEXT: Record<Locale, HighlightsText> = {
  fr: {
    tabs: { ariaLabel: 'Sections de Médias', gallery: 'Galerie', highlights: 'Temps forts' },
    filterLabels: {
      experience: 'Expérience',
      experienceAll: 'Toutes',
      experienceRanked: 'Classé',
      experienceUnranked: 'Non classé',
      playlists: 'Playlists',
      modes: 'Modes',
      reset: 'Réinitialiser les filtres',
    },
    sessions: 'Sessions',
    columns: {
      moment: 'Moment',
      momentHelp: 'Instant du début du moment, au chrono du match.',
      kind: 'Type',
      player: 'Joueur',
      clip: 'Clip',
      clipHelp: 'Durée du clip que ce moment donnerait.',
      viewInReplay: 'Voir dans le rejeu',
    },
    count: (moments, matches) =>
      `${moments} ${plural(moments, 'temps fort', 'temps forts')} dans ${matches} ${plural(matches, 'match', 'matchs')}`,
    loading: 'Chargement…',
    error: 'Les temps forts n’ont pas pu être lus.',
    emptyNone: {
      title: 'Aucun temps fort détecté',
      description:
        'Les moments apparaissent ici après la synchronisation d’une session, une fois le rejeu des matchs généré.',
    },
    emptyFiltered: {
      title: 'Aucun moment avec ces filtres',
      description: 'Élargir la période, les sessions ou les joueurs.',
    },
    awaiting: (matches) =>
      `${matches} ${plural(matches, 'match du périmètre n’a pas encore de temps forts', 'matchs du périmètre n’ont pas encore de temps forts')} : ${plural(matches, 'il apparaîtra', 'ils apparaîtront')} après la génération du rejeu.`,
    truncated: 'Le périmètre dépasse la limite de lecture : les matchs les plus anciens ne sont pas listés. Réduire la période.',
    unknownTeammates: (names) =>
      `Coéquipier introuvable : ${names}. La liste n’est pas affichée tant qu’il reste dans la composition.`,
    friendsEmpty: {
      noFriend: 'Aucun ami déclaré : seuls les amis peuvent être ajoutés à la composition.',
      noTeammateFriend: 'Aucun coéquipier n’est ami : seuls les amis peuvent être ajoutés à la composition.',
      unreadable: 'La liste d’amis n’a pas pu être lue.',
      addFriends: 'Ajouter des amis',
    },
  },
  en: {
    tabs: { ariaLabel: 'Media sections', gallery: 'Gallery', highlights: 'Highlights' },
    filterLabels: {
      experience: 'Experience',
      experienceAll: 'All',
      experienceRanked: 'Ranked',
      experienceUnranked: 'Unranked',
      playlists: 'Playlists',
      modes: 'Modes',
      reset: 'Reset filters',
    },
    sessions: 'Sessions',
    columns: {
      moment: 'Moment',
      momentHelp: 'Start of the moment, on the match clock.',
      kind: 'Type',
      player: 'Player',
      clip: 'Clip',
      clipHelp: 'Length of the clip this moment would give.',
      viewInReplay: 'View in replay',
    },
    count: (moments, matches) =>
      `${moments} ${plural(moments, 'highlight', 'highlights')} in ${matches} ${plural(matches, 'match', 'matches')}`,
    loading: 'Loading…',
    error: 'Highlights could not be read.',
    emptyNone: {
      title: 'No highlight detected',
      description: 'Moments appear here after a session is synced, once the replays of its matches are generated.',
    },
    emptyFiltered: {
      title: 'No moment with these filters',
      description: 'Widen the period, the sessions or the players.',
    },
    awaiting: (matches) =>
      `${matches} ${plural(matches, 'match in the scope has', 'matches in the scope have')} no highlights yet: they will appear once the replay is generated.`,
    truncated: 'The scope is larger than the reading limit: the oldest matches are not listed. Narrow the period.',
    unknownTeammates: (names) =>
      `Teammate not found: ${names}. The list is not shown while they stay in the composition.`,
    friendsEmpty: {
      noFriend: 'No friend declared: only friends can be added to the composition.',
      noTeammateFriend: 'No teammate is a friend: only friends can be added to the composition.',
      unreadable: 'The friends list could not be read.',
      addFriends: 'Add friends',
    },
  },
}
