//! `Cargo.lock` n'embarque aucune version de `glib` touchée par GHSA-wrw7-89jp-8q8g (itérateurs de
//! `VariantStrIter`, corrigés en 0.20.0). `glib` arrive par tauri (gtk, webkit2gtk) sur les seules cibles Linux :
//! il n'est pas compilé dans l'application Windows, mais il figure dans le fichier de verrouillage livré.

const LOCKFILE: &str = include_str!("../Cargo.lock");
const FIRST_FIXED: (u32, u32) = (0, 20);

/// Versions (majeure, mineure) de chaque paquet `name` du fichier de verrouillage.
fn locked_versions(lockfile: &str, name: &str) -> Vec<(u32, u32)> {
    let header = format!("name = \"{name}\"");
    let mut lines = lockfile.lines();
    let mut versions = Vec::new();
    while let Some(line) = lines.next() {
        if line != header {
            continue;
        }
        let version = lines
            .next()
            .and_then(|l| l.strip_prefix("version = \""))
            .expect("version attendue apres le nom");
        let mut parts = version.split('.').map(|p| p.parse::<u32>().expect("numero de version"));
        versions.push((parts.next().unwrap(), parts.next().unwrap()));
    }
    versions
}

#[test]
fn glib_is_not_a_vulnerable_version() {
    for version in locked_versions(LOCKFILE, "glib") {
        assert!(
            version >= FIRST_FIXED,
            "glib {version:?} est touche par GHSA-wrw7-89jp-8q8g : monter tauri (gtk >= 0.19)"
        );
    }
}

#[test]
fn locked_versions_reads_the_lockfile_format() {
    let sample = "[[package]]\nname = \"glib\"\nversion = \"0.18.5\"\n\n[[package]]\nname = \"glib-sys\"\nversion = \"0.18.1\"\n";
    assert_eq!(locked_versions(sample, "glib"), vec![(0, 18)]);
    assert!(!locked_versions(LOCKFILE, "tauri").is_empty());
}
