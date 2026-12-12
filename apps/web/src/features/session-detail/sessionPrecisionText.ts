/**
 * Textes du bloc « Précision » de la page Sessions (plan de l'affichage de la précision, 4.3) : le contexte
 * d'en-tête et la note des films incomplets. Parité FR / EN par le typage `Record<Locale, …>` ; l'anglais est
 * américain. Le nom « Toutes armes » vient du dictionnaire du bloc : il se cite entre guillemets, jamais récrit ici.
 */
import type { Locale } from '@/lib/i18n/locale'

export interface SessionPrecisionText {
  /** Contexte d'en-tête : « session du 10 décembre ». */
  context: (date: string) => string
  /** Note sous les lignes, jusqu'à trois cartes : « Streets, Live Fire : film incomplet, compté dans « Toutes armes » seulement. » */
  noteNames: (names: string, allWeapons: string) => string
  /** Au-delà de trois matchs : « 4 matchs au film incomplet, comptés dans « Toutes armes » seulement. » */
  noteCount: (count: number, allWeapons: string) => string
}

export const SESSION_PRECISION_TEXT: Record<Locale, SessionPrecisionText> = {
  fr: {
    context: (date) => `session du ${date}`,
    noteNames: (names, allWeapons) => `${names} : film incomplet, compté dans « ${allWeapons} » seulement.`,
    noteCount: (count, allWeapons) => `${count} matchs au film incomplet, comptés dans « ${allWeapons} » seulement.`,
  },
  en: {
    context: (date) => `session on ${date}`,
    noteNames: (names, allWeapons) => `${names}: incomplete film, counted in “${allWeapons}” only.`,
    noteCount: (count, allWeapons) => `${count} matches with an incomplete film, counted in “${allWeapons}” only.`,
  },
}
