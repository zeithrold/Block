//! Read-only source review, before selection. Supply the complete enumerated rows, both
//! decoder slots and observations from ONE validated immutable Plain root. A failed member
//! read or incomplete projector scan must stop the caller; neither means absence.
use std::collections::BTreeMap;

use super::{
    GameSource,
    profile_evidence::{DecodeError, Evidence, Facts, Field},
};
use crate::modpack::{CandidateKey, CandidateTarget, PlainCandidate};

/// Exact relative directory entry or indexed descendants, never host filesystem state.
/// `Present` means the shared projector found no permitted mutable data at this source.
#[derive(Clone, Copy, PartialEq, Eq)]
pub(super) enum Tree {
    Absent,
    Present,
    Mutable,
}

pub(super) struct Observed<'a> {
    pub(super) candidate: &'a PlainCandidate,
    /// The two rebased projections are independent; do not count .minecraft as outer data.
    pub(super) version: Tree,
    pub(super) minecraft: Tree,
}

#[derive(Debug, PartialEq, Eq)]
pub(super) enum InventoryError {
    Document(DecodeError),
    InvalidInventory,
    UnattributedConflict,
}

#[derive(Debug, PartialEq, Eq)]
pub enum Block {
    CandidateBlocked(crate::game_import::ChainError),
    ReusedKey,
    PrivateClaim,
    Disagreement,
    UnsupportedDirectory,
    DirectoryAbsent,
    CompetingLocalData,
}

struct Tokens {
    id: Field,
    version: Field,
    minecraft: Field,
}

impl Tokens {
    fn owns(&self, path: &Field) -> bool {
        *path == self.version || *path == self.minecraft
    }
}

/// An inventory error prevents every row from selecting a source, not from being displayed.
/// A positive result identifies one source only; it grants no target, selection or write.
pub(super) fn associate<'a>(
    rows: &[Observed<'a>],
    decoded: Result<Vec<Evidence>, DecodeError>,
) -> Result<BTreeMap<&'a CandidateKey, Result<GameSource, Block>>, InventoryError> {
    let evidence = decoded.map_err(InventoryError::Document)?;
    let first = rows.first().ok_or(InventoryError::InvalidInventory)?;
    let mut tokens = Vec::with_capacity(rows.len());
    for row in rows {
        let id = &row.candidate.version_id;
        let key = &row.candidate.key;
        let version = format!("versions/{id}");
        if key.root != first.candidate.key.root
            || key.archive_sha256 != first.candidate.key.archive_sha256
            || key.document != format!("{version}/{id}.json")
        {
            return Err(InventoryError::InvalidInventory);
        }
        tokens.push(Tokens {
            id: Field::text(id),
            version: Field::text(&version),
            minecraft: Field::text(&format!("{version}/.minecraft")),
        });
    }

    let shared = Field::text(".");
    let attributable = |f: &Facts| {
        tokens
            .iter()
            .any(|t| t.id == f.version || t.owns(&f.directory))
    };
    let reviewed_pair = |known: &Facts, unnamed: &Facts| {
        unnamed.version == Field::Missing
            && unnamed.directory == shared
            && rows.iter().zip(&tokens).any(|(row, t)| {
                known.version == t.id
                    && known.directory == t.version
                    && row.version != Tree::Absent
                    && !matches!(row.candidate.target, CandidateTarget::Blocked(_))
            })
    };
    for record in &evidence {
        if let Evidence::ReusedKeyConflict(a, b) = record
            && !(attributable(a) && attributable(b) || reviewed_pair(a, b) || reviewed_pair(b, a))
        {
            return Err(InventoryError::UnattributedConflict);
        }
    }
    let mut decisions = BTreeMap::new();
    for (row, t) in rows.iter().zip(&tokens) {
        let decision = decide(row, t, &evidence);
        if decisions.insert(&row.candidate.key, decision).is_some() {
            return Err(InventoryError::InvalidInventory);
        }
    }
    Ok(decisions)
}

fn decide(row: &Observed<'_>, t: &Tokens, evidence: &[Evidence]) -> Result<GameSource, Block> {
    if let CandidateTarget::Blocked(error) = &row.candidate.target {
        return Err(Block::CandidateBlocked(error.clone()));
    }
    let mut location = None;
    let mut reused_key = false;
    let mut private_claim = false;
    let mut disagreement = false;
    for record in evidence {
        match record {
            Evidence::ReusedKeyConflict(a, b) => {
                reused_key |= [a, b]
                    .iter()
                    .any(|f| f.version == t.id || t.owns(&f.directory));
            }
            Evidence::Record(f) if f.version == t.id => {
                disagreement |= location
                    .replace(&f.directory)
                    .is_some_and(|prev| prev != &f.directory);
            }
            Evidence::Record(f) => {
                private_claim |= t.owns(&f.directory);
            }
        }
    }
    // Report reused keys before private claims, then disagreements, regardless of slot order.
    if reused_key {
        return Err(Block::ReusedKey);
    }
    if private_claim {
        return Err(Block::PrivateClaim);
    }
    if disagreement {
        return Err(Block::Disagreement);
    }
    match location {
        Some(path) if *path == Field::text(".") => Ok(GameSource::SharedRoot),
        Some(path) if *path == t.version => match row.version {
            Tree::Absent => Err(Block::DirectoryAbsent),
            Tree::Present | Tree::Mutable => Ok(GameSource::VersionDirectory),
        },
        Some(path) if *path == t.minecraft => match row.minecraft {
            Tree::Absent => Err(Block::DirectoryAbsent),
            Tree::Present | Tree::Mutable => Ok(GameSource::VersionMinecraftDirectory),
        },
        None | Some(Field::Missing) => {
            if row.version == Tree::Mutable || row.minecraft == Tree::Mutable {
                Err(Block::CompetingLocalData)
            } else {
                Ok(GameSource::SharedRoot)
            }
        }
        Some(Field::Text(_) | Field::Unusable) => Err(Block::UnsupportedDirectory),
    }
}

#[cfg(test)]
#[path = "source_association_tests.rs"]
mod tests;
