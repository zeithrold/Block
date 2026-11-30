//! Disposable candidate material only. Neither selection nor a completed stage confirms an import.
use std::{
    collections::{BTreeMap, BTreeSet},
    fs,
    path::Path,
    sync::Arc,
};

use anyhow::{Context as _, Result};
use tempfile::TempDir;

use super::{CancellationToken, Offer, Reader, Session, ZipArchive, batch, check_cancel};
use crate::modpack::{CandidateKey, ContentEntry, Sha256Digest};

struct Selected {
    key: CandidateKey,
    archive: ZipArchive<Reader>,
    inventory: Arc<batch::Inventory>,
    previews: Vec<ContentEntry>,
}

struct Stage {
    key: CandidateKey,
    directory: TempDir,
    digests: BTreeMap<String, Sha256Digest>,
}

impl Selected {
    fn admit(path: &Path, key: &CandidateKey, cancel: &CancellationToken) -> Result<Self> {
        let mut session = Session::fresh(path, Offer::fresh(path, None), cancel)?;
        let plans = session
            .version_plans(cancel)?
            .context("no version candidates")?;
        plans
            .selected_output(&BTreeSet::from([key]))
            .map_err(|e| anyhow::anyhow!("candidate selection rejected: {e:?}"))?;
        let plan = plans
            .rows()
            .get(key)
            .and_then(|p| p.as_ref().ok())
            .context("missing selected candidate")?;
        check_cancel(cancel)?;
        Ok(Self {
            key: key.clone(),
            archive: session.archive,
            inventory: Arc::clone(&plan.inventory),
            previews: session.inspection.content_entries,
        })
    }

    fn stage(mut self, parent: &TempDir, cancel: &CancellationToken) -> Result<Stage> {
        check_cancel(cancel)?;
        let mut builder = tempfile::Builder::new();
        builder.prefix(".block-stage-");
        #[cfg(unix)]
        {
            use std::os::unix::fs::PermissionsExt as _;
            builder.permissions(fs::Permissions::from_mode(0o700));
        }
        let directory = builder.tempdir_in(parent.path())?;
        let mut digests = BTreeMap::new();
        // The ordered inventory includes every parent before its descendants.
        for (relative, entry) in &self.inventory.destinations {
            check_cancel(cancel)?;
            let path = directory.path().join(relative);
            if let Some(file) = entry.as_ref().filter(|e| !e.directory) {
                let expected = self
                    .previews
                    .binary_search_by(|e| e.path.cmp(&file.path))
                    .ok()
                    .and_then(|i| self.previews[i].sha256);
                let output = batch::copy::ProjectedFile {
                    destination: &path,
                    length: batch::ProjectedBytes(file.size),
                    expected_sha256: expected,
                };
                let actual = output.write(self.archive.by_index(file.index)?, cancel)?;
                digests.insert(relative.clone(), actual);
            } else {
                fs::create_dir(path)?;
            }
        }
        check_cancel(cancel)?;
        Ok(Stage {
            key: self.key,
            directory,
            digests,
        })
    }
}

#[cfg(test)]
mod published_material;
mod tests;
