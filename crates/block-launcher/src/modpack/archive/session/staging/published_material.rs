//! A read-only integrity checkpoint for disposable, immutable test material.
//! The expected binding and manifest come from outside the tree. Neither a match
//! nor any claim supplied alongside the tree establishes first-insert authority.

use std::{
    collections::BTreeMap,
    fmt,
    fs::{self, File},
    io::{Read as _, sink},
    path::Path,
};

use anyhow::{Context as _, Result};
use uuid::Uuid;

use super::{CancellationToken, CandidateKey, Sha256Digest, batch, check_cancel};
use crate::modpack::archive::{PortablePaths, intake::hash_copy};
use batch::{
    ItemOutput, ProjectedBytes, ProjectedEntries, ProjectedOutput, operation::OperationId,
};

#[derive(Clone, Copy, PartialEq, Eq)]
struct Binding<'a> {
    operation: OperationId,
    instance: Uuid,
    key: &'a CandidateKey,
}

struct OfferedMaterial<'a> {
    claimed: Binding<'a>,
    root: &'a Path,
}

enum Entry {
    Directory,
    File {
        length: ProjectedBytes,
        digest: Sha256Digest,
    },
}

struct ExpectedManifest<'a> {
    binding: Binding<'a>,
    entries: BTreeMap<&'a str, Entry>,
}

#[derive(Debug, PartialEq, Eq)]
enum Rejection {
    Binding,
    Budget,
    Kind,
    Extra,
    Missing,
    Length,
    Digest,
}

impl fmt::Display for Rejection {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str(match self {
            Self::Binding => "material identity differs from the trusted binding",
            Self::Budget => "manifest exceeds the projected item budget",
            Self::Kind => "material entry has the wrong kind",
            Self::Extra => "material contains an unexpected entry",
            Self::Missing => "material is missing an expected entry",
            Self::Length => "material file has the wrong length",
            Self::Digest => "material file has the wrong digest",
        })
    }
}

impl std::error::Error for Rejection {}

impl ExpectedManifest<'_> {
    /// The fixture owns the entire tree and its ancestors; no mutation or replacement
    /// may occur during this check. Nothing here acquires or substitutes for that lease.
    fn verify(&self, offered: OfferedMaterial<'_>, cancel: &CancellationToken) -> Result<()> {
        check_cancel(cancel)?;
        if self.binding != offered.claimed {
            return Err(Rejection::Binding.into());
        }
        self.check_manifest(cancel)?;
        if !fs::symlink_metadata(offered.root)?.is_dir() {
            return Err(Rejection::Kind.into());
        }
        let mut pending = vec![""];
        let mut remaining = self.entries.len();
        while let Some(parent) = pending.pop() {
            check_cancel(cancel)?;
            for child in fs::read_dir(offered.root.join(parent))? {
                check_cancel(cancel)?;
                let child = child?;
                let name = child.file_name();
                let name = name.to_str().ok_or(Rejection::Extra)?;
                let relative = if parent.is_empty() {
                    name.to_owned()
                } else {
                    format!("{parent}/{name}")
                };
                let (&path, entry) = self
                    .entries
                    .get_key_value(relative.as_str())
                    .ok_or_else(|| anyhow::Error::new(Rejection::Extra).context(relative))?;
                let kind = child.file_type()?;
                match entry {
                    Entry::Directory if kind.is_dir() => pending.push(path),
                    Entry::File { length, digest } if kind.is_file() => {
                        let file = File::open(child.path())?;
                        if file.metadata()?.len() != length.0 {
                            return Err(
                                anyhow::Error::new(Rejection::Length).context(path.to_owned())
                            );
                        }
                        // One sentinel byte beyond the trusted length, even if metadata lied.
                        let limit = length.0.checked_add(1).ok_or(Rejection::Budget)?;
                        let (actual_length, hash) = hash_copy(file.take(limit), sink(), cancel)?;
                        if actual_length != length.0 {
                            return Err(
                                anyhow::Error::new(Rejection::Length).context(path.to_owned())
                            );
                        }
                        if Sha256Digest(hash) != *digest {
                            return Err(
                                anyhow::Error::new(Rejection::Digest).context(path.to_owned())
                            );
                        }
                    }
                    Entry::Directory | Entry::File { .. } => {
                        return Err(anyhow::Error::new(Rejection::Kind).context(path.to_owned()));
                    }
                }
                remaining = remaining.checked_sub(1).ok_or(Rejection::Extra)?;
            }
        }
        check_cancel(cancel)?;
        if remaining != 0 {
            return Err(Rejection::Missing.into());
        }
        Ok(())
    }

    fn check_manifest(&self, cancel: &CancellationToken) -> Result<()> {
        let mut output = ProjectedOutput {
            entries: ProjectedEntries(u64::try_from(self.entries.len())?),
            ..ProjectedOutput::default()
        };
        ItemOutput::check(output).map_err(|_| Rejection::Budget)?;
        let mut paths = PortablePaths::default();
        for (&path, entry) in &self.entries {
            check_cancel(cancel)?;
            paths
                .entry(path, matches!(entry, Entry::Directory))
                .with_context(|| format!("invalid expected path {path}"))?;
            if let Some((parent, _)) = path.rsplit_once('/')
                && !matches!(self.entries.get(parent), Some(Entry::Directory))
            {
                return Err(anyhow::Error::new(Rejection::Missing).context(parent.to_owned()));
            }
            if let Entry::File { length, .. } = entry {
                output.bytes.0 = output
                    .bytes
                    .0
                    .checked_add(length.0)
                    .ok_or(Rejection::Budget)?;
            }
        }
        ItemOutput::check(output).map_err(|_| Rejection::Budget)?;
        Ok(())
    }
}

mod tests;
