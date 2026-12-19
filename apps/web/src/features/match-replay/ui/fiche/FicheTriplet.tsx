/**
 * FicheTriplet — LES FRAGS, MORTS ET ASSISTANCES d'un joueur sur une ligne, chacun à la couleur de sa statistique
 * (`stat-kills`, `stat-deaths`, `stat-assists`, la famille des petites fiches et des lignes de la colonne), séparés d'une
 * barre oblique discrète. Un compteur que la lecture ne donne pas s'écrit « ? » (comme sur les lignes), jamais un zéro.
 *
 * Le rendu ne lit rien : l'identité de la fiche et les entrées de la liste des joueurs lui donnent leurs valeurs et leur corps.
 */
import { Fragment } from 'react'

import { tokenCssVar, type SemanticToken } from '@/lib/accessibility/semantic-tokens'

export interface TripletValues {
  kills?: number | null
  deaths?: number | null
  assists?: number | null
}

const PARTS: readonly [keyof TripletValues, SemanticToken][] = [
  ['kills', 'stat-kills'],
  ['deaths', 'stat-deaths'],
  ['assists', 'stat-assists'],
]

export function FicheTriplet({ values, fontPx, separatorMarginPx }: { values: TripletValues; fontPx: number; separatorMarginPx: number }) {
  return (
    <span className="whitespace-nowrap font-mono font-semibold tabular-nums" style={{ fontSize: fontPx }}>
      {PARTS.map(([key, token], i) => (
        <Fragment key={key}>
          {i > 0 && (
            <span className="font-normal text-muted-foreground opacity-60" style={{ marginInline: separatorMarginPx }}>
              /
            </span>
          )}
          <span data-fiche-compteur={key} style={{ color: tokenCssVar(token) }}>
            {values[key] ?? '?'}
          </span>
        </Fragment>
      ))}
    </span>
  )
}
