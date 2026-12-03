/**
 * edgeLabelPlacement — OÙ SE POSENT LES ÉTIQUETTES DES FLÈCHES DE BORD. LOGIQUE PURE : des boîtes centrées sur leur ancre en
 * entrée (l'ancre est à 14 px en dedans d'une flèche elle-même à 16 px du bord : une étiquette plus large que cela sort du
 * canevas), des boîtes entières et séparées en sortie.
 *
 * Deux temps : chaque boîte est ramenée dans le canevas (marge `pad`) ; puis les boîtes qui se touchent sont écartées dans le
 * sens vertical, une passe vers le bas puis, si le bas manque, une passe vers le haut. Une boîte qui ne tient nulle part (canevas
 * plus étroit qu'elle) se colle au bord gauche : le dessin la rognera, mais elle n'en recouvre aucune autre.
 */

/** Une boîte de toile : coin haut gauche, largeur, hauteur (pixels de toile). */
export interface EdgeBox {
  x: number
  y: number
  w: number
  h: number
}

const clamp = (v: number, lo: number, hi: number): number => Math.min(Math.max(v, lo), Math.max(hi, lo))

const overlapsX = (a: EdgeBox, b: EdgeBox): boolean => Math.min(a.x + a.w, b.x + b.w) - Math.max(a.x, b.x) > 0

/**
 * placeEdgeLabels rend, dans l'ordre des entrées, les boîtes ramenées dans le canevas de `size` à `pad` du bord, puis séparées
 * d'au moins `gap` quand elles se recouvrent en largeur.
 */
export function placeEdgeLabels(
  boxes: readonly EdgeBox[],
  size: { width: number; height: number },
  pad: number,
  gap: number,
): EdgeBox[] {
  const out = boxes.map((b) => ({
    ...b,
    x: clamp(b.x, pad, size.width - pad - b.w),
    y: clamp(b.y, pad, size.height - pad - b.h),
  }))
  separate(out, 1, size, pad, gap)
  if (out.some((b) => b.y + b.h > size.height - pad)) separate(out, -1, size, pad, gap)
  return out
}

/**
 * Une passe de séparation. `dir` 1 : du haut vers le bas, chaque boîte descend sous celles, déjà posées, qu'elle recouvre en
 * largeur, quitte à sortir par le bas. `dir` -1 : du bas vers le haut, chaque boîte est tenue dans le canevas puis monte au-dessus
 * d'elles : c'est la passe qui ramène celles que la première a poussées hors du canevas.
 */
function separate(out: EdgeBox[], dir: 1 | -1, size: { width: number; height: number }, pad: number, gap: number): void {
  const order = out.map((_, i) => i).sort((i, j) => dir * (out[i].y - out[j].y) || i - j)
  const placed: number[] = []
  for (const i of order) {
    const b = out[i]
    const keep = (y: number): number => (dir === 1 ? y : clamp(y, pad, size.height - pad - b.h))
    b.y = keep(b.y)
    for (let guard = 0; guard <= placed.length; guard++) {
      const hit = placed.find((j) => overlapsX(b, out[j]) && b.y < out[j].y + out[j].h + gap && out[j].y < b.y + b.h + gap)
      if (hit === undefined) break
      b.y = keep(dir === 1 ? out[hit].y + out[hit].h + gap : out[hit].y - b.h - gap)
    }
    placed.push(i)
  }
}
