/**
 * Textes du réglage « Rejeu 3D » — FR et EN.
 *
 * Dictionnaire de feature (même couche que `filmArchiveText.ts`) : la question de l'installation du jeu sert
 * l'assistant de premier lancement, la carte d'accueil et l'onglet Jeux des réglages, les textes y restent donc
 * identiques. Chaque langue de `config/locales.toml` figure ici (parité par typage :
 * `Record<Locale, Replay3DText>`). Les refus du serveur (dossier qui n'est pas le jeu, chemin relatif...) arrivent
 * déjà rédigés dans la langue de la requête : les composants les affichent tels quels.
 */
import type { Locale } from '@/lib/i18n/locale'

export interface Replay3DText {
  questionTitle: string
  questionIntro: string
  storeSteam: string
  storeXbox: string
  later: string
  laterHint: string
  searching: string
  foundOne: string
  foundMany: string
  useFolder: string
  noneFound: string
  searchFailed: string
  saveFailed: string
  sectionTitle: string
  sectionIntro: string
  toggleLabel: string
  statusOn: string
  statusOff: string
  gameFolderLabel: string
  gameFound: string
  gameMissing: string
  gameNone: string
  changeGame: string
  filesFolderLabel: string
  filesFolderPlaceholder: string
  filesFolderHint: string
  filesFolderMoveNote: string
  capLabel: string
  capUnit: string
  capHint: string
  /** L'interrupteur de la préparation des autres matchs d'une carte déjà prête, et la phrase qui dit ce qu'il fait. */
  sameMapLabel: string
  sameMapHint: string
  save: string
  filesEmptyTitle: string
  filesEmpty: string
  /** Le lien vers l’onglet Tâches de l’administration, où la file de préparation se suit. */
  jobsLink: string
  sceneAbsent: string
  usageLibraries: string
  usageMaps: string
  usageTextures: string
  usageCapped: string
  usageFree: string
  usageOverCap: string
  freeSpace: string
  freeing: string
  deactivateTitle: string
  deactivateBody: string
  deleteFiles: string
  keepFiles: string
  deleteFailed: string
  cancelDeactivate: string
  wizardSummaryOn: string
  wizardSummaryOff: string
}

const FR: Replay3DText = {
  questionTitle: 'Où est installé Halo Infinite ?',
  questionIntro:
    "Le rejeu 3D se construit à partir des fichiers du jeu installé sur ce poste. Aucun dossier n'est lu avant le choix d'une boutique ou d'un dossier.",
  storeSteam: 'Steam',
  storeXbox: 'Xbox',
  later: 'Pas maintenant',
  laterHint: 'Le rejeu 3D reste désactivé. Il peut être activé plus tard dans les réglages, onglet Jeux.',
  searching: 'Recherche en cours…',
  foundOne: 'Une installation trouvée :',
  foundMany: '{n} installations trouvées :',
  useFolder: 'Utiliser ce dossier',
  noneFound: 'Aucune installation trouvée pour {store}. Choisir le dossier « deploy » du jeu avec « Parcourir ».',
  searchFailed: 'La recherche a échoué.',
  saveFailed: "Le réglage n'a pas pu être enregistré.",
  sectionTitle: 'Rejeu 3D',
  sectionIntro:
    'Rejeu en trois dimensions des matchs de Halo Infinite, construit à partir du jeu installé sur ce poste.',
  toggleLabel: 'Rejeu 3D',
  statusOn: 'Activé',
  statusOff: 'Désactivé',
  gameFolderLabel: 'Dossier du jeu (« deploy »)',
  gameFound: 'Jeu trouvé',
  gameMissing: 'Dossier introuvable : le jeu a peut-être été déplacé ou désinstallé.',
  gameNone: 'Aucun dossier choisi.',
  changeGame: 'Changer de dossier',
  filesFolderLabel: 'Dossier des fichiers 3D',
  filesFolderPlaceholder: 'Emplacement par défaut',
  filesFolderHint: 'Chemin absolu. Vide : emplacement par défaut.',
  filesFolderMoveNote:
    'Changer de dossier ne déplace pas les fichiers déjà construits : ils restent dans l’ancien dossier. Pour les déplacer, utilisez la commande « levelup replay3d move ».',
  capLabel: 'Place maximale pour les fichiers 3D',
  capUnit: 'Go',
  capHint: 'Au moins 1 Go.',
  sameMapLabel: "Préparer les autres matchs d'une carte prête",
  sameMapHint:
    "Quand la 3D d'un match est prête, les autres matchs des 30 derniers jours joués sur la même carte se préparent d'eux-mêmes, en arrière-plan, après vos demandes et vos nouveaux matchs.",
  save: 'Enregistrer',
  filesEmptyTitle: 'Fichiers 3D',
  filesEmpty: 'Aucun fichier 3D construit pour le moment.',
  jobsLink: 'Suivre la préparation des rejeux 3D dans l’onglet Tâches',
  sceneAbsent: "Le lecteur 3D n'est pas inclus dans cette version de l'application.",
  usageLibraries: 'Éléments communs (jamais supprimés)',
  usageMaps: 'Cartes et calques',
  usageTextures: 'Textures partagées des calques',
  usageCapped: 'Place comptée pour le plafond',
  usageFree: 'Espace libre du disque',
  usageOverCap: 'Au-dessus du plafond : {size}. Les cartes les plus anciennes seront retirées.',
  freeSpace: "Libérer l'espace",
  freeing: 'Libération en cours…',
  deactivateTitle: 'Supprimer aussi les fichiers 3D ?',
  deactivateBody:
    'Les cartes et les calques construits occupent {size}. Les éléments communs sont gardés. Les supprimer libère la place ; les garder évite de les reconstruire si le rejeu 3D est réactivé.',
  deleteFiles: 'Supprimer les fichiers',
  keepFiles: 'Les garder',
  deleteFailed: 'La suppression des fichiers 3D a échoué.',
  cancelDeactivate: 'Annuler',
  wizardSummaryOn: 'Rejeu 3D activé.',
  wizardSummaryOff: 'Rejeu 3D désactivé. Il peut être activé plus tard dans les réglages, onglet Jeux.',
}

const EN: Replay3DText = {
  questionTitle: 'Where is Halo Infinite installed?',
  questionIntro:
    'The 3D replay is built from the files of the game installed on this computer. No folder is read until a store or a folder is chosen.',
  storeSteam: 'Steam',
  storeXbox: 'Xbox',
  later: 'Not now',
  laterHint: '3D replay stays off. It can be turned on later in the settings, Games tab.',
  searching: 'Searching…',
  foundOne: 'One installation found:',
  foundMany: '{n} installations found:',
  useFolder: 'Use this folder',
  noneFound: 'No installation found for {store}. Choose the game\'s "deploy" folder with "Browse".',
  searchFailed: 'The search failed.',
  saveFailed: 'The setting could not be saved.',
  sectionTitle: '3D replay',
  sectionIntro: 'Three-dimensional replay of Halo Infinite matches, built from the game installed on this computer.',
  toggleLabel: '3D replay',
  statusOn: 'On',
  statusOff: 'Off',
  gameFolderLabel: 'Game folder ("deploy")',
  gameFound: 'Game found',
  gameMissing: 'Folder not found: the game may have been moved or uninstalled.',
  gameNone: 'No folder chosen.',
  changeGame: 'Change folder',
  filesFolderLabel: '3D files folder',
  filesFolderPlaceholder: 'Default location',
  filesFolderHint: 'Absolute path. Empty: default location.',
  filesFolderMoveNote:
    'Changing the folder does not move the files already built: they stay in the old folder. To move them, use the “levelup replay3d move” command.',
  capLabel: 'Maximum space for 3D files',
  capUnit: 'GB',
  capHint: 'At least 1 GB.',
  sameMapLabel: 'Prepare the other matches on a ready map',
  sameMapHint:
    'When the 3D replay of a match is ready, the other matches of the last 30 days played on the same map prepare themselves in the background, after your requests and your new matches.',
  save: 'Save',
  filesEmptyTitle: '3D files',
  filesEmpty: 'No 3D files built yet.',
  jobsLink: 'Follow the 3D replay preparation in the Tasks tab',
  sceneAbsent: 'The 3D player is not included in this version of the application.',
  usageLibraries: 'Shared elements (never deleted)',
  usageMaps: 'Maps and layers',
  usageTextures: 'Shared layer textures',
  usageCapped: 'Space counted against the limit',
  usageFree: 'Free disk space',
  usageOverCap: 'Over the limit: {size}. The oldest maps will be removed.',
  freeSpace: 'Free up space',
  freeing: 'Freeing up space…',
  deactivateTitle: 'Also delete the 3D files?',
  deactivateBody:
    'The built maps and layers take {size}. The shared elements are kept. Deleting them frees the space; keeping them avoids rebuilding if 3D replay is turned back on.',
  deleteFiles: 'Delete the files',
  keepFiles: 'Keep them',
  deleteFailed: 'Deleting the 3D files failed.',
  cancelDeactivate: 'Cancel',
  wizardSummaryOn: '3D replay is on.',
  wizardSummaryOff: '3D replay is off. It can be turned on later in the settings, Games tab.',
}

const TEXT: Record<Locale, Replay3DText> = { fr: FR, en: EN }

export function getReplay3DText(locale: Locale): Replay3DText {
  return TEXT[locale]
}
