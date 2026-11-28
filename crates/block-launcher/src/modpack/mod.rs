//! Local modpack inspection and content preparation.

use std::{collections::BTreeSet, fmt};

use serde::{Deserialize, Serialize};

use crate::catalog::LoaderKind;

mod archive;
pub mod batch;
mod candidates;
pub use candidates::{CandidateKey, CandidateTarget, FreshPackReview, PlainCandidate};
mod curseforge;
pub(crate) mod descriptor;
pub(crate) mod initialize;
mod mrpack;
mod plain;
pub(crate) mod prepare;
mod prism;
mod review;

pub(crate) use archive::Admitted;
use archive::validate_pack_path;
pub use archive::{
    extract_overrides, inspect, inspect_for_creation, inspect_for_creation_cancellable,
    inspect_fresh_cancellable, inspect_routes, inspect_routes_cancellable, inspect_with_review,
};
pub use review::{
    ImportReview, ImportReviewSource, ImportReviewStatus, OverlayFile, PublicationIdentity,
    ResourceCounts, ReviewDependency, ReviewDependencyId, ReviewFact, Sha256Digest,
};

#[derive(Clone, Copy, Debug, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum PackFormat {
    Modrinth,
    CurseForge,
    Prism,
    Plain,
}

/// Why an archive's Minecraft target may be used.
#[derive(Clone, Debug, PartialEq, Eq)]
pub enum TargetEvidence {
    Manifest,
    Detected { source: String },
    NeedsSelection,
    UserSelected,
}

/// Inspection is transient: download URLs must not be serialized or logged.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct PackInspection {
    candidate: Option<CandidateKey>,
    pub format: PackFormat,
    pub name: String,
    pub version: Option<String>,
    pub minecraft_version: Option<String>,
    pub loader: Option<(LoaderKind, String)>,
    pub target_evidence: TargetEvidence,
    pub has_mods: bool,
    pub files: Vec<PackFile>,
    pub missing_files: Vec<CurseFile>,
    // A Plain archive's source label comes from the offer, not its bytes.
    plain_source_name: Option<String>,
    content: PackContent,
    content_entries: Vec<ContentEntry>,
    archive_prefix: String,
}

/// Transient result of reviewing one fresh offer, without creating an instance.
#[derive(Debug)]
pub enum FreshInspection {
    Ordinary(Box<PackInspection>),
    Versions(batch::Plans),
}

#[derive(Clone, Debug, PartialEq, Eq, PartialOrd, Ord, Serialize, Deserialize)]
#[serde(deny_unknown_fields)]
struct ContentEntry {
    path: String,
    size: u64,
    directory: bool,
    #[serde(skip)]
    sha256: Option<Sha256Digest>,
}

impl ContentEntry {
    fn same_declaration(&self, other: &Self) -> bool {
        self.path == other.path && self.size == other.size && self.directory == other.directory
    }
}

#[derive(Clone, Debug, PartialEq, Eq, Serialize, Deserialize)]
#[serde(tag = "format", rename_all = "snake_case", deny_unknown_fields)]
enum PackContent {
    Modrinth,
    CurseForge { overrides: String },
    Prism { root: String },
    Plain { root: String },
}

#[derive(Clone, PartialEq, Eq)]
pub struct PackFile {
    pub path: String,
    pub sha1: String,
    pub sha512: String,
    pub size: u64,
    pub urls: Vec<String>,
    pub required: bool,
}

impl fmt::Debug for PackFile {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.debug_struct("PackFile")
            .field("path", &self.path)
            .field("sha1", &self.sha1)
            .field("sha512", &self.sha512)
            .field("size", &self.size)
            .field("url_count", &self.urls.len())
            .field("required", &self.required)
            .finish()
    }
}

#[derive(Clone, Debug, PartialEq, Eq)]
pub struct CurseFile {
    pub project_id: u64,
    pub file_id: u64,
    pub required: bool,
}

/// Optional entries chosen during inspection. Required entries are implicit.
#[derive(Clone, Debug, Default, PartialEq, Eq)]
pub struct PackSelection {
    pub optional_files: BTreeSet<String>,
    pub optional_curse_files: BTreeSet<(u64, u64)>,
}

impl PackInspection {
    fn require_ordinary(&self) -> anyhow::Result<()> {
        anyhow::ensure!(
            self.candidate.is_none(),
            "version candidate requires a candidate-aware writer"
        );
        Ok(())
    }
    fn source_name(&self) -> anyhow::Result<&str> {
        if let Some(original) = &self.plain_source_name {
            anyhow::ensure!(
                original == &self.name,
                "pack name changed; inspect it again"
            );
            return Ok(original);
        }
        Ok(&self.name)
    }

    /// Preview the current draft without changing the original source facts.
    ///
    /// # Errors
    /// Rejects keys that are stale or refer to required entries.
    pub fn review_status(&self, selection: &PackSelection) -> anyhow::Result<ImportReviewStatus> {
        descriptor::validate_selection(self, selection)?;
        Ok(self.status_for_valid_selection(selection))
    }

    fn status_for_valid_selection(&self, selection: &PackSelection) -> ImportReviewStatus {
        if !self.target_confirmed() {
            ImportReviewStatus::NeedsTarget
        } else if self
            .missing_files
            .iter()
            .any(|file| file.selected_by(selection))
        {
            ImportReviewStatus::UnverifiedSelectedFiles
        } else {
            ImportReviewStatus::Ready
        }
    }

    /// The target must be identified by the pack or explicitly chosen.
    #[must_use]
    pub fn target_confirmed(&self) -> bool {
        self.minecraft_version.is_some()
            && !matches!(self.target_evidence, TargetEvidence::NeedsSelection)
    }

    /// Choose an exact target for a plain archive.
    ///
    /// `None` means the user explicitly selected Vanilla. Standard pack targets
    /// are fixed by their manifest and cannot be overridden here.
    ///
    /// # Errors
    /// Rejects non-plain formats, invalid versions and unsupported loader pins.
    pub fn select_target(
        &mut self,
        minecraft_version: String,
        loader: Option<(LoaderKind, String)>,
    ) -> anyhow::Result<()> {
        use anyhow::ensure;
        ensure!(self.format == PackFormat::Plain, "pack target is fixed");
        ensure!(
            self.candidate.is_none()
                || !matches!(self.target_evidence, TargetEvidence::Detected { .. }),
            "the reviewed version has a fixed target"
        );
        ensure!(
            !minecraft_version.trim().is_empty()
                && minecraft_version.len() <= 80
                && !minecraft_version.chars().any(char::is_control)
                && !minecraft_version.contains(['/', '\\']),
            "select an exact Minecraft version"
        );
        let loader = loader
            .map(|(kind, mut version)| {
                if (kind == LoaderKind::Forge
                    || kind == LoaderKind::NeoForge && minecraft_version == "1.20.1")
                    && !version.starts_with(&format!("{minecraft_version}-"))
                {
                    version = format!("{minecraft_version}-{version}");
                }
                match kind {
                    LoaderKind::Vanilla => anyhow::bail!("Vanilla has no loader build"),
                    LoaderKind::Forge => {
                        crate::install::forge::validate_version(&minecraft_version, &version)?;
                    }
                    LoaderKind::NeoForge => {
                        crate::install::neoforge::validate_version(&minecraft_version, &version)?;
                    }
                    LoaderKind::Fabric | LoaderKind::Quilt => {
                        crate::install::fabric::validate_version(&version)?;
                    }
                }
                Ok((kind, version))
            })
            .transpose()?;
        self.minecraft_version = Some(minecraft_version);
        self.loader = loader;
        self.target_evidence = TargetEvidence::UserSelected;
        Ok(())
    }
}

impl CurseFile {
    fn selected_by(&self, selection: &PackSelection) -> bool {
        self.required
            || selection
                .optional_curse_files
                .contains(&(self.project_id, self.file_id))
    }

    #[must_use]
    pub fn project_url(&self) -> String {
        format!("https://www.curseforge.com/projects/{}", self.project_id)
    }
}
