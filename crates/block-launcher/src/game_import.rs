//! Read-only discovery and explicit data-location selection for existing games.

use crate::catalog::DataPolicy;
use anyhow::{Context as _, ensure};
use serde::{Deserialize, Serialize};
use std::path::{Path, PathBuf};

pub(crate) mod chain;
pub use chain::{ChainError, ChainReason};
mod classification;
mod directory_review;
mod discovery;
mod filtering;
mod metadata;
mod profiles;
pub(crate) use classification::{
    declared_loaders, detect_loader, is_known_main_class, looks_like_minecraft_version,
    main_class_loaders, minecraft_version_from_id,
};
pub use directory_review::inspect_directory;
pub use discovery::discover;
pub(crate) use filtering::{ComponentKey, Exclusion, GameCategory};

/// A bare ID identifies a selection but cannot authorize registration.
#[derive(Debug, Clone, Serialize, Deserialize)]
#[serde(untagged)]
pub enum LocalVersion {
    Direct(String),
    Reviewed(ReviewedVersion),
    Invalid { selected: String, error: ChainError },
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ReviewedVersion {
    selected: String,
    root: PathBuf,
    // Only discovery can supply the review receipt; serialized input is a selection.
    #[serde(skip_deserializing)]
    documents: Vec<chain::Identity>,
}

impl From<&str> for LocalVersion {
    fn from(id: &str) -> Self {
        Self::Direct(id.to_owned())
    }
}

impl std::ops::Deref for LocalVersion {
    type Target = str;
    fn deref(&self) -> &str {
        match self {
            Self::Direct(id) | Self::Invalid { selected: id, .. } => id,
            Self::Reviewed(review) => &review.selected,
        }
    }
}

impl LocalVersion {
    fn reviewed(root: &Path, selected: &str, docs: &[chain::Document]) -> Self {
        Self::Reviewed(ReviewedVersion {
            selected: selected.into(),
            root: root.into(),
            documents: docs.iter().map(|d| d.identity.clone()).collect(),
        })
    }

    fn verify(&self, root: &Path, docs: &[chain::Document]) -> Result<(), ChainError> {
        let changed = |id: &str| ChainError {
            version: id.into(),
            reason: ChainReason::Changed,
        };
        match self {
            Self::Invalid { error, .. } => Err(error.clone()),
            Self::Direct(_) => Err(ChainError {
                version: self.to_string(),
                reason: ChainReason::MissingReview,
            }),
            Self::Reviewed(review) => {
                if review.documents.is_empty() {
                    return Err(ChainError {
                        version: self.to_string(),
                        reason: ChainReason::MissingReview,
                    });
                }
                if review.root != root {
                    return Err(changed(self));
                }
                for (doc, expected) in docs.iter().zip(&review.documents) {
                    if doc.identity != *expected {
                        return Err(changed(doc.id()));
                    }
                }
                if docs.len() != review.documents.len() {
                    return Err(changed(self));
                }
                Ok(())
            }
        }
    }
}

#[derive(Debug, Clone, Default)]
pub struct DiscoveryRoots {
    /// The adjacent `.minecraft` directory, when present.
    pub adjacent_minecraft: Option<PathBuf>,
    /// An official launcher data directory containing launcher profile files.
    pub official_launcher: Option<PathBuf>,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum SourceKind {
    AdjacentMinecraft,
    OfficialLauncher,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ImportSourceReport {
    pub kind: SourceKind,
    pub root: PathBuf,
    pub candidates_found: usize,
    pub warning: Option<String>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct GameCandidate {
    /// Stable for the duration of one discovery result; suitable for UI keys.
    pub id: String,
    pub source: SourceKind,
    pub source_root: PathBuf,
    /// Profile label when available, otherwise a directory-derived label.
    pub name: String,
    pub resource_directory: PathBuf,
    pub version_id: Option<LocalVersion>,
    pub data: GameDataEvidence,
    pub configured_version: Option<String>,
    pub minecraft_version: Option<String>,
    pub loader: Option<DetectedLoader>,
    pub latest_release: Option<String>,
    pub latest_snapshot: Option<String>,
    pub importable: bool,
    pub unsupported_reason: Option<String>,
    pub metadata_warning: Option<String>,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct DetectedLoader {
    pub kind: LoaderKind,
    pub version: Option<String>,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum LoaderKind {
    Vanilla,
    Fabric,
    Quilt,
    Forge,
    NeoForge,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct DiscoveryReport {
    pub sources: Vec<ImportSourceReport>,
    /// One item per identifiable launch configuration, including unsupported
    /// configurations so the UI can explain why they cannot be imported.
    pub candidates: Vec<GameCandidate>,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(tag = "kind", rename_all = "snake_case")]
pub enum GameDataEvidence {
    Shared { directory: PathBuf },
    Isolated { directory: PathBuf },
    Unknown,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ImportSelection {
    pub candidate: GameCandidate,
    pub data_policy: DataPolicy,
    pub game_directory: PathBuf,
}

impl GameCandidate {
    pub(crate) fn verify_review(
        &self,
        root: &Path,
        version: &LocalVersion,
    ) -> Result<(), ChainError> {
        let changed = || ChainError {
            version: version.to_string(),
            reason: ChainReason::Changed,
        };
        for offered in [&self.source_root, &self.resource_directory] {
            if !offered.canonicalize().is_ok_and(|path| path == root) {
                return Err(changed());
            }
        }
        let docs = chain::read_chain(root, version)?;
        version.verify(root, &docs)?;
        let (mc, loader) = metadata::launch_identity(&docs, version)?;
        if self.minecraft_version.as_ref() != Some(&mc) || self.loader.as_ref() != Some(&loader) {
            return Err(changed());
        }
        Ok(())
    }

    /// Return the exact offered location without creating directories.
    /// # Errors
    /// Rejects unresolved version IDs, files, unsafe aliases and shared collisions.
    pub fn data_directory(&self, policy: DataPolicy) -> anyhow::Result<PathBuf> {
        let root = crate::catalog::normalize_directory(&self.resource_directory)?;
        let selected = match (&self.data, policy) {
            (GameDataEvidence::Shared { directory }, DataPolicy::Shared)
            | (GameDataEvidence::Isolated { directory }, DataPolicy::Isolated) => directory.clone(),
            (GameDataEvidence::Isolated { .. } | GameDataEvidence::Unknown, DataPolicy::Shared) => {
                root.clone()
            }
            (GameDataEvidence::Shared { .. } | GameDataEvidence::Unknown, DataPolicy::Isolated) => {
                let id = self
                    .version_id
                    .as_deref()
                    .context("No concrete local version is selected")?;
                ensure!(
                    metadata::safe_version_id(id)
                        && !matches!(id, "latest-release" | "latest-snapshot"),
                    "Invalid concrete local version ID"
                );
                let path = root.join("versions").join(id);
                if let GameDataEvidence::Shared { directory } = &self.data {
                    let shared = crate::catalog::normalize_directory(directory)?;
                    if crate::catalog::normalize_directory(&path)? == shared {
                        let alternate =
                            crate::catalog::normalize_directory(&path.join(".minecraft"))?;
                        ensure!(
                            alternate != shared,
                            "Isolated game directory aliases the shared location"
                        );
                        return Ok(alternate);
                    }
                }
                path
            }
        };
        crate::catalog::normalize_directory(&selected)
    }
}

#[cfg(test)]
mod evidence_tests;
#[cfg(test)]
mod tests;
