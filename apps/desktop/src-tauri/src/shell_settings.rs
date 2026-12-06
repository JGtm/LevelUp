//! Les reglages que le serveur annonce a la coquille (evenement `shell_settings`, ADR 0045 D-2) et ce que la
//! coquille en decide, sans fenetre ni tauri : la machine d'etats de la zone de notification (lot L21.c).
//!
//! Le serveur reste la source des reglages (`close_to_tray`, `native_notifications`, `start_with_windows`) ;
//! la coquille ne les lit pas dans un fichier, elle les recoit : une fois le serveur pret, puis a chaque
//! changement. [`ShellState`] decide : l'icone existe-t-elle, la croix decharge-t-elle la page ou quitte-t-elle,
//! que fait chaque entree du menu. Le binaire (`main.rs`) execute ces decisions sur la vraie fenetre.
//!
//! Invariant : la fenetre n'est jamais cachee ni detruite sans que l'icone, seul moyen de la rouvrir, existe. Si la
//! creation de l'icone echoue, la croix quitte.

use std::sync::atomic::{AtomicBool, Ordering};

use crate::catalogue;
use crate::server_state::ServerState;
use crate::tray_view::{TrayView, tray_view};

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
    /// Decharger la page (la fenetre est detruite) ; le serveur continue, l'icone la recree.
    Unload,
    /// Un clip se rend dans la page : cacher la fenetre, puis decharger la page quand le serveur la dit libre.
    HideUntilIdle,
    /// Quitter : la sequence d'arret propre (fermeture de stdin, attente de `stopped`).
    Quit,
}

/// Ce que l'application doit faire de la fenetre apres un etat du serveur.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum WindowChange {
    /// Le rendu qui retenait la page cachee est fini : la decharger.
    Unload,
    /// Rien a faire.
    Keep,
}

/// Ce que devient une sortie que tauri demande sans code (la derniere fenetre a disparu, fin de session).
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum ExitDecision {
    /// La page a ete dechargee a dessein : l'application vit sans fenetre, le serveur continue.
    KeepRunning,
    /// La sequence d'arret propre.
    Close,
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
    /// La page a ete dechargee a dessein (fenetre detruite par la croix) : l'application vit sans fenetre.
    page_unloaded: bool,
    /// La croix a cache la fenetre pendant un rendu : la page se decharge quand le serveur la dit libre.
    unload_pending: bool,
    /// Ce que l icone montre en ce moment (`None` : rien n a encore ete dessine depuis sa creation).
    shown_view: Option<TrayView>,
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

    /// Garde l'etat que le serveur annonce : il remplace le precedent, la coquille n'en recalcule rien. Si la croix a
    /// cache la fenetre le temps d'un rendu et que le serveur dit la page libre, la page se decharge (une fois).
    pub fn apply_server_state(&mut self, state: ServerState) -> WindowChange {
        let idle = !state.page_busy;
        self.server_state = state;
        if self.unload_pending && idle {
            self.unload_pending = false;
            return WindowChange::Unload;
        }
        WindowChange::Keep
    }

    /// Ce que l icone doit montrer maintenant, seulement s il differe de ce qu elle montre (menu, bulle, pastille) ;
    /// `None` sans icone ou quand rien ne change. A rappeler apres chaque creation de l icone.
    pub fn tray_view_to_show(&mut self) -> Option<TrayView> {
        if !self.tray_present {
            return None;
        }
        let view = tray_view(&self.server_state);
        if self.shown_view.as_ref() == Some(&view) {
            return None;
        }
        self.shown_view = Some(view.clone());
        Some(view)
    }

    /// Vrai quand la page a ete dechargee a dessein et que la fenetre n'a pas ete recreee.
    pub fn page_unloaded(&self) -> bool {
        self.page_unloaded
    }

    /// La fenetre va etre detruite (croix, ou fin du rendu qui la retenait) : a appeler AVANT la destruction, pour
    /// que la sortie que demande tauri quand la derniere fenetre disparait trouve l'application voulue sans fenetre.
    pub fn window_unloaded(&mut self) {
        self.page_unloaded = true;
        self.unload_pending = false;
    }

    /// La destruction a echoue : la fenetre existe encore.
    pub fn unload_failed(&mut self) {
        self.page_unloaded = false;
    }

    /// La fenetre a ete recreee (« Ouvrir », clic sur l'icone ou sur une notification, serveur mort, « Quitter »).
    pub fn window_recreated(&mut self) {
        self.page_unloaded = false;
    }

    /// Une sortie demandee sans code : sans fenetre voulue, l'application continue ; sinon l'arret propre.
    pub fn on_exit_requested(&self) -> ExitDecision {
        if self.page_unloaded {
            ExitDecision::KeepRunning
        } else {
            ExitDecision::Close
        }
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
    /// plus que par `close_to_tray`. Rouverte pendant le rendu qui la retenait cachee, la page reste chargee.
    pub fn on_window_shown(&mut self) -> TrayChange {
        self.unload_pending = false;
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
        self.shown_view = None;
        self.tray_locale = catalogue::resolve_locale(locale).to_string();
    }

    /// L'icone a ete retiree.
    pub fn tray_removed(&mut self) {
        self.tray_present = false;
        self.shown_view = None;
    }

    /// La creation de l'icone a echoue : elle n'existe pas, la croix quittera (jamais une fenetre cachee
    /// sans icone pour la rouvrir).
    pub fn tray_failed(&mut self) {
        self.tray_present = false;
        self.shown_view = None;
    }

    /// La croix, Alt+F4 ou la barre des taches. Vers la zone de notification seulement si le reglage est actif ET
    /// que l'icone existe : la page se decharge, sauf pendant le rendu d'un clip (le serveur dit la page occupee) ou
    /// la fenetre se cache et la page se decharge a la fin du rendu. Sinon l'arret propre.
    pub fn on_close_requested(&mut self) -> CloseAction {
        if !(self.settings.close_to_tray && self.tray_present) {
            return CloseAction::Quit;
        }
        if self.server_state.page_busy {
            self.unload_pending = true;
            CloseAction::HideUntilIdle
        } else {
            CloseAction::Unload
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
