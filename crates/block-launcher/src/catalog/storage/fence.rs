//! Membership only. The fixture supplies a private namespace; no production
//! namespace or published-material authentication contract exists yet.
use crate::{
    catalog::{Instance, InstanceOwnership},
    modpack::batch::operation::{Confirmation, Header, OperationId, Target},
};
use anyhow::{Context as _, Result, ensure};
use sha2::{Digest as _, Sha256};
use std::{
    fs::{self, File},
    io::{ErrorKind, Write as _},
    path::{Path, PathBuf},
};
use uuid::Uuid;

use super::Catalog;

fn namespace(root: &Path) -> PathBuf {
    root.join("catalog-fence-fixture-v1")
}

fn slot(root: &Path, id: Uuid) -> PathBuf {
    namespace(root).join(id.to_string())
}

fn file_type(path: &Path) -> std::io::Result<Option<fs::FileType>> {
    match fs::symlink_metadata(path) {
        Ok(meta) => Ok(Some(meta.file_type())),
        Err(e) if e.kind() == ErrorKind::NotFound => Ok(None),
        Err(e) => Err(e),
    }
}

// Called inside the ordinary managed-creation transaction, before adoption too.
pub(in crate::catalog) fn require_ordinary(root: &Path, id: &str) -> Result<()> {
    if let Ok(id) = Uuid::parse_str(id) {
        ensure!(file_type(&slot(root, id))?.is_none(), "reserved item ID");
    }
    Ok(())
}

// The slot itself outlives the permission, including after deletion.
pub(super) fn revoke(root: &Path, id: &str) -> Result<()> {
    if let Ok(id) = Uuid::parse_str(id) {
        let slot = slot(root, id);
        if let Some(kind) = file_type(&slot)? {
            ensure!(kind.is_dir(), "invalid item slot");
            let first = slot.join("first");
            if let Some(kind) = file_type(&first)? {
                ensure!(kind.is_file(), "invalid insertion permission");
                fs::remove_file(first)?;
            }
        }
    }
    Ok(())
}

fn confirm(catalog: &Catalog, pending: Confirmation) -> Result<()> {
    // Serialize issuance with ordinary insertion. A partially issued batch has
    // no visible header and cannot resume. Never complete it by minting again.
    let _storage = crate::storage::acquire(catalog.root())?;
    catalog.transaction(false, |state| {
        let header = pending.header();
        let binding = Sha256::digest(serde_json::to_vec(header)?);
        for item in &header.items {
            let id = item.instance.to_string();
            ensure!(
                state.instances.iter().all(|i| i.id != id),
                "item already belongs to catalog"
            );
            let dir = slot(catalog.root(), item.instance);
            fs::create_dir(&dir)?;
            let mut owner = File::create_new(dir.join("owner"))?;
            owner.write_all(&binding)?;
            owner.sync_all()?;
            File::create_new(dir.join("first"))?.sync_all()?;
        }
        pending.publish(&namespace(catalog.root()))
    })
}

#[derive(Debug, PartialEq, Eq)]
enum Membership {
    FirstInsert,
    Present,
    Retired,
}

// First boundary of the fixture protocol: the transaction really commits. The
// proposal is catalog metadata, NOT evidence that game material was verified.
fn commit_membership(
    catalog: &Catalog,
    operation: OperationId,
    proposal: &Instance,
) -> Result<Membership> {
    let storage = crate::storage::acquire(catalog.root())?;
    let uuid = Uuid::parse_str(&proposal.id)?;
    let header = Header::reopen(&namespace(catalog.root()), operation)?;
    let item = header
        .items
        .iter()
        .find(|i| i.instance == uuid)
        .context("item not in confirmation")?;
    let (Target::Detected(pin) | Target::Selected(pin)) = &item.target;
    let target_id = pin.loader.as_ref().map_or_else(
        || "vanilla".into(),
        |(kind, version)| format!("{}-{version}", kind.name().to_lowercase()),
    );
    ensure!(
        uuid.to_string() == proposal.id
            && proposal.name == item.name
            && proposal.minecraft_version == pin.minecraft
            && proposal.resource_directory == storage.library.join(&proposal.id)
            && proposal.game_directory == proposal.resource_directory
            && proposal.ownership == InstanceOwnership::Managed
            && proposal.data_policy == crate::catalog::DataPolicy::Isolated
            && proposal.target_id == target_id
            && proposal
                .pack
                .as_ref()
                .is_some_and(|pack| pack.target_id == target_id
                    && pack.status == crate::catalog::PackStatus::Pending),
        "proposal differs from confirmation"
    );
    let dir = slot(catalog.root(), uuid);
    catalog.transaction(true, |state| {
        ensure!(
            file_type(&dir)?.is_some_and(|t| t.is_dir()),
            "missing item slot"
        );
        let owner = dir.join("owner");
        let meta = fs::symlink_metadata(&owner)?;
        ensure!(meta.is_file() && meta.len() == 32, "invalid item binding");
        ensure!(
            fs::read(owner)? == Sha256::digest(serde_json::to_vec(&header)?)[..],
            "item binding differs"
        );
        if let Some(existing) = state.instances.iter().find(|i| i.id == proposal.id) {
            ensure!(
                existing.ownership == InstanceOwnership::Managed
                    && existing.resource_directory == proposal.resource_directory
                    && existing.minecraft_version == pin.minecraft
                    && existing
                        .pack
                        .as_ref()
                        .is_some_and(|p| p.target_id == target_id),
                "foreign membership"
            );
            revoke(catalog.root(), &proposal.id)?;
            return Ok(Membership::Present);
        }
        let first = dir.join("first");
        let Some(kind) = file_type(&first)? else {
            return Ok(Membership::Retired);
        };
        ensure!(
            kind.is_file() && fs::metadata(first)?.len() == 0,
            "invalid insertion permission"
        );
        state.instances.push(proposal.clone());
        Ok(Membership::FirstInsert)
    })
}

fn resume(catalog: &Catalog, operation: OperationId, proposal: &Instance) -> Result<Membership> {
    let result = commit_membership(catalog, operation, proposal)?;
    if result == Membership::FirstInsert {
        // Never consume on a failed config replace. Deletion in this gap
        // already revoked the permission; no one may reissue for this UUID.
        let _storage = crate::storage::acquire(catalog.root())?;
        catalog.transaction(false, |_| revoke(catalog.root(), &proposal.id))?;
    }
    Ok(result)
}

mod tests;
