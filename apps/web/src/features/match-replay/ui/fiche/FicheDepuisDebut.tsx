/**
 * FicheDepuisDebut — « DEPUIS LE DÉBUT DU MATCH » : ce que le joueur a fait jusqu'à l'instant lu, une ligne par
 * valeur. FDA (la valeur du jeu, jamais un quotient), séries, tirs à la tête, éliminations parfaites,
 * réapparitions, vie en cours et moyenne des vies, boucliers brisés, recharges complètes et leur différentiel
 * (chacun suivi de son total du match), score et place dans le lobby.
 *
 * LA COULEUR NE SERT QUE LA PAIRE OPPOSÉE DU BOUCLIER : boucliers brisés en rouge, recharges complètes en vert, différentiel
 * selon son signe (vert, rouge, bleu à zéro) ; le total du match qui les suit et toutes les autres lignes restent neutres.
 *
 * Une valeur que la lecture ne donne pas n'a pas de ligne : ni tiret ni texte de remplacement. Sans aucune valeur, la
 * section s'écrit quand même, avec son texte dans un cadre pointillé. Le rendu ne lit rien.
 */
import type { ReactNode } from 'react'

import { formatKDA } from '@/lib/formatters/number'

import { REPLAY_TEXT, type ReplayLocale } from '../../i18n/i18n'
import { formatCount, formatDifferential, formatDuration } from '../../model/ficheFormat'
import type { SinceView } from '../../model/playerInstantView'
import { signTone, type Tone } from '../../model/ficheTone'
import { FicheEmpty, FicheRow, FicheRows, FicheSection, Note, Toned } from './ficheParts'

/** Une ligne à écrire quand sa valeur existe ; `null` sinon. */
function when<T>(value: T | null, write: (v: T) => ReactNode): ReactNode | null {
  return value === null ? null : write(value)
}

export function FicheDepuisDebut({ since, locale }: { since: SinceView | null; locale: ReplayLocale }) {
  const t = REPLAY_TEXT[locale].playerInstant
  if (since === null) {
    return (
      <FicheSection title={t.sinceStart}>
        <FicheEmpty text={t.empty.since} />
      </FicheSection>
    )
  }
  const count = (n: number) => formatCount(n, locale)
  /** La valeur à l'instant, à l'encre de son ton, suivie du total du match en texte discret (comme la place suit le score). */
  const withMatchTotal = (tone: Tone, atInstant: string, atMatch: string) => (
    <>
      <Toned tone={tone}>{atInstant}</Toned>
      <Note>{t.matchTotalFmt(atMatch)}</Note>
    </>
  )
  const rows: [string, ReactNode | null][] = [
    [t.fda, when(since.fda, (v) => formatKDA(v, locale))],
    [t.currentStreak, when(since.currentStreak, count)],
    [t.bestStreak, when(since.bestStreak, count)],
    [t.headshots, when(since.headshots, count)],
    [t.perfects, when(since.perfects, count)],
    [t.respawns, when(since.respawns, count)],
    [t.currentLife, when(since.currentLifeMs, formatDuration)],
    [t.averageLife, when(since.averageLifeMs, formatDuration)],
    [t.shieldsBroken, when(since.shield, (s) => withMatchTotal('negative', count(s.breaks), count(s.matchBreaks)))],
    [t.shieldRecharges, when(since.shield, (s) => withMatchTotal('positive', count(s.recharges), count(s.matchRecharges)))],
    [
      t.shieldDifferential,
      when(since.shield, (s) =>
        withMatchTotal(signTone(s.differential), formatDifferential(s.differential), formatDifferential(s.matchDifferential)),
      ),
    ],
    [
      t.score,
      when(since.score, (v) => (
        <>
          {count(v)}
          {since.rank && <Note>{t.rankFmt(since.rank.place, since.rank.of)}</Note>}
        </>
      )),
    ],
  ]
  return (
    <FicheSection title={t.sinceStart}>
      <FicheRows>
        {rows.map(([label, value]) =>
          value === null ? null : (
            <FicheRow key={label} label={label}>
              {value}
            </FicheRow>
          ),
        )}
      </FicheRows>
    </FicheSection>
  )
}
