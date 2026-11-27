//! Source facts shared by archive and directory review producers.

use std::path::PathBuf;

use crate::{catalog::LoaderKind, game_import::GameDataEvidence};

use super::PackFormat;

/// A fact whose absence is not necessarily a known zero or empty list.
#[derive(Clone, Debug, PartialEq, Eq)]
pub enum ReviewFact<T> {
    Known(T),
    Unknown,
    NotApplicable,
}

/// The actual local source, not the proposed destination.
#[derive(Clone, Debug, PartialEq, Eq)]
pub enum ImportReviewSource {
    Archive { format: PackFormat, file: PathBuf },
    Directory { game_directory: PathBuf },
}

/// Whether the inspected source can be submitted as-is.
#[derive(Clone, Debug, PartialEq, Eq)]
pub enum ImportReviewStatus {
    Ready,
    NeedsTarget,
    UnverifiedSelectedFiles,
    Unsupported { reason: String },
}

/// Counts of client destination files, not distinct resource-pack or world IDs.
#[derive(Clone, Debug, Default, PartialEq, Eq)]
pub struct ResourceCounts {
    pub resource_packs: usize,
    pub shader_packs: usize,
    pub configs: usize,
    pub saves: usize,
}

/// SHA-256 of the uncompressed content bytes.
#[derive(Clone, Copy, Debug, PartialEq, Eq, PartialOrd, Ord)]
pub struct Sha256Digest(pub [u8; 32]);

impl std::fmt::Display for Sha256Digest {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        for byte in self.0 {
            write!(f, "{byte:02x}")?;
        }
        Ok(())
    }
}

/// One effective permitted overlay file at its game-relative destination.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct OverlayFile {
    pub path: String,
    pub size: u64,
    /// Unknown if reading this file would exceed the inspection budget.
    pub sha256: ReviewFact<Sha256Digest>,
}

/// Source-declared client file selection key, never a guessed publication ID.
#[derive(Clone, Debug, PartialEq, Eq)]
pub enum ReviewDependencyId {
    DigestPinnedDestination(String),
    CurseForge { project_id: u64, file_id: u64 },
}

/// A dependency as declared; only optional entries can be toggled.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct ReviewDependency {
    pub id: ReviewDependencyId,
    pub required: bool,
}

/// Proof-backed identity of the pack itself, not any of its dependencies.
#[non_exhaustive]
#[derive(Clone, Debug, PartialEq, Eq)]
pub enum PublicationIdentity {
    Unknown,
}

/// Snapshot of local source facts. Instance name, target choices and selected
/// optional files belong to the editable draft, never to this snapshot.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct ImportReview {
    pub source: ImportReviewSource,
    pub name: String,
    pub source_version: Option<String>,
    pub minecraft_version: ReviewFact<String>,
    /// `Known(None)` is proven Vanilla; `Unknown` is an unresolved loader.
    pub loader: ReviewFact<Option<(LoaderKind, Option<String>)>>,
    pub client_mods: ReviewFact<usize>,
    pub resources: ReviewFact<ResourceCounts>,
    /// A directory imported by reference reports `NotApplicable`.
    pub overlays: ReviewFact<Vec<OverlayFile>>,
    pub isolation: ReviewFact<GameDataEvidence>,
    pub status: ImportReviewStatus,
    pub dependencies: Vec<ReviewDependency>,
    pub publication: PublicationIdentity,
}
