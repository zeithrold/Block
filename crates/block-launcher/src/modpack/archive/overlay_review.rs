use std::{
    collections::{BTreeMap, BTreeSet},
    fs::File,
    io::Read as _,
    path::PathBuf,
};

use anyhow::ensure;
use sha2::{Digest as _, Sha256};
use zip::ZipArchive;

use super::{Entry, projection, relative_path};
use crate::game_import::{ComponentKey, GameCategory};
use crate::modpack::{
    ContentEntry, ImportReview, ImportReviewSource, OverlayFile, PackInspection, PackSelection,
    PublicationIdentity, ResourceCounts, ReviewDependency, ReviewDependencyId, ReviewFact,
    Sha256Digest,
};

const MAX_FILE_HASH_BYTES: u64 = 32 * 1024 * 1024;
const MAX_TOTAL_HASH_BYTES: u64 = 256 * 1024 * 1024;

pub(super) fn content_entries(
    archive: &mut ZipArchive<File>,
    entries: &[Entry],
    inspection: &PackInspection,
) -> anyhow::Result<Vec<ContentEntry>> {
    let mut permitted: Vec<_> =
        projection(entries, &inspection.content, &inspection.archive_prefix)
            .map(|record| record.entry)
            .collect();
    // Budget allocation is independent of ZIP record order.
    permitted.sort_unstable_by_key(|entry| entry.path.as_str());
    let mut result = Vec::new();
    let mut budget = MAX_TOTAL_HASH_BYTES;
    for entry in permitted {
        let sha256 = if entry.directory {
            None
        } else {
            hash(archive, entry, &mut budget)?
        };
        result.push(ContentEntry {
            path: entry.path.clone(),
            size: entry.size,
            directory: entry.directory,
            sha256,
        });
    }
    // Schema 1 also records inspection-only Plain metadata, never an overlay.
    if let crate::modpack::PackContent::Plain { root } = &inspection.content {
        result.extend(
            entries
                .iter()
                .filter(|entry| {
                    relative_path(&entry.path, root).is_some_and(|path| {
                        path.starts_with("versions/") && path.ends_with(".json")
                    })
                })
                .map(|entry| ContentEntry {
                    path: entry.path.clone(),
                    size: entry.size,
                    directory: entry.directory,
                    sha256: None,
                }),
        );
    }
    result.sort_unstable();
    Ok(result)
}

fn hash(
    archive: &mut ZipArchive<File>,
    entry: &Entry,
    budget: &mut u64,
) -> anyhow::Result<Option<Sha256Digest>> {
    if entry.size > MAX_FILE_HASH_BYTES || entry.size > *budget {
        return Ok(None);
    }
    let mut input = archive.by_index(entry.index)?.take(entry.size + 1);
    let mut digest = Sha256::new();
    let mut read = 0;
    let mut buffer = [0_u8; 64 * 1024];
    loop {
        let count = input.read(&mut buffer)?;
        if count == 0 {
            break;
        }
        read += u64::try_from(count)?;
        digest.update(&buffer[..count]);
    }
    ensure!(
        read == entry.size,
        "pack overlay size does not match its declaration"
    );
    *budget -= read;
    Ok(Some(Sha256Digest(digest.finalize().into())))
}

pub(super) fn review(
    file: PathBuf,
    inspection: &PackInspection,
    entries: &[Entry],
) -> ImportReview {
    let declarations: BTreeMap<_, _> = inspection
        .content_entries
        .iter()
        .map(|entry| (entry.path.as_str(), entry.sha256))
        .collect();
    let mut overlays = BTreeMap::new();
    for record in projection(entries, &inspection.content, &inspection.archive_prefix)
        .filter(|record| !record.entry.directory)
    {
        overlays.insert(record.destination, record.entry);
    }
    let paths: BTreeSet<_> = overlays
        .keys()
        .copied()
        .chain(inspection.files.iter().map(|file| file.path.as_str()))
        .collect();
    let mut resources = ResourceCounts::default();
    let mut client_mods = ReviewFact::Known(0);
    for path in paths {
        let Some((directory, _)) = path.split_once('/') else {
            continue;
        };
        match ComponentKey::new(directory).category() {
            Some(GameCategory::Configs) => resources.configs += 1,
            Some(GameCategory::ResourcePacks) => resources.resource_packs += 1,
            Some(GameCategory::ShaderPacks) => resources.shader_packs += 1,
            Some(GameCategory::Saves) => resources.saves += 1,
            Some(GameCategory::Mods) => client_mods = ReviewFact::Unknown,
            None => {}
        }
    }
    let resources = if inspection.missing_files.is_empty() {
        ReviewFact::Known(resources)
    } else {
        // ID-only declarations cannot yet be classified by destination.
        client_mods = ReviewFact::Unknown;
        ReviewFact::Unknown
    };
    ImportReview {
        source: ImportReviewSource::Archive {
            format: inspection.format,
            file,
        },
        name: inspection.name.clone(),
        source_version: inspection.version.clone(),
        minecraft_version: inspection
            .minecraft_version
            .clone()
            .map_or(ReviewFact::Unknown, ReviewFact::Known),
        loader: if inspection.target_confirmed() {
            ReviewFact::Known(
                inspection
                    .loader
                    .clone()
                    .map(|(kind, build)| (kind, Some(build))),
            )
        } else {
            ReviewFact::Unknown
        },
        client_mods,
        resources,
        overlays: ReviewFact::Known(
            overlays
                .into_iter()
                .map(|(path, entry)| OverlayFile {
                    path: path.to_owned(),
                    size: entry.size,
                    sha256: declarations
                        .get(entry.path.as_str())
                        .copied()
                        .flatten()
                        .map_or(ReviewFact::Unknown, ReviewFact::Known),
                })
                .collect(),
        ),
        isolation: ReviewFact::NotApplicable,
        status: inspection.status_for_valid_selection(&PackSelection::default()),
        dependencies: inspection
            .files
            .iter()
            .map(|file| ReviewDependency {
                id: ReviewDependencyId::DigestPinnedDestination(file.path.clone()),
                required: file.required,
            })
            .chain(
                inspection
                    .missing_files
                    .iter()
                    .map(|file| ReviewDependency {
                        id: ReviewDependencyId::CurseForge {
                            project_id: file.project_id,
                            file_id: file.file_id,
                        },
                        required: file.required,
                    }),
            )
            .collect(),
        publication: PublicationIdentity::Unknown,
    }
}
