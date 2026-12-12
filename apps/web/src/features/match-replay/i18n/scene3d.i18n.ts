/**
 * scene3d.i18n.ts — LES TEXTES DE LA VUE 3D du rejeu : le bandeau de préparation, le segment SD / HD, la caméra,
 * l'export. Le contrat (`Scene3dText`) et ses deux langues ; servi par `REPLAY_TEXT[locale].scene3d`.
 * Les mots sont ceux du prototype validé (L0.3) : « haute définition », « générer », jamais « High » ni « cuire ».
 *
 * Les textes qui viennent du serveur (échec, place insuffisante) arrivent résolus dans la langue de la requête et
 * s'affichent tels quels ; ceux d'ici ne servent que de repli quand le serveur n'en donne pas.
 */
export interface Scene3dText {
  /** Rappel sous chaque bandeau : la vue 2D reste le chemin quand la 3D n'est pas prête. */
  stays2d: string
  loading: string
  loadError: string
  documentError: string
  unavailable: string
  /** La scène 3D s'ouvre encore au démarrage de l'application : la page relit l'état. */
  starting: string
  absent: string
  generate: string
  queuedWaiting: string
  queuedPosition: (position: number) => string
  generateNow: string
  removeFromQueue: string
  /** Le lien de la file vers l’onglet Tâches de l’administration. */
  seeJobs: string
  preparing: string
  building: (percent: number) => string
  cancel: string
  /** Range le bandeau de génération en pastille d’avancement. */
  reduce: string
  /** Texte court de la pastille pendant la préparation des données. */
  preparingShort: string
  /** Fin du texte long de la pastille : ce que fait un clic. */
  showBandHint: string
  /** Nom de la pastille : ce qu’elle rouvre, avec le titre du bandeau. */
  showBandLabel: (title: string) => string
  /** La pastille de fin de génération. */
  readyShort: string
  retry: string
  failedFallback: string
  noSpaceFallback: string
  freeSpace: string
  outdated: string
  /** Le segment SD / HD : nom du groupe, mots courts du segment, infobulles complètes. */
  qualityGroup: string
  standardShort: string
  highShort: string
  standardTitle: string
  highTitle: string
  highOffer: string
  highQueued: (position: number) => string
  highPreparing: string
  highBuilding: (percent: number) => string
  /** Le pourcentage écrit dans le segment pendant la génération. */
  percent: (percent: number) => string
  /** Ajouté au message d'échec quand un nouvel essai est possible. */
  clickToRetry: string
  /** Le réglage du panneau Vue qui montre ou masque la barre de score de la scène (scores, chrono, icônes de zone). */
  scoreBar: string
  scoreBarHint: string
  /** Commandes de la scène : nom complet (infobulle, lecteur d'écran) et mot court affiché. */
  cameraGroup: string
  cameraFirst: string
  cameraFirstShort: string
  cameraThird: string
  cameraThirdShort: string
  cameraFree: string
  cameraFreeShort: string
  topView: string
  minimapLabel: string
  /** Export vidéo en 3D demandé avant la fin du chargement de la scène : le texte de l'échec. */
  exportSceneNotLoaded: string
}

export const FR_SCENE3D = {
  stays2d: 'La vue 2D reste disponible.',
  loading: 'Chargement de la vue 3D…',
  loadError: 'La vue 3D n’a pas pu se charger.',
  documentError: 'Les données de ce rejeu 3D n’ont pas pu être lues.',
  unavailable: 'La vue 3D n’est pas disponible pour ce match pour le moment.',
  starting: 'La scène 3D démarre avec l’application, quelques secondes.',
  absent: 'Ce rejeu 3D n’est pas encore généré.',
  generate: 'Générer le rejeu 3D',
  queuedWaiting: 'En attente de la fin de la partie.',
  queuedPosition: (position) => `Rejeu 3D en file d’attente : position ${position}.`,
  generateNow: 'Générer maintenant',
  removeFromQueue: 'Retirer de la file',
  seeJobs: 'Voir toutes les tâches',
  preparing: 'Préparation des données du match…',
  building: (percent) => `Génération du rejeu 3D : ${percent} %`,
  cancel: 'Annuler',
  reduce: 'Réduire',
  preparingShort: 'Préparation…',
  showBandHint: 'afficher le bandeau',
  showBandLabel: (title) => `Afficher le bandeau : ${title}`,
  readyShort: 'Rejeu 3D prêt',
  retry: 'Réessayer',
  failedFallback: 'La génération du rejeu 3D a échoué.',
  noSpaceFallback: 'Place insuffisante pour générer ce rejeu 3D.',
  freeSpace: 'Libérer l’espace',
  outdated: 'Ce rejeu 3D date d’une version précédente. Il se régénère avant de s’ouvrir.',
  qualityGroup: 'Qualité de la scène',
  standardShort: 'SD',
  highShort: 'HD',
  standardTitle: 'Définition standard',
  highTitle: 'Haute définition',
  highOffer: 'Passer en haute définition',
  highQueued: (position) => `Haute définition en file : position ${position}. Cliquer pour annuler.`,
  highPreparing: 'Haute définition : préparation… Cliquer pour annuler.',
  highBuilding: (percent) => `Haute définition : ${percent} %. Cliquer pour annuler.`,
  percent: (percent) => `${percent} %`,
  clickToRetry: 'Cliquer pour réessayer.',
  scoreBar: 'Barre de score',
  scoreBarHint: 'Les scores des deux équipes, le chrono et les icônes de zone, en bas au centre de la vue 3D.',
  cameraGroup: 'Caméra de la vue 3D',
  cameraFirst: 'Première personne',
  cameraFirstShort: '1re',
  cameraThird: 'Troisième personne',
  cameraThirdShort: '3e',
  cameraFree: 'Caméra libre',
  cameraFreeShort: 'Libre',
  topView: 'Vue de dessus',
  minimapLabel: 'Mini-carte : la vue 2D du rejeu',
  exportSceneNotLoaded: 'La scène 3D n’est pas encore chargée : réessayez dans un instant.',
} satisfies Scene3dText

export const EN_SCENE3D = {
  stays2d: 'The 2D view stays available.',
  loading: 'Loading the 3D view…',
  loadError: 'The 3D view could not load.',
  documentError: 'The data of this 3D replay could not be read.',
  unavailable: 'The 3D view is not available for this match right now.',
  starting: 'The 3D scene is starting with the application, a few seconds.',
  absent: 'This 3D replay has not been generated yet.',
  generate: 'Generate the 3D replay',
  queuedWaiting: 'Waiting for the game to end.',
  queuedPosition: (position) => `3D replay queued: position ${position}.`,
  generateNow: 'Generate now',
  removeFromQueue: 'Remove from the queue',
  seeJobs: 'See all tasks',
  preparing: 'Preparing the match data…',
  building: (percent) => `Generating the 3D replay: ${percent}%`,
  cancel: 'Cancel',
  reduce: 'Minimize',
  preparingShort: 'Preparing…',
  showBandHint: 'show the banner',
  showBandLabel: (title) => `Show the banner: ${title}`,
  readyShort: '3D replay ready',
  retry: 'Try again',
  failedFallback: 'Generating the 3D replay failed.',
  noSpaceFallback: 'Not enough space to generate this 3D replay.',
  freeSpace: 'Free up space',
  outdated: 'This 3D replay comes from a previous version. It regenerates before it opens.',
  qualityGroup: 'Scene quality',
  standardShort: 'SD',
  highShort: 'HD',
  standardTitle: 'Standard definition',
  highTitle: 'High definition',
  highOffer: 'Switch to high definition',
  highQueued: (position) => `High definition queued: position ${position}. Click to cancel.`,
  highPreparing: 'High definition: preparing… Click to cancel.',
  highBuilding: (percent) => `High definition: ${percent}%. Click to cancel.`,
  percent: (percent) => `${percent}%`,
  clickToRetry: 'Click to try again.',
  scoreBar: 'Score bar',
  scoreBarHint: 'Both team scores, the clock and the zone icons, at the bottom center of the 3D view.',
  cameraGroup: '3D view camera',
  cameraFirst: 'First person',
  cameraFirstShort: '1st',
  cameraThird: 'Third person',
  cameraThirdShort: '3rd',
  cameraFree: 'Free camera',
  cameraFreeShort: 'Free',
  topView: 'Top view',
  minimapLabel: 'Minimap: the replay’s 2D view',
  exportSceneNotLoaded: 'The 3D scene has not finished loading: try again in a moment.',
} satisfies Scene3dText
