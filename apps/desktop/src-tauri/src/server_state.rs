//! L'etat que le serveur publie a la coquille (evenement `server_state`, ADR 0045) : ce que la coquille garde et
//! affiche, sans rien recalculer.
//!
//! Le serveur compose tout : la ligne d'etat et les lignes du travail en cours dans la langue du joueur, l'alerte
//! (une action du joueur est attendue) et l'occupation de la page (un clip se rend dans la page : elle ne se decharge
//! pas avant la fin). La coquille ne lit ni la synchronisation, ni les jetons, ni les files : elle recoit.

/// Le dernier etat annonce par le serveur.
#[derive(Debug, Clone, PartialEq, Eq, Default)]
pub struct ServerState {
    /// La ligne d'etat (« Derniere synchro il y a 12 min »), deja dans la langue du joueur.
    pub status: String,
    /// Une ligne par travail en cours ; vide quand rien ne tourne.
    pub work: Vec<String>,
    /// Une action du joueur est attendue (reconnexion Xbox).
    pub alert: bool,
    /// La page porte un travail qui doit finir avant qu'elle soit dechargee (le rendu d'un clip).
    pub page_busy: bool,
}
