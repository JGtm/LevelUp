/**
 * respawnForecast.i18n.ts — LES TEXTES DE LA PROBABILITÉ DE RÉAPPARITION du rejeu : l'interrupteur du
 * groupe « Vies » du panneau de la vue, et ce que le calque écrit sur la carte (puce du compte à
 * rebours, étiquettes de zone, étiquette d'apparition, légende).
 *
 * « PROBABILITÉ », JAMAIS « PRÉVISION » : le calque ne prédit rien du match affiché (le modèle ne le
 * connaît pas, il a appris sur les autres), il dit où un joueur mort avait le plus de chances de
 * réapparaître. Un sous-dictionnaire à part, comme `lives.i18n.ts` : `fr.ts` et `en.ts` sont au plafond
 * de taille. Servis par `REPLAY_TEXT[locale].respawnForecast`, parité tenue par `satisfies`.
 */
import type { ForecastDraw, ForecastRefusalReason } from '../model/respawnForecast.logic'

export interface RespawnForecastText {
  /** Libellé de l'interrupteur du panneau et titre de la légende. */
  title: string
  /** Ce que le calque montre, en une phrase (infobulle de l'interrupteur). */
  hint: string
  /** Le choix « Dessin » du panneau : son libellé, ses options et leur explication. */
  drawLabel: string
  draw: Record<ForecastDraw, string>
  drawHint: Record<ForecastDraw, string>
  /** Puce posée sur l'anneau du compte à rebours : le joueur et le temps restant. */
  chipFmt: (name: string, seconds: number) => string
  /** « 2e choix » : le rang du point réel parmi les zones. */
  rankFmt: (rank: number) => string
  /** Une part de moins d'un pour cent. */
  lessThanOnePercent: string
  /** Légende, compte à rebours : « X réapparaît dans N s ». */
  legendCountdownFmt: (name: string, seconds: number) => string
  /** Légende et étiquette d'apparition, point réel dans une zone nommée : « X apparu en Zone ». */
  appearedInFmt: (name: string, zone: string) => string
  /** Point réel hors de toute zone nommée : « X apparu hors zone nommée ». */
  appearedOutsideFmt: (name: string) => string
  /** Second texte de l'étiquette d'apparition : le rang et la probabilité de la zone, ou son absence des zones probables. */
  appearedRankFmt: (rank: string, share: string) => string
  appearedUnlikely: string
  /** Légende : ce que les disques et la teinte disent, et la fréquence de mise à jour. */
  legendPoints: string
  legendTintUnderPoints: string
  legendScale: string
  legendFooter: string
  /**
   * Pourquoi aucune probabilité n'est servie : le repli quand la réponse ne porte pas de `message`, une
   * phrase par raison du serveur, et une phrase pour une raison que ce client ne connaît pas encore.
   */
  refusal: { byReason: Record<ForecastRefusalReason, string>; unknown: string }
}

export const FR_RESPAWN_FORECAST = {
  title: 'Probabilité de réapparition',
  drawLabel: 'Dessin',
  draw: { both: 'Teintes et points', zones: 'Teintes', points: 'Points' },
  drawHint: {
    both: 'Zones teintées et points pesés par-dessus.',
    zones: 'Seulement la teinte des zones.',
    points: 'Seulement les points de réapparition.',
  },
  hint: 'Les zones où un joueur mort peut réapparaître, pendant son compte à rebours.',
  chipFmt: (name, seconds) => `${name} · ${seconds} s`,
  rankFmt: (rank) => (rank === 1 ? '1er choix' : `${rank}e choix`),
  lessThanOnePercent: '< 1 %',
  legendCountdownFmt: (name, seconds) => `${name} réapparaît dans ${seconds} s`,
  appearedInFmt: (name, zone) => `${name} apparu en ${zone}`,
  appearedOutsideFmt: (name) => `${name} apparu hors zone nommée`,
  appearedRankFmt: (rank, share) => `${rank} · ${share}`,
  appearedUnlikely: 'hors des zones probables',
  legendPoints: 'Disque : probabilité du point · étiquette : somme de la zone',
  legendTintUnderPoints: 'Teinte légère : probabilité de la zone',
  legendScale: 'Teinte : probabilité de la zone',
  legendFooter: 'Mise à jour chaque seconde',
  refusal: {
    byReason: {
      no_model: 'Le modèle de probabilité de réapparition n’est pas disponible.',
      map_unknown: 'La carte de ce match n’est pas connue : aucune probabilité de réapparition.',
      not_enough_matches: 'Pas assez de matchs sur cette carte pour estimer la probabilité de réapparition.',
      no_zone: 'Cette carte n’a pas de zones nommées : aucune probabilité de réapparition.',
      no_respawn: 'Ce match n’a aucune réapparition à analyser.',
    },
    unknown: 'La probabilité de réapparition n’est pas disponible pour ce match.',
  },
} satisfies RespawnForecastText

/** « 1st », « 2nd », « 3rd », « 4th », « 11th »… */
function englishOrdinal(n: number): string {
  const tens = n % 100
  if (tens >= 11 && tens <= 13) return `${n}th`
  switch (n % 10) {
    case 1:
      return `${n}st`
    case 2:
      return `${n}nd`
    case 3:
      return `${n}rd`
    default:
      return `${n}th`
  }
}

export const EN_RESPAWN_FORECAST = {
  title: 'Respawn probability',
  drawLabel: 'Drawing',
  draw: { both: 'Tints and points', zones: 'Tints', points: 'Points' },
  drawHint: {
    both: 'Tinted zones with weighted points over them.',
    zones: 'Only the tint of the zones.',
    points: 'Only the respawn points.',
  },
  hint: 'The zones where a dead player may respawn, during their countdown.',
  chipFmt: (name, seconds) => `${name} · ${seconds} s`,
  rankFmt: (rank) => `${englishOrdinal(rank)} choice`,
  lessThanOnePercent: '< 1%',
  legendCountdownFmt: (name, seconds) => `${name} respawns in ${seconds} s`,
  appearedInFmt: (name, zone) => `${name} respawned in ${zone}`,
  appearedOutsideFmt: (name) => `${name} respawned outside any named zone`,
  appearedRankFmt: (rank, share) => `${rank} · ${share}`,
  appearedUnlikely: 'outside the likely zones',
  legendPoints: 'Disc: point probability · label: zone total',
  legendTintUnderPoints: 'Light tint: zone probability',
  legendScale: 'Tint: zone probability',
  legendFooter: 'Updated every second',
  refusal: {
    byReason: {
      no_model: 'The respawn probability model is not available.',
      map_unknown: 'The map of this match is not known: no respawn probability.',
      not_enough_matches: 'Not enough matches on this map to estimate the respawn probability.',
      no_zone: 'This map has no named zones: no respawn probability.',
      no_respawn: 'This match has no respawn to analyse.',
    },
    unknown: 'The respawn probability is not available for this match.',
  },
} satisfies RespawnForecastText
