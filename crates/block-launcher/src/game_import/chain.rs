//! Read only the concrete local manifests named by an inheritance chain.
use std::{
    fmt, fs,
    io::{self, Read as _},
    path::{Path, PathBuf},
};

use serde::{Deserialize, Serialize};
use serde_json::Value;
use sha1::{Digest as _, Sha1};
use sha2::Sha256;

pub(crate) const DOCUMENT_BYTES: usize = 8 * 1024 * 1024;
pub(crate) const CHAIN_BYTES: usize = 32 * 1024 * 1024;
pub(crate) const DOCUMENTS: usize = 16;

#[derive(Clone, Copy, Debug, PartialEq, Eq, Serialize, Deserialize)]
pub enum ChainReason {
    Missing,
    Unreadable,
    Alias,
    NotFile,
    InvalidId,
    MismatchedId,
    InvalidDocument,
    InvalidParent,
    UnsupportedFormat,
    Cycle,
    Depth,
    DocumentSize,
    ChainSize,
    Changed,
    MissingReview,
}

#[derive(Clone, Debug, PartialEq, Eq, Serialize, Deserialize)]
pub struct ChainError {
    pub version: String,
    pub reason: ChainReason,
}

impl fmt::Display for ChainError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        let message = match self.reason {
            ChainReason::Missing => "Missing local version metadata",
            ChainReason::Unreadable => "Cannot read local version metadata",
            ChainReason::Alias => "Version metadata path contains an alias",
            ChainReason::NotFile => "Version metadata is not a regular file",
            ChainReason::InvalidId => "Unsafe concrete version ID",
            ChainReason::MismatchedId => "Version metadata ID mismatch",
            ChainReason::InvalidDocument => "Invalid version document",
            ChainReason::InvalidParent => "Invalid inherited version ID",
            ChainReason::UnsupportedFormat => "Unsupported or unknown launcher format",
            ChainReason::Cycle => "Version inheritance is cyclic",
            ChainReason::Depth => "Too many inherited version documents",
            ChainReason::DocumentSize => "Version document is too large",
            ChainReason::ChainSize => "Version inheritance chain is too large",
            ChainReason::Changed => "Version metadata changed",
            ChainReason::MissingReview => "No discovery snapshot for this selection",
        };
        write!(f, "{message}: {:?}", self.version)
    }
}
impl std::error::Error for ChainError {}

impl From<io::Error> for ChainReason {
    fn from(error: io::Error) -> Self {
        match error.kind() {
            io::ErrorKind::NotFound => Self::Missing,
            _ => Self::Unreadable,
        }
    }
}

#[derive(Clone, Debug, PartialEq, Eq, Serialize, Deserialize)]
pub(crate) struct Identity {
    id: String,
    sha256: [u8; 32],
}

pub(crate) struct Document {
    pub value: Value,
    pub path: PathBuf,
    pub size: u64,
    pub sha1: sha1::digest::Output<Sha1>,
    pub(super) identity: Identity,
}

impl Document {
    pub(crate) fn id(&self) -> &str {
        &self.identity.id
    }
    pub(crate) fn fingerprint(&self, digest: &mut Sha1) -> anyhow::Result<()> {
        digest.update(serde_json::to_vec(self.id())?);
        digest.update(self.sha1);
        Ok(())
    }
}

pub(crate) fn manifest_path(root: &Path, id: &str) -> PathBuf {
    root.join("versions").join(id).join(format!("{id}.json"))
}

fn same_file(a: &fs::Metadata, b: &fs::Metadata) -> bool {
    #[cfg(unix)]
    {
        use std::os::unix::fs::MetadataExt as _;
        if (a.dev(), a.ino()) != (b.dev(), b.ino()) {
            return false;
        }
    }
    a.is_file() && b.is_file() && a.len() == b.len() && a.modified().ok() == b.modified().ok()
}

fn document(path: PathBuf, id: &str, remaining: usize) -> Result<Document, ChainReason> {
    if path.canonicalize()? != path {
        return Err(ChainReason::Alias);
    }
    let stat = fs::symlink_metadata(&path)?;
    if !stat.is_file() {
        return Err(ChainReason::NotFile);
    }
    let limit = DOCUMENT_BYTES.min(remaining);
    let size_error = if remaining < DOCUMENT_BYTES {
        ChainReason::ChainSize
    } else {
        ChainReason::DocumentSize
    };
    if stat.len() > limit as u64 {
        return Err(size_error);
    }
    let file = fs::File::open(&path)?;
    if !same_file(&stat, &file.metadata()?) {
        return Err(ChainReason::Changed);
    }
    let mut bytes = Vec::new();
    file.take(limit as u64 + 1).read_to_end(&mut bytes)?;
    if bytes.len() > limit {
        return Err(size_error);
    }
    if bytes.len() as u64 != stat.len()
        || !same_file(&stat, &fs::symlink_metadata(&path)?)
        || path.canonicalize()? != path
    {
        return Err(ChainReason::Changed);
    }
    Ok(Document {
        identity: Identity {
            id: id.into(),
            sha256: Sha256::digest(&bytes).into(),
        },
        sha1: Sha1::digest(&bytes),
        size: stat.len(),
        path,
        value: parse_document(&bytes, id)?,
    })
}

pub(crate) fn parse_document(bytes: &[u8], id: &str) -> Result<Value, ChainReason> {
    let value: Value = serde_json::from_slice(bytes).map_err(|_| ChainReason::InvalidDocument)?;
    if !value.is_object()
        || ["mainClass", "type", "jar"]
            .iter()
            .any(|key| value.get(*key).is_some_and(|v| !v.is_string()))
        || value.get("libraries").is_some_and(|libs| !libs.is_array())
    {
        return Err(ChainReason::InvalidDocument);
    }
    if value.get("id").and_then(Value::as_str) != Some(id) {
        return Err(ChainReason::MismatchedId);
    }
    if ["extends", "patches", "processors"]
        .iter()
        .any(|key| value.get(*key).is_some())
    {
        return Err(ChainReason::UnsupportedFormat);
    }
    if value
        .get("inheritsFrom")
        .is_some_and(|parent| !parent.is_string())
    {
        return Err(ChainReason::InvalidParent);
    }
    Ok(value)
}

pub(crate) fn read_chain(root: &Path, selected: &str) -> Result<Vec<Document>, ChainError> {
    walk(selected, |id, remaining| {
        let doc = document(manifest_path(root, id), id, remaining)?;
        let parent = doc
            .value
            .get("inheritsFrom")
            .and_then(Value::as_str)
            .map(str::to_owned);
        Ok((doc.size, parent, doc))
    })
}

pub(crate) fn walk<T>(
    selected: &str,
    mut read: impl FnMut(&str, usize) -> Result<(u64, Option<String>, T), ChainReason>,
) -> Result<Vec<T>, ChainError> {
    let mut docs = Vec::new();
    let mut seen = std::collections::BTreeSet::new();
    let mut remaining = CHAIN_BYTES;
    let mut current = selected.to_owned();
    loop {
        let fail = |reason| ChainError {
            version: current.clone(),
            reason,
        };
        if !super::metadata::safe_version_id(&current) {
            return Err(fail(ChainReason::InvalidId));
        }
        if !seen.insert(current.clone()) {
            return Err(fail(ChainReason::Cycle));
        }
        if docs.len() == DOCUMENTS {
            return Err(fail(ChainReason::Depth));
        }
        let (size, parent, doc) = read(&current, remaining).map_err(fail)?;
        let size = usize::try_from(size).map_err(|_| fail(ChainReason::DocumentSize))?;
        if size > DOCUMENT_BYTES {
            return Err(fail(ChainReason::DocumentSize));
        }
        remaining = remaining
            .checked_sub(size)
            .ok_or_else(|| fail(ChainReason::ChainSize))?;
        docs.push(doc);
        match parent {
            Some(parent) => current = parent,
            None => return Ok(docs),
        }
    }
}
