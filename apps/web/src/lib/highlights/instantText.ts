/**
 * instantText — les textes des colonnes « à l'instant » des tableaux de temps forts (onglet Médias et page du
 * match). Un dictionnaire par langue, typé `Record<Locale, …>` : une langue de `config/locales.toml` manquante
 * ne compile pas. Les noms des colonnes sont ceux du tableau de l'Explorer (Score, Dominance, F, D, A, FDA).
 */
import type { Locale } from '@/lib/i18n/locale'

export interface InstantText {
  /** Seconde ligne de chaque en-tête : dit que la valeur est celle du début du moment, pas de la fin du match. */
  atMoment: string
  score: { name: string; help: string }
  gap: { name: string; help: string }
  alive: { name: string; help: string }
  dominance: { name: string; help: string; own: string; opponent: string; tie: string }
  clock: { name: string; help: string }
  kills: { name: string; help: string }
  deaths: { name: string; help: string }
  assists: { name: string; help: string }
  fda: { name: string; help: string }
  streak: { name: string; help: string }
}

export const INSTANT_TEXT: Record<Locale, InstantText> = {
  fr: {
    atMoment: 'à l’instant',
    score: {
      name: 'Score',
      help: 'Score du match au début du moment : l’équipe du joueur, puis l’équipe adverse.',
    },
    gap: {
      name: 'Écart',
      help: 'Écart de score au début du moment, du point de vue de l’équipe du joueur : positif quand elle mène.',
    },
    alive: {
      name: 'En vie',
      help: 'Joueurs en vie au début du moment : l’équipe du joueur, puis l’équipe adverse (la mieux fournie s’il y en a plusieurs). Bots compris.',
    },
    dominance: {
      name: 'Dominance',
      help: 'Équipe qui a le plus de frags au début du moment : celle du joueur, l’équipe adverse, ou égalité.',
      own: 'Équipe',
      opponent: 'Adverse',
      tie: 'Égalité',
    },
    clock: {
      name: 'Temps restant',
      help: 'Temps restant au chrono de la manche au début du moment. « - » quand le mode n’a pas de limite de temps.',
    },
    kills: { name: 'F', help: 'Frags du joueur depuis le début du match, au début du moment.' },
    deaths: { name: 'D', help: 'Morts du joueur depuis le début du match, au début du moment.' },
    assists: { name: 'A', help: 'Assistances du joueur depuis le début du match, au début du moment.' },
    fda: {
      name: 'FDA',
      help: 'FDA du joueur au début du moment : (frags + assistances/3) − morts, depuis le début du match.',
    },
    streak: {
      name: 'Série',
      help: 'Éliminations du joueur depuis sa dernière mort, au début du moment.',
    },
  },
  en: {
    atMoment: 'at the time',
    score: {
      name: 'Score',
      help: 'Match score at the start of the moment: the player’s team, then the opposing team.',
    },
    gap: {
      name: 'Margin',
      help: 'Score margin at the start of the moment, from the player’s team: positive when it leads.',
    },
    alive: {
      name: 'Alive',
      help: 'Players alive at the start of the moment: the player’s team, then the opposing team (the best-staffed one if there are several). Bots included.',
    },
    dominance: {
      name: 'Dominance',
      help: 'Team with the most kills at the start of the moment: the player’s, the opposing team, or tied.',
      own: 'Team',
      opponent: 'Opponent',
      tie: 'Tied',
    },
    clock: {
      name: 'Time left',
      help: 'Time left on the round clock at the start of the moment. “-” when the mode has no time limit.',
    },
    kills: { name: 'K', help: 'The player’s kills since the start of the match, at the start of the moment.' },
    deaths: { name: 'D', help: 'The player’s deaths since the start of the match, at the start of the moment.' },
    assists: { name: 'A', help: 'The player’s assists since the start of the match, at the start of the moment.' },
    fda: {
      name: 'KDA',
      help: 'The player’s KDA at the start of the moment: (kills + assists/3) − deaths, since the start of the match.',
    },
    streak: {
      name: 'Streak',
      help: 'The player’s kills since their last death, at the start of the moment.',
    },
  },
}
