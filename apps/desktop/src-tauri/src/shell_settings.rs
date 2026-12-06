//! Les reglages que le serveur annonce a la coquille (evenement `shell_settings`, ADR 0045 D-2) et ce que la
//! coquille en decide, sans fenetre ni tauri : la machine d'etats de la zone de notification (lot L21.c).
//!
//! Le serveur reste la source des reglages (`close_to_tray`, `native_notifications`, `start_with_windows`) ;
//! la coquille ne les lit pas dans un fichier, elle les recoit : une fois le serveur pret, puis a chaque
//! changement. [`ShellState`] decide : l'icone existe-t-elle, la croix cache-t-elle ou quitte-t-elle, que fait
//! chaque entree du menu. Le binaire (`main.rs`) execute ces decisions sur la vraie fenetre.
//!
//! Invariant : la fenetre n'est jamais cachee sans que l'icone, seul moyen de la rouvrir, existe. Si la creation
//! de l'icone echoue, la croix quitte.

use std::sync::atomic::{AtomicBool, Ordering};

use crate::catalogue;
use crate::server_state::ServerState;

/// Une garde « une seule fois » : `claim` rend vrai au premier appel, faux ensuite. Sert a un
/// enregistrement qui ne doit jamais etre repete (un gestionnaire d'evenements global de l'application
/// que chaque creation d'icone ajouterait de nouveau).
#[derive(Debug, Default)]
pub struct RegisterOnce(AtomicBool);

impl RegisterOnce {
    pub const fn new() -> Self {
        Self(AtomicBool::new(false))
    }

    /// Vrai pour le premier appelant seulement : c'est lui qui enregistre.
    pub fn claim(&self) -> bool {
        !self.0.swap(true, Ordering::SeqCst)
    }
}

/// Identifiants des entrees du menu de l'icone.
pub const MENU_OPEN: &str = "open";
pub const MENU_SYNC: &str = "sync";
pub const MENU_QUIT: &str = "quit";

/// Les reglages que la coquille applique, tels que le serveur les annonce.
#[derive(Debug, Clone, PartialEq, Eq, Default)]
pub struct ShellSettings {
    /// Relayer les notifications de la cloche en notifications Windows (decision du serveur ; la coquille
    /// n'en lit que l'annonce).
    pub native_notifications: bool,
    /// La croix reduit l'application dans la zone de notification au lieu de la quitter.
    pub close_to_tray: bool,
    /// Lancer l'application reduite a l'ouverture de la session Windows.
    pub start_with_windows: bool,
    /// Langue des libelles de la coquille (menu de l'icone) : celle du joueur ; vide = celle du systeme.
    pub locale: String,
}

/// Ce que fait la croix de la fenetre.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum CloseAction {
    /// Cacher la fenetre ; le serveur continue.
    HideToTray,
    /// Quitter : la sequence d'arret propre (fermeture de stdin, attente de `stopped`).
    Quit,
}

/// Ce que l'application doit faire de l'icone apres un changement de reglages.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum TrayChange {
    /// L'icone doit exister et n'existe pas.
    Create,
    /// L'icone existe mais ses libelles ne sont plus dans la langue du joueur : la refaire.
    Recreate,
    /// L'icone ne doit plus exister.
    Remove,
    /// Rien a faire.
    Keep,
}

/// Une entree du menu de l'icone.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum TrayCommand {
    Open,
    SyncNow,
    Quit,
}

/// Ce que l'application execute pour une commande du menu.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum ShellAction {
    ShowWindow,
    RequestSync,
    /// Meme chemin que la croix sans icone : la sequence d'arret propre.
    Quit,
}

/// L'entree de menu de cet identifiant.
pub fn command_for_menu_id(id: &str) -> Option<TrayCommand> {
    match id {
        MENU_OPEN => Some(TrayCommand::Open),
        MENU_SYNC => Some(TrayCommand::SyncNow),
        MENU_QUIT => Some(TrayCommand::Quit),
        _ => None,
    }
}

/// Les libelles du menu, dans la langue donnee (repli : la langue par defaut du catalogue compile).
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct TrayLabels {
    pub open: &'static str,
    pub sync: &'static str,
    pub quit: &'static str,
}

/// Les libelles du menu dans `locale`. Le catalogue est compile depuis `desktop.toml` (le fichier meme que le
/// serveur sert a `/desktop/strings`) : aucune langue n'est ecrite ici.
pub fn tray_labels(locale: &str) -> TrayLabels {
    let label = |key: &str| catalogue::text(locale, key).unwrap_or_default();
    TrayLabels {
        open: label("tray_open"),
        sync: label("tray_sync"),
        quit: label("tray_quit"),
    }
}

/// L'etat de la coquille face aux reglages : decide, n'execute rien.
#[derive(Debug, Clone, Default)]
pub struct ShellState {
    settings: ShellSettings,
    /// L'icone existe vraiment (la creation a reussi).
    tray_present: bool,
    /// Langue (resolue, celle du catalogue) des libelles de l'icone existante.
    tray_locale: String,
    /// Langue du systeme, que prennent les libelles quand le serveur n'annonce aucune langue.
    system_locale: String,
    /// Des reglages ont ete recus au moins une fois.
    configured: bool,
    /// La fenetre a ete cachee au lancement (demarrage avec Windows, `--minimized`) et n'a pas encore ete
    /// montree : l'icone est alors son seul acces, meme si `close_to_tray` est coupe.
    hidden_at_start: bool,
    /// Le dernier etat annonce par le serveur (evenement `server_state`).
    server_state: ServerState,
}

impl ShellState {
    pub fn new() -> Self {
        Self::default()
    }

    /// Un etat qui connait la langue du systeme (etiquette BCP-47 ou POSIX) : tant que le serveur n'annonce
    /// aucune langue, les libelles de l'icone la prennent.
    pub fn with_system_locale(system_locale: impl Into<String>) -> Self {
        Self {
            system_locale: system_locale.into(),
            ..Self::default()
        }
    }

    /// La langue (du catalogue) que doivent porter les libelles de l'icone : celle que le serveur annonce,
    /// sinon celle du systeme. C'est la valeur RESOLUE qui se compare a celle de l'icone existante : une
    /// icone creee dans la langue du systeme n'est pas refaite quand le serveur annonce la meme langue.
    pub fn tray_locale(&self) -> &'static str {
        let tag = if self.settings.locale.is_empty() {
            &self.system_locale
        } else {
            &self.settings.locale
        };
        catalogue::resolve_locale(tag)
    }

    /// Les reglages courants (ceux du dernier `shell_settings`).
    pub fn settings(&self) -> &ShellSettings {
        &self.settings
    }

    pub fn tray_present(&self) -> bool {
        self.tray_present
    }

    /// Le dernier etat annonce par le serveur ; l'etat par defaut tant qu'aucun n'est arrive.
    pub fn server_state(&self) -> &ServerState {
        &self.server_state
    }

    /// Garde l'etat que le serveur annonce : il remplace le precedent, la coquille n'en recalcule rien.
    pub fn apply_server_state(&mut self, state: ServerState) {
        self.server_state = state;
    }

    /// L'icone est voulue : tant que le reglage `close_to_tray` est actif, ou tant que la fenetre cachee
    /// d'un demarrage reduit n'a pas ete montree (pas d'icone surprise hors de ces deux cas).
    fn tray_wanted(&self) -> bool {
        self.settings.close_to_tray || self.hidden_at_start
    }

    /// Ce qu'il faut faire de l'icone pour que son etat reel suive l'etat voulu.
    fn tray_change(&self) -> TrayChange {
        match (self.tray_wanted(), self.tray_present) {
            (true, false) => TrayChange::Create,
            (true, true) if self.tray_locale != self.tray_locale() => TrayChange::Recreate,
            (false, true) => TrayChange::Remove,
            _ => TrayChange::Keep,
        }
    }

    /// Le lancement demande un demarrage reduit : la fenetre est cachee, l'icone doit exister des maintenant
    /// (avant meme les reglages du serveur) pour qu'on puisse la rouvrir.
    pub fn start_minimized(&mut self) -> TrayChange {
        self.hidden_at_start = true;
        self.tray_change()
    }

    /// La fenetre vient d'etre montree : si elle etait cachee depuis le lancement, l'icone ne se justifie
    /// plus que par `close_to_tray`.
    pub fn on_window_shown(&mut self) -> TrayChange {
        if !self.hidden_at_start {
            return TrayChange::Keep;
        }
        self.hidden_at_start = false;
        self.tray_change()
    }

    /// Prend les reglages annonces et dit quoi faire de l'icone. L'appelant execute puis rend compte par
    /// [`ShellState::tray_created`], [`ShellState::tray_removed`] ou [`ShellState::tray_failed`].
    pub fn apply_settings(&mut self, settings: ShellSettings) -> TrayChange {
        self.settings = settings;
        self.configured = true;
        self.tray_change()
    }

    /// L'icone a ete creee avec les libelles de `locale` (la valeur de [`ShellState::tray_locale`] lue
    /// avant la creation : les reglages ont pu changer entre-temps).
    pub fn tray_created(&mut self, locale: &str) {
        self.tray_present = true;
        self.tray_locale = catalogue::resolve_locale(locale).to_string();
    }

    /// L'icone a ete retiree.
    pub fn tray_removed(&mut self) {
        self.tray_present = false;
    }

    /// La creation de l'icone a echoue : elle n'existe pas, la croix quittera (jamais une fenetre cachee
    /// sans icone pour la rouvrir).
    pub fn tray_failed(&mut self) {
        self.tray_present = false;
    }

    /// La croix, Alt+F4 ou la barre des taches : cacher dans la zone de notification seulement si le reglage
    /// est actif ET que l'icone existe.
    pub fn on_close_requested(&self) -> CloseAction {
        if self.settings.close_to_tray && self.tray_present {
            CloseAction::HideToTray
        } else {
            CloseAction::Quit
        }
    }

    /// Ce que fait une entree du menu de l'icone.
    pub fn on_tray_command(&self, command: TrayCommand) -> ShellAction {
        match command {
            TrayCommand::Open => ShellAction::ShowWindow,
            TrayCommand::SyncNow => ShellAction::RequestSync,
            TrayCommand::Quit => ShellAction::Quit,
        }
    }
}

#[cfg(test)]
mod tests;
