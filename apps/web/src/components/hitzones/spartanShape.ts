/**
 * spartanShape.ts — LA SILHOUETTE du Spartan de face, en données : tracés des sept zones du contrat, visière,
 * ancres des libellés et boîtes de vue. Recopiés tels quels de la maquette validée (tracés tirés du
 * canal alpha de la silhouette dessinée par le user, pose en A gardée, simplifiés puis mis à l'échelle) :
 * ne pas les redessiner. `spartanShape.test.ts` en garde l'empreinte.
 *
 * Vue de face : le côté droit de la cible est à gauche de l'écran. `left_arm` et `left_leg` sont donc
 * ceux de la cible, dessinés à droite de la figure. Coordonnées d'une figure d'environ 320 de large ;
 * la figure pleine y ajoute une marge de `FIGURE_MARGIN` de chaque côté pour les libellés à filet.
 *
 * L'AFFICHAGE REGROUPE les deux bras et les deux jambes : gauche et droite sont celles de la cible, elles
 * dépendent de son orientation au moment du tir et ne disent rien de la visée. Le contrat garde ses sept
 * zones (`HitZoneKey`, les tracés) ; tout ce qui se lit à l'écran porte une zone affichée (`HitZoneGroup`).
 */

/** Les sept zones du corps de la cible, dans l'ordre du contrat (la huitième, « sans zone », n'a pas de tracé). */
export type HitZoneKey = 'head' | 'chest' | 'pelvis' | 'left_arm' | 'right_arm' | 'left_leg' | 'right_leg'

/** Les cinq zones affichées : les deux bras n'en font qu'une, les deux jambes aussi. */
export type HitZoneGroup = 'head' | 'chest' | 'pelvis' | 'arms' | 'legs'

/** Ordre d'affichage des zones (listes, légendes, barres). */
export const HIT_ZONE_GROUPS: readonly HitZoneGroup[] = ['head', 'chest', 'pelvis', 'arms', 'legs']

/** Zones du contrat que réunit chaque zone affichée : ses touches en sont la somme, ses tracés la réunion. */
export const ZONE_GROUP_MEMBERS: Record<HitZoneGroup, readonly HitZoneKey[]> = {
  head: ['head'],
  chest: ['chest'],
  pelvis: ['pelvis'],
  arms: ['right_arm', 'left_arm'],
  legs: ['right_leg', 'left_leg'],
}

/** Tracés des zones (attribut `d` d'un chemin SVG). */
export const SHAPE: Record<HitZoneKey, string> = {
  head: 'M153.6,10 L166.4,10 L175.2,13.6 L180,20 L182.4,25.6 L182.8,34 L185.5,36.3 L186.3,38.7 L187.1,50.3 L188.7,51.1 L187.1,51.1 L176.4,61.1 L171.6,63.5 L165.6,64.3 L157.2,64.7 L148,63.5 L142.8,60.7 L132.5,51.1 L130.9,51.1 L132.9,50.3 L133.7,37.9 L136.8,34.4 L137.2,26 L139.2,21.2 L144,14 Z',
  chest: 'M128.9,51.5 L132.5,51.5 L137.6,56.3 L136.8,57.9 L138.4,62.7 L143.2,61.1 L148,63.9 L157.2,65.1 L171.6,63.9 L176.8,61.1 L181.2,62.7 L183.2,57.1 L182.4,56.3 L187.1,51.5 L199.9,53.5 L201.1,59.1 L200.3,71.1 L203.9,73.5 L203.9,116.6 L200.7,121.4 L203.9,127.4 L203.9,130.2 L198.7,139.3 L195.5,140.5 L193.1,142.9 L194.7,151.3 L195.1,152.9 L124.5,152.9 L126.5,142.9 L124.5,140.5 L122.1,140.5 L115.7,129.8 L117.7,123 L115.7,120.6 L115.7,73.9 L119.7,71.1 L118.9,59.5 L119.7,53.5 Z',
  pelvis: 'M124.5,153.3 L195.1,153.3 L195.5,154.5 L201.9,155.7 L203.5,159.3 L203.9,168.5 L198.3,175.7 L198.3,177.3 L199.5,180.5 L202.3,181.3 L203.5,183.6 L177.6,183.6 L176.8,185.2 L171.2,202.8 L165.6,214 L160.4,211.6 L157.2,212 L154.4,214 L148.8,203.2 L142.4,183.6 L115.7,183.6 L116.9,181.7 L120.1,180.9 L121.3,176.9 L121.3,175.3 L117.7,172.5 L116.1,169.3 L116.1,159.3 L118.5,155.3 L123.7,154.9 Z',
  left_arm: 'M219.1,76.3 L230.7,82.7 L237,88.6 L237.4,95.4 L243.4,102.2 L245,107 L242.6,115.8 L245,118.6 L245.4,122.2 L247.8,124.2 L250.2,123 L258.2,124.2 L261.8,125.8 L273.8,134.1 L278.2,138.1 L282.2,143.7 L288.5,149.7 L295.3,154.1 L302.5,161.3 L302.5,166.1 L308.9,177.7 L308.9,185.6 L307.7,190 L306.5,190.4 L303.3,188.8 L301.7,185.2 L298.1,183.6 L297.3,174.9 L290.5,170.1 L286.5,168.5 L284.1,169.7 L283,173.7 L280.6,173.3 L278.2,166.1 L270.6,159.7 L263,156.1 L257.4,156.5 L247,151.7 L239.4,144.9 L236.2,138.5 L234.2,137.3 L230.3,138.1 L224.3,134.1 L209.1,121.8 L204.3,116.6 L204.3,78.3 L213.9,83.1 Z',
  right_arm: 'M100.1,76.7 L105.3,83.1 L115.3,78.7 L115.3,120.2 L114.1,119.4 L108.1,123 L100.1,130.6 L89.7,137.7 L85.4,137.3 L83,139.3 L80.2,144.9 L69.4,153.7 L64.2,155.7 L57,156.1 L49.4,158.9 L47,162.1 L41,166.5 L39.4,172.9 L36.3,172.9 L35.5,169.7 L33.1,168.5 L23.9,172.9 L23.1,174.1 L21.5,183.2 L17.5,186 L16.7,188.4 L13.9,188.8 L13.1,186.8 L11.1,186.8 L11.1,177.3 L13.5,174.1 L16.3,166.9 L19.5,163.3 L19.1,162.1 L17.9,162.9 L16.7,162.9 L16.7,162.1 L26.7,152.5 L31.1,150.5 L33.1,147.3 L47,133.3 L60.6,124.6 L68.2,123 L71.8,124.2 L73.8,122.6 L73.8,119.8 L77.4,115.4 L74.6,107.8 L76.2,105 L76.2,102.6 L82.6,95 L82.2,93 L83.4,91 L82.6,88.6 L88.9,82.7 Z',
  left_leg: 'M177.6,184 L203.5,184 L204.3,187.2 L207.1,187.2 L211.5,216.4 L211.9,290.6 L215.9,294.6 L220.3,303.8 L223.1,316.2 L222.7,323.8 L219.9,337.3 L222.3,353.3 L226.7,360.1 L225.9,369.7 L223.1,372.5 L223.1,374.1 L226.7,384 L231.1,392 L235.4,396.4 L237,401.2 L236.2,403.2 L229.1,404 L194.7,404 L193.5,402.8 L192.3,397.6 L192.3,387.6 L193.9,382.4 L196.7,379.3 L196.7,374.9 L192.3,367.3 L193.9,358.1 L191.9,342.5 L185.5,330.1 L182.4,319 L182.4,305.8 L183.2,299.8 L185.1,294.6 L180.8,276.7 L178,271.9 L172.8,258.3 L173.2,247.1 L170.4,239.5 L170.8,235.1 L167.2,225.6 L168.4,222.4 L165.2,214.8 L171.6,202.8 Z',
  right_leg: 'M115.7,184 L142.4,184 L148.4,203.2 L154.4,214.4 L151.2,221.2 L152,226 L146.4,247.9 L146,252.7 L147.2,256.7 L137.6,281.8 L134.5,294.2 L136.8,299.8 L137.6,305.8 L137.2,319.4 L134.1,330.1 L128.5,340.1 L125.7,358.5 L127.7,366.5 L123.3,376.5 L123.3,378.9 L126.1,381.6 L127.3,386 L127.3,396.8 L125.3,403.2 L114.1,403.6 L85.4,404 L82.6,403.6 L82.2,402 L83.8,396.8 L89.7,390.4 L97.3,372.5 L96.1,370.1 L94.1,369.7 L92.9,360.9 L96.9,354.5 L99.3,338.5 L99.3,333.7 L97.3,324.2 L97.3,312.6 L100.9,300.2 L103.7,294.6 L107.3,291.4 L109.3,273.9 L108.9,266.7 L106.9,259.5 L108.1,258.3 L106.9,254.7 L108.9,210.8 L112.1,187.6 L115.3,187.2 Z',
}

/** Ordre de dessin : les jambes d'abord, la tête en dernier. */
export const ORDER: readonly HitZoneGroup[] = ['legs', 'chest', 'pelvis', 'arms', 'head']

/** Visière, détail non cliquable de la tête (forme réelle, encoche comprise). */
export const VISOR =
  'M147.2,32.4 L149.6,32.4 L151.2,34 L168.4,34 L170.4,32.4 L178.4,33.2 L178,35.9 L178.8,36.3 L178.8,37.5 L176,40.7 L174,45.9 L172.8,46.7 L166.4,50.3 L165.2,50.3 L163.2,47.9 L156.8,47.9 L154.4,50.7 L149.2,48.3 L145.6,45.5 L143.6,40.3 L141.6,38.3 L142,33.2 Z'

/** Côté d'un libellé à filet : `L` à gauche de l'écran, `R` à droite. */
export type LabelSide = 'L' | 'R'

/** Libellé à filet : `a` = point d'ancrage sur la zone, `s` = côté, `y` = hauteur du texte. */
export interface LeaderLabel {
  a: readonly [number, number]
  s: LabelSide
  y: number
}

/** Les trois zones à libellé à filet : la tête et les jambes à droite de l'écran, les bras à gauche. */
export const LB: Partial<Record<HitZoneGroup, LeaderLabel>> = {
  head: { a: [171.2, 22], s: 'R', y: 30 },
  arms: { a: [55.4, 147.3], s: 'L', y: 147.3 },
  legs: { a: [192.7, 251.1], s: 'R', y: 251.1 },
}

/** Libellés posés sur la zone (torse, bassin) : une ou deux hauteurs de texte dans le repère de la figure. */
export const ONZ: Partial<Record<HitZoneGroup, readonly [number] | readonly [number, number]>> = {
  chest: [100.2, 115.4],
  pelvis: [173.7],
}

/** Marge de la figure pleine, de chaque côté, réservée aux libellés à filet. */
export const FIGURE_MARGIN = 90
/** Boîtes de vue : figure pleine (libellés compris) et figure compacte (sans libellés). */
export const VIEW_BOX = { full: '0 6 500 402', compact: '6 6 308 402' } as const
/** Largeur et hauteur de chaque boîte de vue (rapport du cadre fixe). */
export const VIEW_SIZE = { full: [500, 402], compact: [308, 402] } as const
/** Abscisse d'origine des filets : à gauche et à droite de l'écran. */
export const LEADER_X = { L: 160 + FIGURE_MARGIN - 152, R: 160 + FIGURE_MARGIN + 152 } as const
/** Axe vertical de la figure (centre du texte posé sur le torse et le bassin), sans la marge. */
export const FIGURE_AXIS_X = 160
