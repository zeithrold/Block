//! Concrete version rows from one validated, immutable Plain game root.
use std::{
    collections::BTreeMap,
    io::{Read, Seek},
};

use anyhow::{Context as _, ensure};
use serde::{Deserialize, Serialize};
use serde_json::Value;
use zip::ZipArchive;

use super::{
    ImportReview, LoaderKind,
    archive::{Entry, relative_path},
    plain,
};
use crate::game_import::{self, ChainError, ChainReason, chain};

const MAX_ROWS: usize = chain::DOCUMENTS * chain::DOCUMENTS;
const MAX_WALK_BYTES: u64 = 8 * chain::CHAIN_BYTES as u64;

#[derive(Clone, Debug, PartialEq, Eq, PartialOrd, Ord, Serialize, Deserialize)]
#[serde(deny_unknown_fields)]
pub struct CandidateKey {
    pub archive_sha256: [u8; 32],
    pub root: String,
    /// Exact path relative to the validated game root.
    pub document: String,
}

#[derive(Clone, Debug, PartialEq, Eq)]
pub enum CandidateTarget {
    Ready {
        minecraft: String,
        loader: Option<(LoaderKind, String)>,
    },
    NeedsTarget {
        minecraft: String,
    },
    Blocked(ChainError),
}

impl CandidateTarget {
    /// Only an otherwise Vanilla chain depends on the chosen game data.
    pub(super) fn with_game_data(self, has_mods: bool) -> Self {
        match self {
            Self::Ready {
                minecraft,
                loader: None,
            }
            | Self::NeedsTarget { minecraft } => {
                if has_mods {
                    Self::NeedsTarget { minecraft }
                } else {
                    Self::Ready {
                        minecraft,
                        loader: None,
                    }
                }
            }
            fixed @ (Self::Ready {
                loader: Some(_), ..
            }
            | Self::Blocked(_)) => fixed,
        }
    }
}

#[derive(Clone, Debug, PartialEq, Eq)]
pub struct PlainCandidate {
    pub key: CandidateKey,
    pub version_id: String,
    pub target: CandidateTarget,
}

/// Shared archive facts are returned once. A row's target, not the root's
/// undetermined target, describes its version and eligibility.
#[derive(Clone, Debug)]
pub enum FreshPackReview {
    Ordinary(ImportReview),
    SingleVersion {
        review: ImportReview,
        candidate: PlainCandidate,
    },
    MultipleVersions {
        common: ImportReview,
        candidates: Vec<PlainCandidate>,
    },
}

struct Profile<'a> {
    path: &'a str,
    size: u64,
    value: Result<Value, ChainReason>,
}

pub(super) fn enumerate(
    archive: &mut ZipArchive<impl Read + Seek>,
    profiles: &[&Entry],
    root: &str,
    digest: [u8; 32],
    has_mods: bool,
    cancel: &tokio_util::sync::CancellationToken,
) -> anyhow::Result<Vec<PlainCandidate>> {
    ensure!(
        profiles.len() <= MAX_ROWS,
        "Plain candidate count exceeds {MAX_ROWS}"
    );
    let mut index = BTreeMap::new();
    let mut budget = chain::CHAIN_BYTES as u64;
    for entry in profiles {
        super::archive::check_cancel(cancel)?;
        let path = relative_path(&entry.path, root).context("profile outside Plain root")?;
        let id = path
            .split('/')
            .nth(1)
            .context("invalid Plain profile path")?;
        let value = if entry.size > chain::DOCUMENT_BYTES as u64 {
            Err(ChainReason::DocumentSize)
        } else {
            budget = budget
                .checked_sub(entry.size)
                .context("Plain distinct version metadata exceeds 32 MiB")?;
            let mut bytes = Vec::new();
            archive
                .by_index(entry.index)?
                .take(entry.size + 1)
                .read_to_end(&mut bytes)?;
            ensure!(
                u64::try_from(bytes.len())? == entry.size,
                "Plain version metadata size changed"
            );
            chain::parse_document(&bytes, id)
        };
        index.insert(
            id,
            Profile {
                path,
                size: entry.size,
                value,
            },
        );
    }
    let mut work = 0_u64;
    let mut rows = Vec::with_capacity(index.len());
    for (&id, profile) in &index {
        super::archive::check_cancel(cancel)?;
        let docs = chain::walk(id, |current, _| {
            let (&id, profile) = index.get_key_value(current).ok_or(ChainReason::Missing)?;
            let value = profile.value.as_ref().map_err(|error| *error)?;
            work += profile.size;
            let parent = value
                .get("inheritsFrom")
                .and_then(Value::as_str)
                .map(str::to_owned);
            Ok((profile.size, parent, (id, value)))
        });
        ensure!(
            work <= MAX_WALK_BYTES,
            "Plain version walk exceeds 256 MiB of logical metadata"
        );
        let target = docs
            .and_then(|docs| target(&docs, id, has_mods))
            .unwrap_or_else(CandidateTarget::Blocked);
        rows.push(PlainCandidate {
            key: CandidateKey {
                archive_sha256: digest,
                root: root.to_owned(),
                document: profile.path.to_owned(),
            },
            version_id: id.to_owned(),
            target,
        });
    }
    rows.sort_unstable_by(|a, b| a.key.document.cmp(&b.key.document));
    Ok(rows)
}

fn target(
    docs: &[(&str, &Value)],
    id: &str,
    has_mods: bool,
) -> Result<CandidateTarget, ChainError> {
    let unsupported = |version: &str| ChainError {
        version: version.into(),
        reason: ChainReason::UnsupportedFormat,
    };
    let minecraft = docs
        .iter()
        .find_map(|(id, _)| game_import::minecraft_version_from_id(id))
        .ok_or_else(|| unsupported(id))?;
    // A main constrains compatible families. Only a declaration supplies a
    // build and therefore a build origin (including for an empty build).
    let mut main = None;
    let mut pin = None;
    for &(origin, value) in docs {
        if let Some(class) = value.get("mainClass").and_then(Value::as_str) {
            let families = game_import::main_class_loaders(class);
            if families.is_empty() {
                return Err(unsupported(origin));
            }
            main.get_or_insert((origin, families));
        }
        for (family, raw_build) in game_import::declared_loaders(value, origin) {
            let build = plain::loader_version(&plain::catalog_kind(family), &minecraft, &raw_build);
            match &pin {
                None => pin = Some((origin, family, build)),
                Some((source, selected_family, selected_build)) => {
                    if family != *selected_family || (origin == *source && build != *selected_build)
                    {
                        return Err(unsupported(origin));
                    }
                }
            }
        }
    }
    let (origin, families) = main.ok_or_else(|| unsupported(id))?;
    let loader = if let Some((source, family, build)) = pin {
        if !families.contains(&family) {
            return Err(unsupported(origin));
        }
        let kind = plain::catalog_kind(family);
        plain::validate_build(&kind, &minecraft, &build).map_err(|_| unsupported(source))?;
        Some((kind, build))
    } else if families == [game_import::LoaderKind::Vanilla] {
        None
    } else {
        return Err(unsupported(origin));
    };
    Ok(CandidateTarget::Ready { minecraft, loader }.with_game_data(has_mods))
}
