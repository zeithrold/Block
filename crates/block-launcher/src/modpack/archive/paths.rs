use std::collections::BTreeMap;

use crate::game_import::ComponentKey;
use anyhow::ensure;

pub(super) fn reserved(path: &str) -> bool {
    ComponentKey::new(path.split('/').next().unwrap_or_default())
        .as_str()
        .starts_with(".block-")
}

#[derive(Default)]
pub(in crate::modpack) struct PortablePaths(BTreeMap<String, PathKind>);

struct PathKind {
    spelling: String,
    directory: bool,
    explicit: bool,
}

impl PortablePaths {
    pub(in crate::modpack) fn declaration(&mut self, path: &str) -> anyhow::Result<()> {
        ensure!(
            !reserved(path) && !super::excluded(path, false),
            "pack declares a file reserved for launcher or credential data"
        );
        self.record(path, false, false)
    }

    pub(in crate::modpack) fn entry(&mut self, path: &str, directory: bool) -> anyhow::Result<()> {
        self.record(path, directory, false)
    }

    pub(super) fn overlay(&mut self, path: &str, directory: bool) -> anyhow::Result<()> {
        ensure!(
            !reserved(path),
            "pack content uses a reserved launcher path"
        );
        self.record(path, directory, true)
    }

    fn record(&mut self, path: &str, directory: bool, allow_overlay: bool) -> anyhow::Result<()> {
        validate_pack_path(path)?;
        let mut parts = path.split('/').peekable();
        let mut key = String::new();
        while let Some(part) = parts.next() {
            if !key.is_empty() {
                key.push('/');
            }
            key.push_str(ComponentKey::new(part).as_str());
            let leaf = parts.peek().is_none();
            let want_directory = !leaf || directory;
            if let Some(old) = self.0.get_mut(&key) {
                ensure!(old.spelling == part, "pack paths have equivalent spellings");
                ensure!(
                    old.directory == want_directory,
                    "pack has conflicting file and directory paths"
                );
                if leaf {
                    ensure!(!old.explicit || allow_overlay, "pack has a duplicate path");
                    old.explicit = true;
                }
            } else {
                self.0.insert(
                    key.clone(),
                    PathKind {
                        spelling: part.to_owned(),
                        directory: want_directory,
                        explicit: leaf,
                    },
                );
            }
        }
        Ok(())
    }
}

/// Portable paths cannot alias a parent, a platform root, or another spelling.
pub(in crate::modpack) fn validate_pack_path(path: &str) -> anyhow::Result<()> {
    ensure!(!path.is_empty(), "empty pack path");
    ensure!(
        !path.contains(['\\', ':', '\0']) && !path.starts_with('/'),
        "pack path is not a relative portable path"
    );
    for part in path.split('/') {
        ensure!(
            !part.is_empty()
                && part != "."
                && part != ".."
                && !part.ends_with(['.', ' '])
                && !part.contains(['<', '>', '"', '|', '?', '*'])
                && !part.chars().any(char::is_control),
            "pack path contains an unsafe component"
        );
        let stem = part
            .split('.')
            .next()
            .unwrap_or_default()
            .to_ascii_uppercase();
        ensure!(
            !matches!(stem.as_str(), "CON" | "PRN" | "AUX" | "NUL")
                && !(stem.len() == 4
                    && (stem.starts_with("COM") || stem.starts_with("LPT"))
                    && matches!(stem.as_bytes()[3], b'1'..=b'9')),
            "pack path uses a reserved filename"
        );
    }
    Ok(())
}
