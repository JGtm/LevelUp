/**
 * ficheParts — LES PIÈCES COMMUNES DES SECTIONS DE LA FICHE : la section et son titre, la capsule « estimation »,
 * la liste libellé / valeur et sa petite note, et le cadre pointillé d'une section sans donnée. Des composants de rendu, sans lecture : ce que la section écrit lui
 * est donné. Les cotes sont `COTES_FICHE_INSTANT`.
 *
 * L'ENCRE : libellés et notes en encre discrète, valeurs en encre du thème, filets à la bordure. LA COULEUR NE SERT QUE LES
 * PAIRES OPPOSÉES (infligés / subis, boucliers brisés / recharges et leur différentiel, némésis / souffre-douleur) : vert pour
 * le favorable, rouge pour le défavorable, bleu quand les deux se valent (`Toned`, `model/ficheTone`, jetons `divergent-*`). Tout le
 * reste est neutre. Aucun littéral de couleur.
 */
import type { CSSProperties, ReactNode } from 'react'

import { COTES_FICHE_INSTANT as C } from '../../model/cotesFicheInstant'
import { pairTones, toneInk, type Tone } from '../../model/ficheTone'

/** Une valeur d'une paire opposée, à l'encre de son ton. */
export function Toned({ tone, children }: { tone: Tone; children: ReactNode }) {
  return (
    <span data-fiche-ton={tone} style={{ color: toneInk(tone) }}>
      {children}
    </span>
  )
}

/** Les deux formes de titre : le titre d'une section (`sub`), et celui d'un groupe séparé par un filet (`groupe`, en capitales). */
type TitleKind = 'sub' | 'groupe'

export interface FicheSectionProps {
  title: string
  /** Un mot à côté du titre : la capsule « estimation », ou l'instant lu d'un groupe. */
  aside?: ReactNode
  kind?: TitleKind
  children: ReactNode
}

const TITLE_STYLE: Record<TitleKind, CSSProperties> = {
  sub: { fontSize: C.section.titrePx },
  groupe: { fontSize: C.section.titreGroupePx },
}

const TITLE_CLASS: Record<TitleKind, string> = {
  sub: 'font-semibold text-foreground',
  groupe: 'font-semibold uppercase tracking-[.2px] text-muted-foreground',
}

/**
 * Une section de la fiche : son titre (et ce qui le suit), puis ses lignes. Un groupe est séparé de ce qui
 * précède par un filet.
 */
export function FicheSection({ title, aside, kind = 'sub', children }: FicheSectionProps) {
  const section = (
    <section aria-label={title} className="flex flex-col" style={{ gap: C.section.ecartPx }}>
      <div className="flex items-baseline" style={{ gap: C.section.titreEcartPx }}>
        <span className={TITLE_CLASS[kind]} style={TITLE_STYLE[kind]}>
          {title}
        </span>
        {aside}
      </div>
      {children}
    </section>
  )
  if (kind === 'sub') return section
  return (
    <div className="border-t border-border" style={{ paddingTop: C.section.groupeMargeHautePx }}>
      {section}
    </div>
  )
}

/** La capsule « estimation » : un mot encadré, à côté d'un titre ou d'une ligne. */
export function EstimateCapsule({ text, hint }: { text: string; hint: string }) {
  return (
    <span
      title={hint}
      className="inline-grid place-items-center self-center border border-border font-normal normal-case text-muted-foreground"
      style={{
        height: C.capsule.hauteurPx,
        paddingInline: C.capsule.margeIntPx,
        borderRadius: C.capsule.rayonPx,
        fontSize: C.capsule.taillePx,
      }}
    >
      {text}
    </span>
  )
}

/** Le texte discret qui suit une valeur (« · 2e sur 8 », « · 61 / 142 »). */
export function Note({ children }: { children: ReactNode }) {
  return <small className="font-normal text-muted-foreground"> · {children}</small>
}

/** Le cadre pointillé d'une section qui n'a rien à écrire : un texte court, jamais un zéro inventé. */
export function FicheEmpty({ text }: { text: string }) {
  return <p className="rounded border border-dashed border-border px-2 py-1.5 text-muted-foreground">{text}</p>
}

/**
 * La liste libellé à gauche, valeur à droite. Ses lignes sont des `FicheRow`. Par défaut la valeur tient sur une ligne
 * (colonne `auto`) ; avec `wrap`, le libellé garde sa largeur et la valeur passe sur plusieurs lignes dans la place
 * qui reste, pour un texte long qui ne doit pas recouvrir les libellés.
 */
export function FicheRows({ children, wrap = false }: { children: ReactNode; wrap?: boolean }) {
  return (
    <dl
      className={wrap ? 'grid [&_dd]:min-w-0 [&_dd]:break-words' : 'grid'}
      style={{
        gridTemplateColumns: wrap ? 'auto minmax(0, 1fr)' : 'minmax(0, 1fr) auto',
        rowGap: C.ligne.ecartRangeesPx,
        columnGap: C.ligne.ecartColonnesPx,
        fontSize: C.ligne.taillePx,
      }}
    >
      {children}
    </dl>
  )
}

export function FicheRow({ label, aside, children, title }: {
  label: string
  /** Ce qui suit le libellé : la capsule « estimation » d'une ligne. */
  aside?: ReactNode
  children: ReactNode
  title?: string
}) {
  return (
    <>
      <dt className="flex items-center text-muted-foreground" style={{ gap: C.ligne.ecartLibellePx }}>
        {label}
        {aside}
      </dt>
      <dd className="text-right text-foreground tabular-nums" title={title}>
        {children}
      </dd>
    </>
  )
}

/**
 * La barre d'équilibre sous une paire opposée : deux segments de largeur proportionnelle (le favorable à gauche), séparés d'un
 * petit écart, sur toute la largeur de la liste. Bleue des deux côtés à l'égalité. Un côté à zéro garde une largeur minimale :
 * la barre se lit toujours en deux parts. Le nom accessible dit les deux valeurs, déjà écrites.
 */
export function FicheBalance({ favorable, unfavorable, label }: { favorable: number; unfavorable: number; label: string }) {
  const E = C.equilibre
  const [tonePos, toneNeg] = pairTones(favorable, unfavorable)
  return (
    <dd className="m-0" style={{ gridColumn: '1 / -1' }}>
      <div
        role="img"
        aria-label={label}
        data-fiche-equilibre=""
        className="flex overflow-hidden"
        style={{ height: E.hauteurPx, borderRadius: E.rayonPx, gap: E.ecartPx, background: `color-mix(in srgb, var(--foreground) ${E.pistePct}%, transparent)` }}
      >
        <i className="block h-full" style={{ flex: Math.max(favorable, 1), minWidth: E.minPx, background: toneInk(tonePos) }} />
        <i className="block h-full" style={{ flex: Math.max(unfavorable, 1), minWidth: E.minPx, background: toneInk(toneNeg) }} />
      </div>
    </dd>
  )
}
