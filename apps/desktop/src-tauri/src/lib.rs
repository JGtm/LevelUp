//! Coquille LevelUp : tout ce qui se decide sans fenetre (ADR 0045, D-1 a D-6 et D-13 a D-18).
//!
//! La coquille ne calcule rien : elle lance le serveur Go (le sidecar), lit ses evenements, montre
//! le bon ecran et ferme proprement. Cette bibliotheque n'importe pas tauri ; le binaire
//! (`main.rs`) la relie a la fenetre. C'est ce qui permet de tester le contrat contre un faux
//! sidecar, sans ecran.
//!
//! - [`events`]    : les lignes JSON du serveur (D-2).
//! - [`lifecycle`] : la machine d'etats pure, evenements en entree, actions en sortie.
//! - [`supervisor`]: la boucle qui relie la machine au processus, aux minuteries et a l'hote.
//! - [`sidecar`]   : lancement du serveur, environnement, tubes (D-1, A14).
//! - [`screen`], [`catalogue`], [`render`] : les ecrans embarques et leurs libelles (A4).
//! - [`autostart`] : le demarrage avec Windows (L21.d), decision pure derriere un trait ; [`launch`] : l'argument `--minimized`.
//! - [`native_notice`] : les notifications Windows relayees depuis la cloche (L21.b), decisions pures.
//! - [`shell_settings`] : les reglages annonces par le serveur et la machine d'etats de la zone de notification (L21.c).
//! - [`server_state`] : l'etat que le serveur publie (ligne d'etat, travail en cours, alerte, page occupee).
//! - [`tray_view`] : ce que l icone et la barre des taches montrent de cet etat (lignes du menu, bulle, pastille d alerte).
//! - [`updater`]   : la mise a jour proposee, jamais imposee, installee apres l'arret du serveur (D-16).
//! - [`update_manual`] : la meme verification, demandee par l'utilisateur depuis « A propos ».
//! - [`download_watch`] : l'echeance d'inactivite du telechargement de l'installeur.
//! - [`update_notes`] : les notes de mise a jour dans la langue de la coquille (`notes`, `notes_<code>` de `latest.json`).
//! - `updater_decision` : l'arret propre qui autorise l'installation et les messages d'apres-arret (re-exportes par [`updater`]).
//! - [`folder_pick`] : le dossier de depart de la boite « Parcourir » demandee par la page (commande `pick_folder`, la seule que la page appelle).
//! - [`resources`] : le paquet de ressources livre a part du moteur (L24) : le bloc de `latest.json` et l'attente de sa preparation par le serveur.
//! - [`refresh_only`] : le relais de la tache planifiee, `LevelUp.exe --refresh-only`, qui lance le serveur sans fenetre et sort avec son code (L21.e).
//! - [`roots`], [`secret`], [`logfile`], [`linereader`], [`navigation`] : petits outils.

pub mod autostart;
pub mod catalogue;
pub mod download_watch;
pub mod events;
pub mod folder_pick;
pub mod launch;
pub mod lifecycle;
pub mod linereader;
pub mod logfile;
pub mod native_notice;
pub mod navigation;
pub mod refresh_only;
pub mod render;
pub mod resources;
pub mod roots;
pub mod screen;
pub mod secret;
pub mod server_state;
pub mod shell_settings;
pub mod sidecar;
pub mod supervisor;
pub mod tray_view;
pub mod update_manual;
pub mod update_notes;
pub mod updater;
mod updater_decision;
pub mod webview_args;
