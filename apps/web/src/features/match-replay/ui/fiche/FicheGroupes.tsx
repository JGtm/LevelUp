/**
 * FicheGroupes — LES DEUX GROUPES DU BAS DE LA FICHE, séparés d'un filet : « TOTAUX DU MATCH » (les chiffres
 * officiels de fin de match lus sur la feuille : précision, dégâts, score, éliminations à la tête — pas d'armes,
 * elles sont dans le tableau des éliminations) et « GESTES » (temps cumulé de sprint et de déplacement, sauts, accroupissements, coups de mêlée,
 * lancers de grenades, rechargements, avec l'instant lu à côté du titre).
 *
 * Une valeur que la feuille ou le film ne donne pas n'a pas de ligne ; le zéro d'un geste non plus. Un groupe sans
 * aucune ligne s'écrit avec son texte dans un cadre pointillé. Le rendu ne lit rien.
 */
import { REPLAY_TEXT, type ReplayLocale } from '../../i18n/i18n'
import { formatCount, formatDuration, formatPercent } from '../../model/ficheFormat'
import type { GesturesView } from '../../model/playerInstantView'
import type { PlayerMatchTotals } from '../../model/playerMatchTotals'
import { EstimateCapsule, FicheEmpty, FicheRow, FicheRows, FicheSection, Note } from './ficheParts'

export function FicheTotaux({ totals, locale }: { totals: PlayerMatchTotals | null; locale: ReplayLocale }) {
  const t = REPLAY_TEXT[locale].playerInstant
  if (totals === null) {
    return (
      <FicheSection title={t.matchTotals} kind="groupe">
        <FicheEmpty text={t.empty.totals} />
      </FicheSection>
    )
  }
  const count = (n: number) => formatCount(n, locale)
  const { accuracy, damage } = totals
  return (
    <FicheSection title={t.matchTotals} kind="groupe">
      <FicheRows>
        {accuracy && (
          <FicheRow label={t.shotAccuracy}>
            {formatPercent(accuracy.pct, locale)}
            {accuracy.hit !== null && (
              <Note>
                {count(accuracy.hit)} / {count(accuracy.fired)}
              </Note>
            )}
          </FicheRow>
        )}
        {damage && (
          <FicheRow label={t.damageDealtTaken}>
            {count(damage.dealt)} / {count(damage.taken)}
          </FicheRow>
        )}
        {totals.score !== null && <FicheRow label={t.score}>{count(totals.score)}</FicheRow>}
        {totals.headshotKills !== null && <FicheRow label={t.headshotKills}>{count(totals.headshotKills)}</FicheRow>}
      </FicheRows>
    </FicheSection>
  )
}

/** Les lignes de gestes : une par valeur que le film établit. */
function GestesRows({ gestures, locale }: { gestures: GesturesView; locale: ReplayLocale }) {
  const t = REPLAY_TEXT[locale].playerInstant
  return (
    <FicheRows>
      {gestures.sprintMs !== null && <FicheRow label={t.sprintTotal}>{formatDuration(gestures.sprintMs)}</FicheRow>}
      {gestures.moveMs !== null && (
        <FicheRow
          label={t.moveTotal}
          aside={gestures.moveEstimated ? <EstimateCapsule text={t.estimate} hint={t.moveHint} /> : undefined}
        >
          {formatDuration(gestures.moveMs)}
        </FicheRow>
      )}
      {gestures.jumps !== null && (
        <FicheRow
          label={t.jumps}
          aside={gestures.jumpsEstimated ? <EstimateCapsule text={t.estimate} hint={t.estimateHint} /> : undefined}
        >
          {formatCount(gestures.jumps, locale)}
        </FicheRow>
      )}
      {gestures.crouches !== null && <FicheRow label={t.crouches}>{formatCount(gestures.crouches, locale)}</FicheRow>}
      {gestures.melee !== null && (
        <FicheRow label={t.melee} aside={gestures.gesturesMinimum ? <EstimateCapsule text={t.estimate} hint={t.gesturesHint} /> : undefined}>
          {formatCount(gestures.melee, locale)}
        </FicheRow>
      )}
      {gestures.throwStarts !== null && (
        <FicheRow label={t.throwStarts} aside={gestures.gesturesMinimum ? <EstimateCapsule text={t.estimate} hint={t.gesturesHint} /> : undefined}>
          {formatCount(gestures.throwStarts, locale)}
        </FicheRow>
      )}
      {gestures.reloads !== null && (
        <FicheRow
          label={t.reloads}
          aside={gestures.reloadsMinimum ? <EstimateCapsule text={t.estimate} hint={t.reloadsHint} /> : undefined}
        >
          {formatCount(gestures.reloads, locale)}
        </FicheRow>
      )}
    </FicheRows>
  )
}

export function FicheGestes({ gestures, clock, locale }: { gestures: GesturesView | null; clock: string; locale: ReplayLocale }) {
  const t = REPLAY_TEXT[locale].playerInstant
  return (
    <FicheSection
      title={t.gestures}
      kind="groupe"
      aside={<small className="font-normal normal-case tabular-nums text-muted-foreground">{clock}</small>}
    >
      {gestures === null ? <FicheEmpty text={t.empty.gestures} /> : <GestesRows gestures={gestures} locale={locale} />}
    </FicheSection>
  )
}
