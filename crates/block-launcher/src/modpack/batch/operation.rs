//! Immutable confirmation for concrete Plain candidates (Managed, Isolated, no optional declarations).
//! The caller holds the storage lease and supplies a validated, stable, launcher-private
//! data-root namespace, never a path from the archive. No untrusted writer may swap its entries.
//! Freeze only after explicit confirmation of source, target, projection, conflicts and capacity.
//! Issue separate first-insert permissions bound to these exact IDs/decisions BEFORE publish.
//! Neither a fresh nor a reopened header authorizes insertion or permission regeneration.

use std::{
    collections::BTreeSet,
    fs::{File, symlink_metadata},
    io::{Read as _, Write as _},
    path::{Path, PathBuf},
};

use anyhow::{Context as _, Result, bail, ensure};
use serde::{Deserialize, Serialize};
use uuid::Uuid;

use super::GameSource;
use crate::{
    catalog::{LoaderKind, validate_name},
    modpack::{
        CandidateKey, CandidateTarget, PlainCandidate, archive::PortablePaths, plain,
        validate_pack_path,
    },
};

const MAX_ROWS: usize = 256;
const MAX_BYTES: usize = 1024 * 1024;

#[derive(Debug, PartialEq, Eq, Serialize, Deserialize)]
#[serde(deny_unknown_fields)]
pub(crate) struct SourceOffer {
    /// Original local picker hint only. Never opened here; replacement locators live elsewhere.
    pub(crate) locator: PathBuf,
    pub(crate) label: String,
}

#[derive(Debug, PartialEq, Eq, Serialize, Deserialize)]
#[serde(deny_unknown_fields)]
pub(crate) struct Pin {
    pub(crate) minecraft: String,
    pub(crate) loader: Option<(LoaderKind, String)>,
}

pub(crate) struct Selection {
    pub(crate) candidate: PlainCandidate,
    pub(crate) name: String,
    pub(crate) source: GameSource,
    pub(crate) explicit_target: Option<Pin>,
}

#[derive(Debug, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub(crate) enum Target {
    Detected(Pin),
    Selected(Pin),
}

#[derive(Debug, PartialEq, Eq, Serialize, Deserialize)]
#[serde(deny_unknown_fields)]
pub(crate) struct Item {
    pub(crate) key: CandidateKey,
    pub(crate) instance: Uuid,
    pub(crate) source: GameSource,
    pub(crate) target: Target,
    pub(crate) name: String,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
pub(crate) struct OperationId(pub(crate) Uuid);

impl OperationId {
    fn path(self, namespace: &Path) -> PathBuf {
        namespace.join(format!("{}.json", self.0.hyphenated()))
    }
}

#[derive(Debug, PartialEq, Eq, Serialize, Deserialize)]
#[serde(deny_unknown_fields)]
pub(crate) struct Header {
    version: u8,
    pub(crate) operation: OperationId,
    pub(crate) offer: SourceOffer,
    pub(crate) items: Vec<Item>,
}

/// Only a new confirmation can publish. Recovery gets a record, not this capability.
pub(crate) struct Confirmation {
    header: Header,
    encoded: Vec<u8>,
}

impl Confirmation {
    pub(crate) fn freeze(offer: SourceOffer, selection: Vec<Selection>) -> Result<Self> {
        ensure!(
            (1..=MAX_ROWS).contains(&selection.len()),
            "invalid selection count"
        );
        let mut items = Vec::with_capacity(selection.len());
        for choice in selection {
            let candidate = choice.candidate;
            ensure!(
                document_id(&candidate.key.document)? == candidate.version_id,
                "candidate ID mismatch"
            );
            let target = match (candidate.target, choice.explicit_target) {
                (CandidateTarget::Ready { minecraft, loader }, None) => {
                    Target::Detected(Pin { minecraft, loader })
                }
                (CandidateTarget::Ready { .. }, Some(_)) => bail!("cannot override a fixed target"),
                (CandidateTarget::NeedsTarget { .. }, Some(pin)) => Target::Selected(pin),
                (CandidateTarget::NeedsTarget { .. }, None) => bail!("select an exact target"),
                (CandidateTarget::Blocked(reason), _) => return Err(reason.into()),
            };
            items.push(Item {
                key: candidate.key,
                instance: Uuid::new_v4(),
                source: choice.source,
                target,
                name: choice.name,
            });
        }
        let header = Header {
            version: 1,
            operation: OperationId(Uuid::new_v4()),
            offer,
            items,
        };
        header.validate()?;
        let encoded = serde_json::to_vec(&header)?;
        ensure!(
            encoded.len() <= MAX_BYTES,
            "confirmation exceeds byte limit"
        );
        Ok(Self { header, encoded })
    }

    pub(crate) const fn header(&self) -> &Header {
        &self.header
    }

    /// Do not call until the independent insertion permissions have been issued.
    /// Any existing entry, even identical content, is a conflict; never repair or replace it.
    pub(crate) fn publish(self, namespace: &Path) -> Result<()> {
        let mut temp = tempfile::NamedTempFile::new_in(namespace)?;
        temp.as_file_mut().write_all(&self.encoded)?;
        temp.as_file().sync_all()?;
        temp.persist_noclobber(self.header.operation.path(namespace))
            .map_err(|e| e.error)?;
        Ok(())
    }
}

fn document_id(document: &str) -> Result<&str> {
    let (id, leaf) = document
        .strip_prefix("versions/")
        .and_then(|rest| rest.split_once('/'))
        .context("invalid candidate document")?;
    ensure!(
        !id.is_empty()
            && id.len() <= 256
            && !matches!(id, "latest-release" | "latest-snapshot")
            && leaf.strip_suffix(".json") == Some(id),
        "invalid version document"
    );
    Ok(id)
}

impl Header {
    fn validate(&self) -> Result<()> {
        ensure!(self.version == 1, "unsupported confirmation version");
        ensure!(
            (1..=MAX_ROWS).contains(&self.items.len()),
            "invalid header item count"
        );
        let locator = self
            .offer
            .locator
            .to_str()
            .context("non-UTF-8 archive locator")?;
        ensure!(
            self.offer.locator.is_absolute()
                && locator.len() <= 4096
                && !locator.chars().any(char::is_control),
            "invalid original archive locator"
        );
        validate_name(&self.offer.label)?;
        let first = &self.items.first().context("empty confirmation")?.key;
        ensure!(first.root.len() <= 1024, "archive root too long");
        if !first.root.is_empty() {
            validate_pack_path(&first.root)?;
        }
        let mut documents = PortablePaths::default();
        let mut ids = BTreeSet::from([self.operation.0]);
        for item in &self.items {
            ensure!(ids.insert(item.instance), "duplicate confirmation UUID");
            ensure!(
                item.key.root == first.root && item.key.archive_sha256 == first.archive_sha256,
                "selection spans archives or game roots"
            );
            document_id(&item.key.document)?;
            documents.entry(&item.key.document, false)?;
            validate_name(&item.name)?;
            let (Target::Detected(pin) | Target::Selected(pin)) = &item.target;
            ensure!(
                !pin.minecraft.trim().is_empty()
                    && pin.minecraft.len() <= 80
                    && !pin.minecraft.contains('/')
                    && !matches!(pin.minecraft.as_str(), "latest-release" | "latest-snapshot"),
                "invalid concrete Minecraft target"
            );
            validate_pack_path(&pin.minecraft)?;
            if let Some((kind, build)) = &pin.loader {
                ensure!(build.len() <= 128, "loader build too long");
                plain::validate_build(kind, &pin.minecraft, build)?;
            }
        }
        ensure!(
            ids.iter()
                .all(|id| id.get_version() == Some(uuid::Version::Random)
                    && id.get_variant() == uuid::Variant::RFC4122),
            "invalid confirmation UUID"
        );
        Ok(())
    }

    /// Read exactly the requested record. No search, adoption, source I/O or write on error.
    pub(crate) fn reopen(namespace: &Path, operation: OperationId) -> Result<Self> {
        let path = operation.path(namespace);
        ensure!(
            symlink_metadata(&path)?.is_file(),
            "header is not a regular file"
        );
        let mut bytes = Vec::new();
        File::open(path)?
            .take(u64::try_from(MAX_BYTES)? + 1)
            .read_to_end(&mut bytes)?;
        ensure!(bytes.len() <= MAX_BYTES, "confirmation exceeds byte limit");
        let header: Self = serde_json::from_slice(&bytes)?;
        header.validate()?;
        ensure!(
            header.operation == operation,
            "confirmation filename/ID mismatch"
        );
        // v1 has one spelling: no positional structs, missing option fields, UUID aliases or suffixes.
        ensure!(
            serde_json::to_vec(&header)? == bytes,
            "noncanonical confirmation"
        );
        Ok(header)
    }
}

#[cfg(all(test, unix))]
mod write_failure;

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn foreign_header_survives_confirmation_publication() -> Result<()> {
        let dir = tempfile::tempdir()?;
        let candidate = PlainCandidate {
            key: CandidateKey {
                archive_sha256: [7; 32],
                root: String::new(),
                document: "versions/Garden/Garden.json".into(),
            },
            version_id: "Garden".into(),
            target: CandidateTarget::Ready {
                minecraft: "1.20.1".into(),
                loader: None,
            },
        };
        let offer = SourceOffer {
            locator: dir.path().join("garden.zip"),
            label: "Garden".into(),
        };
        let choice = Selection {
            candidate,
            name: "My game".into(),
            source: GameSource::SharedRoot,
            explicit_target: None,
        };
        let pending = Confirmation::freeze(offer, vec![choice])?;
        let path = pending.header().operation.path(dir.path());
        std::fs::write(&path, b"foreign record")?;
        assert!(pending.publish(dir.path()).is_err());
        assert_eq!(std::fs::read(path)?, b"foreign record");
        Ok(())
    }
}
