//! Read-only destination plans over the validated index of a concrete Plain snapshot.
use std::{collections::BTreeMap, sync::Arc};

use anyhow::{Context as _, ensure};
use tokio_util::sync::CancellationToken;

use super::{
    GameSource, Plan, Plans,
    budget::{ItemOutput, OverBudget, ProjectedOutput},
    profile_evidence::{DecodeError, Evidence},
    source_association::{self, InventoryError, Observed, Tree},
};
use crate::{
    game_import::{ComponentKey, GameCategory},
    modpack::{
        PlainCandidate,
        archive::{self, Entry, PortablePaths, Projected},
        plain,
    },
};

/// This is a filename policy, not a claim about the contents of an unknown file.
fn candidate_entry<'a>(entry: &'a Entry, root: &str) -> Option<Projected<'a>> {
    let projected = archive::project_plain(entry, root)?;
    let mut parts = projected.destination.split('/').peekable();
    let first = ComponentKey::new(parts.next()?);
    if parts.peek().is_none() && !entry.directory {
        return plain::direct_game_file(&first).then_some(projected);
    }
    first.category()?;
    while let Some(part) = parts.next() {
        let key = ComponentKey::new(part);
        let name = key.as_str();
        if archive::launcher_private(name)
            || (!entry.directory
                && parts.peek().is_none()
                && (archive::script_or_executable(name) || name.ends_with(".js")))
        {
            return None;
        }
    }
    Some(projected)
}

#[derive(Debug, Default)]
pub struct Inventory {
    /// None denotes a necessary implicit directory; explicit entries retain index/path/type/size.
    pub destinations: BTreeMap<String, Option<Entry>>,
    totals: ProjectedOutput,
    pub has_mods: bool,
}

impl Inventory {
    pub(super) fn output(&self) -> Result<ItemOutput, OverBudget> {
        ItemOutput::check(self.totals)
    }
}

struct SourceTree {
    root: String,
    exists: bool,
    paths: PortablePaths,
    inventory: Inventory,
}

impl SourceTree {
    fn new(root: String) -> Self {
        Self {
            root,
            exists: false,
            paths: PortablePaths::default(),
            inventory: Inventory::default(),
        }
    }

    fn record(&mut self, entry: &Entry) -> anyhow::Result<()> {
        self.exists |= entry.directory || entry.path != self.root;
        let Some(record) = candidate_entry(entry, &self.root) else {
            return Ok(());
        };
        self.paths.entry(record.destination, entry.directory)?;
        let inventory = &mut self.inventory;
        inventory
            .destinations
            .insert(record.destination.to_owned(), Some(entry.clone()));
        let mut path = record.destination;
        while let Some((parent, _)) = path.rsplit_once('/') {
            if inventory.destinations.contains_key(parent) {
                break;
            }
            inventory.destinations.insert(parent.to_owned(), None);
            path = parent;
        }
        if !entry.directory {
            inventory.totals.bytes.0 = inventory
                .totals
                .bytes
                .0
                .checked_add(entry.size)
                .context("projected byte count overflow")?;
            inventory.has_mods |= path_category(record.destination) == Some(GameCategory::Mods);
        }
        inventory.totals.entries.0 = u64::try_from(inventory.destinations.len())?;
        Ok(())
    }

    fn observation(&self) -> Tree {
        if !self.inventory.destinations.is_empty() {
            Tree::Mutable
        } else if self.exists {
            Tree::Present
        } else {
            Tree::Absent
        }
    }
}

fn path_category(path: &str) -> Option<GameCategory> {
    ComponentKey::new(path.split_once('/')?.0).category()
}

struct Private<'a> {
    row: &'a PlainCandidate,
    version: SourceTree,
    minecraft: SourceTree,
}

pub(super) struct Projection<'a> {
    shared: SourceTree,
    private: BTreeMap<&'a str, Private<'a>>,
}

impl<'a> Projection<'a> {
    /// Both slices must come from the same completed concrete `Session::fresh`.
    pub(super) fn scan(
        rows: &'a [PlainCandidate],
        entries: &[Entry],
        cancel: &CancellationToken,
    ) -> anyhow::Result<Self> {
        let root = &rows
            .first()
            .context("missing concrete version rows")?
            .key
            .root;
        let mut shared = SourceTree::new(root.clone());
        let mut private = BTreeMap::new();
        for row in rows {
            let (parent, _) = row
                .key
                .document
                .rsplit_once('/')
                .context("invalid version document")?;
            let version = if root.is_empty() {
                parent.to_owned()
            } else {
                format!("{root}/{parent}")
            };
            let trees = Private {
                row,
                minecraft: SourceTree::new(format!("{version}/.minecraft")),
                version: SourceTree::new(version),
            };
            ensure!(
                private.insert(row.version_id.as_str(), trees).is_none(),
                "duplicate version row"
            );
        }
        for entry in entries {
            archive::check_cancel(cancel)?;
            let Some(relative) = archive::relative_path(&entry.path, root) else {
                continue;
            };
            if let Some(rest) = relative.strip_prefix("versions/") {
                let (id, child) = rest.split_once('/').unwrap_or((rest, ""));
                if let Some(trees) = private.get_mut(id) {
                    if child.split('/').next() == Some(".minecraft") {
                        trees.version.exists = true;
                        trees.minecraft.record(entry)?;
                    } else {
                        trees.version.record(entry)?;
                    }
                }
            } else {
                shared.record(entry)?;
            }
        }
        archive::check_cancel(cancel)?;
        Ok(Self { shared, private })
    }

    /// Resolve all rows together. Shared copies retain one inventory.
    pub(super) fn associate(
        self,
        decoded: Result<Vec<Evidence>, DecodeError>,
    ) -> Result<Plans, InventoryError> {
        let rows: Vec<_> = self
            .private
            .values()
            .map(|p| Observed {
                candidate: p.row,
                version: p.version.observation(),
                minecraft: p.minecraft.observation(),
            })
            .collect();
        let mut decisions = source_association::associate(&rows, decoded)?;
        let mut plans = BTreeMap::new();
        let shared = Arc::new(self.shared.inventory);
        for p in self.private.into_values() {
            let source = decisions
                .remove(&p.row.key)
                .ok_or(InventoryError::InvalidInventory)?;
            plans.insert(
                p.row.key.clone(),
                source.map(|source| {
                    let inventory = match source {
                        GameSource::SharedRoot => Arc::clone(&shared),
                        GameSource::VersionDirectory => Arc::new(p.version.inventory),
                        GameSource::VersionMinecraftDirectory => Arc::new(p.minecraft.inventory),
                    };
                    Plan {
                        target: p.row.target.clone().with_game_data(inventory.has_mods),
                        output: inventory.output(),
                        inventory,
                        source,
                    }
                }),
            );
        }
        Ok(Plans(plans))
    }
}
