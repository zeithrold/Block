//! First creation only. No caller may use an existing directory as evidence of ownership.
use super::{CACHE_TREES, JOURNAL, Locations, lock};
use crate::catalog::Catalog;
use anyhow::{Context as _, Result, ensure};
use std::{fs, io::ErrorKind, path::Path};

const NAME: &str = ".block-operations-v1";

/// Create an empty operation directory at the data root before opening a Library.
/// Returns no capability for writing, reopening or recovering operations.
///
/// # Errors
/// Supports only an empty catalog with default locations and no materialized
/// library or cache trees. Refuses busy storage, migration and existing destinations.
pub fn create_operation_namespace(root: &Path) -> Result<()> {
    let catalog = Catalog::open(root)?;
    let root = catalog.root();
    let _lease = lock(root, true).context("Operation namespace requires idle storage")?;
    match fs::symlink_metadata(root.join(JOURNAL)) {
        Err(error) if error.kind() == ErrorKind::NotFound => {}
        Err(error) => return Err(error.into()),
        Ok(_) => anyhow::bail!("Operation namespace unavailable during storage relocation"),
    }
    // All ordinary catalog writers require a shared storage lease. The validated
    // snapshot stays current after its catalog lock is released and through mkdir.
    ensure!(
        catalog.snapshot()?.instances.is_empty(),
        "First creation requires an empty game catalog"
    );
    let locations = Locations::load(root)?;
    ensure!(
        locations.library.is_none() && locations.cache.is_none(),
        "First creation requires default storage locations"
    );
    // No arbitrary selected paths remain. The default protected trees are
    // distinct siblings of NAME; prove each entry is absent, without following
    // links or drawing conclusions about containment of existing directories.
    for path in std::iter::once(locations.library(root))
        .chain(CACHE_TREES.iter().map(|name| root.join(name)))
    {
        match fs::symlink_metadata(path) {
            Err(error) if error.kind() == ErrorKind::NotFound => {}
            Err(error) => return Err(error.into()),
            Ok(_) => anyhow::bail!("First creation requires unprovisioned storage trees"),
        }
    }
    locations.validate(root)?;
    let mut directory = fs::DirBuilder::new();
    #[cfg(unix)]
    std::os::unix::fs::DirBuilderExt::mode(&mut directory, 0o700);
    directory
        .create(root.join(NAME))
        .context("Operation namespace was not created; existing paths are never adopted")
}

#[cfg(test)]
mod tests;
