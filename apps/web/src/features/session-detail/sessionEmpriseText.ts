/**
 * sessionEmpriseText.ts — LES TEXTES des cartes « Frags et usages » de la page Sessions.
 *
 * Les cartes sont celles de l'Escouade et des Séries temporelles, et leurs textes aussi, sans variante :
 * l'Emprise de l'Escouade (`EMPRISE_TEXT`, portée « la soirée »), l'Objectif (`OBJECTIF_TEXT_SOLO`), les
 * cartes et la fiche des Séries temporelles (`USAGES_TEXT`). Seules changent l'aide des deux cartes de
 * frags (celle de l'Escouade parle de chacun des joueurs, la page n'en montre qu'un) et celle de
 * « Contribution aux prises » (portée « la soirée »). Les mêmes textes servent la pleine page et chaque
 * moitié de la comparaison.
 * Textes factuels, sans personne : le joueur est désigné par son gamertag, « Équipe », « Adversaire »,
 * « Reste de l'équipe » (garde : `timeseries/usages/textesSansPersonne.test.ts`). Parité FR / EN par le
 * typage `Record<Locale, …>`.
 */
import { EMPRISE_TEXT, type EmpriseText } from '@/features/squad/emprise/empriseStrings'
import { getSquadText, type SquadText } from '@/features/squad/i18n'
import type { SoloSheetText } from '@/features/squad/objectif/ObjectiveSoloSheetCard'
import type { ObjectifText } from '@/features/squad/objectif/objectifStrings'
import { OBJECTIF_TEXT_SOLO, USAGES_TEXT, type UsagesCardsText } from '@/features/timeseries/usages/usagesText'
import type { Locale } from '@/lib/i18n/locale'

/** Les textes de la page : chaque carte reçoit celui de sa famille. */
export interface SessionCardTexts {
  /** A et B : « Répartition des frags », « Outils de destruction » (textes de l'Escouade, aide propre). */
  squad: SquadText
  /** C à H, L (légendes) : les textes de l'Emprise de l'Escouade. */
  emprise: EmpriseText
  /** J. */
  objectif: ObjectifText
  /** F, I, L. */
  cards: UsagesCardsText
  /** K. */
  sheet: SoloSheetText
}

/** Les aides propres à la page : « Répartition des frags » (A), « Outils de destruction » (B) et « Contribution aux prises » (F). */
interface LocaleOverrides {
  fragInfo: string
  toolsInfo: string
  /**
   * L'aide des Séries temporelles, portée « la soirée » au lieu du « périmètre » (décision V6 du plan) :
   * la même règle que l'Emprise de l'Escouade face à celle des Séries temporelles.
   */
  mineInfo: string
}

const FR: LocaleOverrides = {
  fragInfo:
    'Frags du joueur sur la soirée : anneau intérieur par classe d’arme, anneau extérieur par rôle ; total au ' +
    'centre, part de chaque classe en légende.',
  toolsInfo:
    'Frags du joueur sur la soirée, arme par arme ; couleur de la barre : classe de l’arme, celle de la Répartition des frags.',
  mineInfo:
    'Objets pris par l’équipe sur les matchs filmés de la soirée : part du joueur et du reste de l’équipe, en ' +
    'comptes, par volume décroissant.',
}

const EN: LocaleOverrides = {
  fragInfo:
    'The player’s kills over the evening: inner ring by weapon class, outer ring by role; total in the centre, ' +
    'each class’s share in the legend.',
  toolsInfo:
    'The player’s kills over the evening, weapon by weapon; bar colour: the weapon’s class, as in the Kill type distribution.',
  mineInfo:
    'Items the team picked up over the session’s filmed matches: the player’s share and the rest of the ' +
    'team’s, in counts, by decreasing volume.',
}

const OVERRIDES: Record<Locale, LocaleOverrides> = { fr: FR, en: EN }

function textsFor(locale: Locale): SessionCardTexts {
  const o = OVERRIDES[locale]
  const squad = getSquadText(locale)
  const usages = USAGES_TEXT[locale]
  return {
    squad: {
      ...squad,
      performanceCharts: { ...squad.performanceCharts, fragBreakdownInfo: o.fragInfo },
      weaponKills: { ...squad.weaponKills, info: o.toolsInfo },
    },
    emprise: EMPRISE_TEXT[locale],
    objectif: OBJECTIF_TEXT_SOLO[locale],
    cards: { ...usages.cards, mine: { ...usages.cards.mine, info: o.mineInfo } },
    sheet: usages.sheet,
  }
}

/** Les textes de la page Sessions, par langue. */
export const SESSION_CARD_TEXT: Record<Locale, SessionCardTexts> = {
  fr: textsFor('fr'),
  en: textsFor('en'),
}
