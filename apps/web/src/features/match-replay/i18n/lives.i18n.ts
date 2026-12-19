/**
 * lives.i18n.ts — LES TEXTES DES TRACES DES VIES du panneau de la vue du rejeu : le contrat (`LivesText`) et ses deux
 * langues. Trois calques (apparitions, morts, tueurs) et deux affinages communs (qui, quand).
 *
 * UN SOUS-DICTIONNAIRE À PART, comme `playerPanel.i18n.ts` : `fr.ts` et `en.ts` sont au plafond de taille du dépôt, et ces
 * textes forment un tout. Servis par `REPLAY_TEXT[locale].lives` ; la parité FR/EN est tenue par le typage
 * (`satisfies LivesText` dans chaque langue).
 */
import type { LivesWhen, LivesWho } from '../model/livesMarks'

export interface LivesText {
  layerSpawns: string
  layerSpawnsHint: string
  layerDeaths: string
  layerDeathsHint: string
  layerKillers: string
  layerKillersHint: string
  /** Les deux affinages communs : leur libellé, leurs options et leur explication. */
  whoLabel: string
  who: Record<LivesWho, string>
  whoHint: Record<LivesWho, string>
  whenLabel: string
  when: Record<LivesWhen, string>
  whenHint: Record<LivesWhen, string>
}

export const FR_LIVES = {
  layerSpawns: 'Apparitions',
  layerSpawnsHint: 'Une goutte à chaque apparition, dans le sens du regard.',
  layerDeaths: 'Morts',
  layerDeathsHint: 'Une croix à chaque mort.',
  layerKillers: 'Tueurs',
  layerKillersHint: 'Un triangle au tueur, avec un trait vers la victime.',
  whoLabel: 'Qui',
  who: { all: 'Tous', team: 'Mon équipe', followed: 'Point de vue' },
  whoHint: {
    all: 'Les traces de tous les joueurs.',
    team: 'Les joueurs de l’équipe du point de vue.',
    followed: 'Seulement le joueur du point de vue.',
  },
  whenLabel: 'Quand',
  when: { all: 'Toute la partie', sofar: 'Jusqu’ici' },
  whenHint: {
    all: 'Les traces de la partie entière.',
    sofar: 'Seulement ce qui précède l’image lue.',
  },
} satisfies LivesText

export const EN_LIVES = {
  layerSpawns: 'Spawns',
  layerSpawnsHint: 'A drop at each spawn, pointing where the player looked.',
  layerDeaths: 'Deaths',
  layerDeathsHint: 'A cross at each death.',
  layerKillers: 'Killers',
  layerKillersHint: 'A triangle at the killer, with a line to the victim.',
  whoLabel: 'Who',
  who: { all: 'Everyone', team: 'My team', followed: 'Viewpoint' },
  whoHint: {
    all: 'Everyone’s traces.',
    team: 'The viewpoint team’s players.',
    followed: 'Only the viewpoint player.',
  },
  whenLabel: 'When',
  when: { all: 'Whole match', sofar: 'So far' },
  whenHint: {
    all: 'The whole match.',
    sofar: 'Only what came before the displayed frame.',
  },
} satisfies LivesText
