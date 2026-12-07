//! Tests de la machine d'etats de la zone de notification : decisions seules, aucune fenetre.

use super::*;

fn settings(close_to_tray: bool, locale: &str) -> ShellSettings {
    ShellSettings {
        close_to_tray,
        locale: locale.into(),
        ..ShellSettings::default()
    }
}

#[test]
fn par_defaut_la_croix_quitte_et_aucune_icone_n_existe() {
    let mut state = ShellState::new();
    assert!(!state.tray_present());
    assert_eq!(state.on_close_requested(), CloseAction::Quit);
}

#[test]
fn reglage_coupe_la_croix_quitte_et_aucune_icone_n_est_creee() {
    let mut state = ShellState::new();
    assert_eq!(state.apply_settings(settings(false, "fr")), TrayChange::Keep);
    assert_eq!(state.on_close_requested(), CloseAction::Quit);
}

#[test]
fn reglage_actif_l_icone_est_creee_puis_la_croix_decharge_la_page_sans_arreter() {
    let mut state = ShellState::new();
    assert_eq!(state.apply_settings(settings(true, "fr")), TrayChange::Create);
    // Avant que l'icone existe vraiment, la croix quitte : jamais de fenetre fermee sans icone.
    assert_eq!(state.on_close_requested(), CloseAction::Quit);
    state.tray_created(state.tray_locale());
    assert_eq!(state.on_close_requested(), CloseAction::Unload);
    // La croix decharge la page : l'icone reste, le serveur continue (aucune action d'arret).
    assert_eq!(state.on_close_requested(), CloseAction::Unload);
    assert!(state.tray_present());
}

#[test]
fn une_icone_qui_n_a_pas_pu_etre_creee_laisse_la_croix_quitter() {
    let mut state = ShellState::new();
    assert_eq!(state.apply_settings(settings(true, "fr")), TrayChange::Create);
    state.tray_failed();
    assert_eq!(state.on_close_requested(), CloseAction::Quit);
    // Un nouvel envoi des reglages retente la creation.
    assert_eq!(state.apply_settings(settings(true, "fr")), TrayChange::Create);
}

#[test]
fn couper_le_reglage_retire_l_icone_et_la_croix_quitte_de_nouveau() {
    let mut state = ShellState::new();
    state.apply_settings(settings(true, "fr"));
    state.tray_created(state.tray_locale());
    assert_eq!(state.apply_settings(settings(false, "fr")), TrayChange::Remove);
    // Tant que l'icone n'est pas retiree, le reglage coupe decide deja : la croix quitte.
    assert_eq!(state.on_close_requested(), CloseAction::Quit);
    state.tray_removed();
    assert!(!state.tray_present());
    assert_eq!(state.apply_settings(settings(false, "fr")), TrayChange::Keep);
}

#[test]
fn un_envoi_identique_ne_fait_rien_et_un_changement_de_langue_refait_l_icone() {
    let mut state = ShellState::new();
    state.apply_settings(settings(true, "fr"));
    state.tray_created(state.tray_locale());
    assert_eq!(state.apply_settings(settings(true, "fr")), TrayChange::Keep);
    assert_eq!(state.apply_settings(settings(true, "en")), TrayChange::Recreate);
    state.tray_created(state.tray_locale());
    assert_eq!(state.apply_settings(settings(true, "en")), TrayChange::Keep);
}

#[test]
fn un_demarrage_reduit_cree_l_icone_avant_meme_les_reglages_du_serveur() {
    let mut state = ShellState::with_system_locale("fr-FR");
    assert_eq!(state.start_minimized(), TrayChange::Create);
    assert_eq!(state.tray_locale(), "fr", "avant les reglages, la langue du systeme");
    state.tray_created(state.tray_locale());
    // Les reglages arrivent dans la meme langue (le serveur annonce celle du joueur, ici le francais) :
    // l'icone n'est PAS refaite pour rien (refaire l'icone hors de son fil la fait fuir, et la fait clignoter).
    assert_eq!(state.apply_settings(settings(false, "fr")), TrayChange::Keep);
    assert_eq!(state.apply_settings(settings(false, "")), TrayChange::Keep);
    // La croix quitte (reglage coupe) : la fenetre cachee ne se ferme pas, elle est rouverte par l'icone.
    assert_eq!(state.on_close_requested(), CloseAction::Quit);
}

#[test]
fn un_demarrage_reduit_refait_l_icone_seulement_si_la_langue_du_joueur_differe() {
    let mut state = ShellState::with_system_locale("fr-FR");
    state.start_minimized();
    state.tray_created(state.tray_locale());
    assert_eq!(state.apply_settings(settings(false, "en")), TrayChange::Recreate);
    state.tray_created(state.tray_locale());
    assert_eq!(state.apply_settings(settings(false, "en")), TrayChange::Keep);
}

#[test]
fn la_langue_est_comparee_resolue_pas_en_texte_brut() {
    let mut state = ShellState::with_system_locale("en_GB");
    state.apply_settings(settings(true, ""));
    state.tray_created(state.tray_locale());
    // `en-US` et la langue `en` du systeme sont la meme langue du catalogue.
    assert_eq!(state.apply_settings(settings(true, "en-US")), TrayChange::Keep);
    // Une langue inconnue retombe sur la langue par defaut, comme les libelles eux-memes.
    assert_eq!(state.tray_locale(), "en");
    assert_eq!(
        ShellState::with_system_locale("zz-ZZ").tray_locale(),
        catalogue::DEFAULT_LOCALE
    );
}

#[test]
fn l_etat_du_serveur_est_garde_tel_quel_et_remplace_par_le_suivant() {
    let mut state = ShellState::new();
    assert_eq!(state.server_state(), &ServerState::default());
    let first = ServerState {
        status: "Synchro en cours".into(),
        work: vec!["Rendu d'un clip : 45 %".into()],
        alert: true,
        page_busy: true,
    };
    state.apply_server_state(first.clone());
    assert_eq!(state.server_state(), &first);
    let next = ServerState {
        status: "Derniere synchro a l'instant".into(),
        ..ServerState::default()
    };
    state.apply_server_state(next.clone());
    assert_eq!(state.server_state(), &next, "le dernier etat remplace le precedent");
}

#[test]
fn la_garde_une_seule_fois_n_autorise_que_le_premier_appelant() {
    let once = RegisterOnce::new();
    assert!(once.claim());
    assert!(!once.claim());
    assert!(!once.claim());
}

#[test]
fn la_fenetre_montree_apres_un_demarrage_reduit_retire_l_icone_si_le_reglage_est_coupe() {
    let mut state = ShellState::new();
    state.start_minimized();
    state.tray_created(state.tray_locale());
    state.apply_settings(settings(false, ""));
    assert_eq!(state.on_window_shown(), TrayChange::Remove);
    state.tray_removed();
    // Montrer une seconde fois ne change rien.
    assert_eq!(state.on_window_shown(), TrayChange::Keep);
}

#[test]
fn la_fenetre_montree_garde_l_icone_quand_close_to_tray_est_actif() {
    let mut state = ShellState::new();
    state.start_minimized();
    state.tray_created(state.tray_locale());
    state.apply_settings(settings(true, ""));
    assert_eq!(state.on_window_shown(), TrayChange::Keep);
    assert!(state.tray_present());
    assert_eq!(state.on_close_requested(), CloseAction::Unload);
}

#[test]
fn un_lancement_ordinaire_ne_cree_aucune_icone_et_montrer_la_fenetre_ne_change_rien() {
    let mut state = ShellState::new();
    assert_eq!(state.on_window_shown(), TrayChange::Keep);
    assert_eq!(state.apply_settings(settings(false, "fr")), TrayChange::Keep);
}

#[test]
fn le_menu_ouvre_synchronise_et_quitte_par_la_sequence_d_arret() {
    let state = ShellState::new();
    assert_eq!(state.on_tray_command(TrayCommand::Open), ShellAction::ShowWindow);
    assert_eq!(state.on_tray_command(TrayCommand::SyncNow), ShellAction::RequestSync);
    // « Quitter » est l'action Quit : l'application l'execute par le meme chemin que la croix sans icone
    // (fermeture de stdin, attente de `stopped`).
    assert_eq!(state.on_tray_command(TrayCommand::Quit), ShellAction::Quit);
}

#[test]
fn les_identifiants_du_menu_se_rangent_en_commandes() {
    assert_eq!(command_for_menu_id(MENU_OPEN), Some(TrayCommand::Open));
    assert_eq!(command_for_menu_id(MENU_SYNC), Some(TrayCommand::SyncNow));
    assert_eq!(command_for_menu_id(MENU_QUIT), Some(TrayCommand::Quit));
    assert_eq!(command_for_menu_id("autre"), None);
}

#[test]
fn les_libelles_du_menu_existent_dans_chaque_langue_et_le_repli_est_la_langue_par_defaut() {
    for code in catalogue::LOCALES {
        let labels = tray_labels(code);
        assert!(
            !labels.open.is_empty() && !labels.sync.is_empty() && !labels.quit.is_empty(),
            "{code}"
        );
    }
    assert_eq!(tray_labels("zz"), tray_labels(catalogue::DEFAULT_LOCALE));
    assert_eq!(tray_labels(""), tray_labels(catalogue::DEFAULT_LOCALE));
    // Deux langues ne partagent pas leurs libelles (un catalogue copie-colle serait refuse).
    let codes: Vec<&str> = catalogue::LOCALES.to_vec();
    if codes.len() > 1 {
        assert_ne!(tray_labels(codes[0]).open, tray_labels(codes[1]).open);
    }
}

fn busy(page_busy: bool) -> ServerState {
    ServerState {
        page_busy,
        ..ServerState::default()
    }
}

/// Une icone creee avec le reglage actif.
fn tray_on() -> ShellState {
    let mut state = ShellState::new();
    state.apply_settings(settings(true, "fr"));
    state.tray_created(state.tray_locale());
    state
}

#[test]
fn la_croix_decharge_la_page_quand_aucun_clip_ne_se_rend() {
    let mut state = tray_on();
    state.apply_server_state(busy(false));
    assert_eq!(state.on_close_requested(), CloseAction::Unload);
    state.window_unloaded();
    assert!(state.page_unloaded());
    // Sans fenetre, la sortie que demande tauri n'arrete rien : le serveur continue.
    assert_eq!(state.on_exit_requested(), ExitDecision::KeepRunning);
    state.window_recreated();
    assert!(!state.page_unloaded());
    assert_eq!(state.on_exit_requested(), ExitDecision::Close);
}

#[test]
fn avant_tout_etat_du_serveur_la_croix_decharge_la_page() {
    let mut state = tray_on();
    assert_eq!(state.on_close_requested(), CloseAction::Unload);
}

#[test]
fn pendant_un_rendu_la_croix_cache_puis_la_page_se_decharge_a_la_fin() {
    let mut state = tray_on();
    assert_eq!(state.apply_server_state(busy(true)), WindowChange::Keep);
    assert_eq!(state.on_close_requested(), CloseAction::HideUntilIdle);
    // Le rendu continue : rien ne change tant que le serveur dit la page occupee.
    assert_eq!(state.apply_server_state(busy(true)), WindowChange::Keep);
    assert_eq!(state.apply_server_state(busy(false)), WindowChange::Unload);
    // Une seule fois : l'etat suivant ne redemande rien.
    assert_eq!(state.apply_server_state(busy(false)), WindowChange::Keep);
}

#[test]
fn rouvrir_la_fenetre_pendant_le_rendu_annule_le_dechargement() {
    let mut state = tray_on();
    state.apply_server_state(busy(true));
    assert_eq!(state.on_close_requested(), CloseAction::HideUntilIdle);
    state.on_window_shown();
    assert_eq!(state.apply_server_state(busy(false)), WindowChange::Keep);
}

#[test]
fn hors_zone_de_notification_l_etat_du_serveur_ne_decharge_rien() {
    let mut state = ShellState::new();
    assert_eq!(state.apply_server_state(busy(true)), WindowChange::Keep);
    assert_eq!(state.apply_server_state(busy(false)), WindowChange::Keep);
    assert_eq!(
        state.on_close_requested(),
        CloseAction::Quit,
        "reglage coupe : la croix quitte, comme avant"
    );
}

#[test]
fn une_destruction_refusee_laisse_l_application_se_fermer_normalement() {
    let mut state = tray_on();
    assert_eq!(state.on_close_requested(), CloseAction::Unload);
    state.window_unloaded();
    state.unload_failed();
    assert!(!state.page_unloaded());
    assert_eq!(state.on_exit_requested(), ExitDecision::Close);
}

fn announced(status: &str, alert: bool) -> ServerState {
    ServerState {
        status: status.into(),
        alert,
        ..ServerState::default()
    }
}

#[test]
fn l_icone_redessine_seulement_quand_ce_qu_elle_montre_change() {
    let mut state = ShellState::new();
    state.apply_settings(settings(true, "fr"));
    // Sans icone, rien a dessiner.
    state.apply_server_state(announced("Synchro en cours", false));
    assert_eq!(state.tray_view_to_show(), None);
    state.tray_created(state.tray_locale());
    let first = state.tray_view_to_show().expect("premiere vue apres la creation");
    assert_eq!(first.status, "Synchro en cours");
    assert_eq!(state.tray_view_to_show(), None, "meme etat : rien a refaire");
    state.apply_server_state(announced("Synchro en cours", true));
    assert!(state.tray_view_to_show().expect("l'alerte change la vue").alert);
    state.apply_server_state(announced("Synchro en cours", true));
    assert_eq!(state.tray_view_to_show(), None);
}

#[test]
fn une_icone_recreee_est_redessinee_meme_sans_nouvel_etat() {
    let mut state = ShellState::new();
    state.apply_settings(settings(true, "fr"));
    state.tray_created(state.tray_locale());
    state.apply_server_state(announced("x", false));
    assert!(state.tray_view_to_show().is_some());
    state.tray_removed();
    state.tray_created(state.tray_locale());
    assert!(state.tray_view_to_show().is_some(), "l'icone neuve est vide");
}
