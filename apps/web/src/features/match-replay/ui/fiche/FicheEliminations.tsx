/**
 * FicheEliminations — « ÉLIMINATIONS PAR ARME » : UN tableau, par classe puis par arme, à trois colonnes — à l'instant,
 * part, match.
 *
 * LES CLASSES SONT CELLES DE L'APPLICATION : mêmes jetons (`frag-*`, via `fragClassCssVar`) et mêmes libellés
 * (`frags.class.*`) que la page Synthèse, « Lourde » comprise. Les éliminations sans classe établie forment la
 * dernière ligne, au libellé et au jeton neutre de la classe « non attribuée » : aucune couleur de classe n'est
 * inventée pour elles. Le tableau existe dès que le match compte une élimination, à zéro mesuré. Une part n'est écrite
 * que quand elle existe. Sans élimination au match, la section s'écrit avec son texte dans un cadre pointillé.
 *
 * Le rendu ne lit rien : les lignes lui sont données (`KillsView`).
 */
import { Fragment } from 'react'

import { fragClassCssVar, type FragClassKey } from '@/lib/accessibility/scales/fragClass'
import { formatMessage } from '@/lib/i18n/format'
import { fragsManifest } from '@/lib/i18n/generated/frags'

import { REPLAY_TEXT, type ReplayLocale } from '../../i18n/i18n'
import { COTES_FICHE_INSTANT } from '../../model/cotesFicheInstant'
import { formatCount, formatPercent } from '../../model/ficheFormat'
import type { KillsView } from '../../model/playerInstantView'
import { FicheEmpty, FicheSection } from './ficheParts'

const C = COTES_FICHE_INSTANT.tableauKills

/** Le libellé d'une classe : celui du manifeste de l'application. */
function classLabel(classKey: FragClassKey, locale: ReplayLocale): string {
  return formatMessage(fragsManifest, `frags.class.${classKey}` as never, locale)
}

const ROW_STYLE = { gridTemplateColumns: C.colonnes, columnGap: C.ecartPx, fontSize: C.taillePx }

/** Une ligne de classe : la pastille de sa couleur, son libellé en gras, ses trois comptes. */
function ClassRow({ classKey, atInstant, share, atMatch, locale }: {
  classKey: FragClassKey
  atInstant: number
  share: number | null
  atMatch: number
  locale: ReplayLocale
}) {
  return (
    <div role="row" className="grid items-center font-semibold text-foreground" style={ROW_STYLE} data-fiche-classe={classKey}>
      <span role="cell" className="flex min-w-0 items-center">
        <i
          aria-hidden
          className="inline-block shrink-0"
          style={{ width: C.pastillePx, height: C.pastillePx, borderRadius: C.pastilleRayonPx, marginRight: C.pastilleEcartPx, background: fragClassCssVar(classKey) }}
        />
        <span className="truncate">{classLabel(classKey, locale)}</span>
      </span>
      <Counts atInstant={atInstant} share={share} atMatch={atMatch} locale={locale} />
    </div>
  )
}

/** Les trois colonnes de chiffres : à l'instant, part (en encre discrète), match. */
function Counts({ atInstant, share, atMatch, locale }: { atInstant: number; share: number | null; atMatch: number; locale: ReplayLocale }) {
  return (
    <>
      <span role="cell" className="text-right tabular-nums">{formatCount(atInstant, locale)}</span>
      <span role="cell" className="text-right tabular-nums text-muted-foreground">
        {share === null ? '' : formatPercent(share * 100, locale)}
      </span>
      <span role="cell" className="text-right tabular-nums">{formatCount(atMatch, locale)}</span>
    </>
  )
}

export function FicheEliminations({ kills, locale }: { kills: KillsView | null; locale: ReplayLocale }) {
  const t = REPLAY_TEXT[locale].playerInstant
  if (kills === null) {
    return (
      <FicheSection title={t.killsByWeapon}>
        <FicheEmpty text={t.empty.eliminations} />
      </FicheSection>
    )
  }
  const u = kills.unclassified
  return (
    <FicheSection title={t.killsByWeapon}>
      <div role="table" aria-label={t.killsByWeapon} className="flex flex-col" style={{ rowGap: COTES_FICHE_INSTANT.section.ecartPx }}>
        <div role="row" className="grid items-center text-muted-foreground" style={{ ...ROW_STYLE, fontSize: C.tailleEntetePx }}>
          <span role="columnheader" />
          <span role="columnheader" className="text-right">{t.now}</span>
          <span role="columnheader" className="text-right">{t.colShare}</span>
          <span role="columnheader" className="text-right">{t.colMatch}</span>
        </div>
        {kills.classes.map((cls) => (
          <Fragment key={cls.classKey}>
            <ClassRow classKey={cls.classKey} atInstant={cls.atInstant} share={cls.share} atMatch={cls.atMatch} locale={locale} />
            {cls.weapons.map((w, i) => (
              <div
                key={`${cls.classKey}-${i}`}
                role="row"
                className="grid items-center text-muted-foreground"
                style={{ ...ROW_STYLE, fontSize: C.tailleArmePx, paddingLeft: C.armeRetraitPx }}
              >
                <span role="cell" className="truncate">{w.name ?? t.unnamedWeapon}</span>
                <Counts atInstant={w.atInstant} share={w.share} atMatch={w.atMatch} locale={locale} />
              </div>
            ))}
          </Fragment>
        ))}
        {u && <ClassRow classKey="unattributed" atInstant={u.atInstant} share={u.share} atMatch={u.atMatch} locale={locale} />}
      </div>
    </FicheSection>
  )
}
