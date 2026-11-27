use super::metadata::{latest_version, resolve_version, safe_version_id};
use super::profiles::discover_profiles;
use super::{
    DiscoveryReport, DiscoveryRoots, GameCandidate, GameDataEvidence, ImportSourceReport,
    SourceKind,
};
use std::path::{Path, PathBuf};
use std::{collections::BTreeSet, fs, io};
const MAX_PROFILES: usize = 256;

/// Inspect only the supplied roots. This performs no writes and uses bounded
/// reads for launcher profiles, version metadata, and version manifests.
#[must_use]
pub fn discover(roots: &DiscoveryRoots) -> DiscoveryReport {
    let mut report = DiscoveryReport::default();
    if let Some(root) = &roots.adjacent_minecraft {
        let (candidates, warning) = discover_adjacent(root);
        report.sources.push(ImportSourceReport {
            kind: SourceKind::AdjacentMinecraft,
            root: root.clone(),
            candidates_found: candidates.len(),
            warning,
        });
        report.candidates.extend(candidates);
    }
    if let Some(root) = &roots.official_launcher {
        let (candidates, warning) = discover_launcher(root);
        report.sources.push(ImportSourceReport {
            kind: SourceKind::OfficialLauncher,
            root: root.clone(),
            candidates_found: candidates.len(),
            warning,
        });
        report.candidates.extend(candidates);
    }
    let mut versions_by_directory = std::collections::BTreeMap::<PathBuf, BTreeSet<String>>::new();
    for candidate in &report.candidates {
        if let (GameDataEvidence::Isolated { directory }, Some(version)) =
            (&candidate.data, &candidate.version_id)
        {
            versions_by_directory
                .entry(directory.clone())
                .or_default()
                .insert(version.to_string());
        }
    }
    for candidate in &mut report.candidates {
        if let GameDataEvidence::Isolated { directory } = &candidate.data
            && versions_by_directory
                .get(directory)
                .is_some_and(|versions| versions.len() > 1)
        {
            candidate.data = GameDataEvidence::Shared {
                directory: directory.clone(),
            };
        }
    }
    report
}

fn discover_adjacent(root: &Path) -> (Vec<GameCandidate>, Option<String>) {
    if !is_real_directory(root) {
        return (Vec::new(), Some("Minecraft directory was not found".into()));
    }
    let (profiles, warnings, profile_config_found) =
        discover_profiles(root, SourceKind::AdjacentMinecraft);
    if profile_config_found {
        return (profiles, warnings_to_option(warnings));
    }
    let (mut versions, version_warning) = discover_local_versions(root);
    let mut warnings = warnings;
    if let Some(warning) = version_warning {
        warnings.push(warning);
    }
    if versions.is_empty() && warnings.is_empty() {
        warnings.push("No identifiable Minecraft launch configurations were found".into());
    }
    if let Some(warning) = warnings_to_option(warnings.clone()) {
        for candidate in &mut versions {
            candidate.metadata_warning = Some(format!(
                "{}; {warning}",
                candidate
                    .metadata_warning
                    .as_deref()
                    .unwrap_or("Uncertain data location")
            ));
        }
    }
    (versions, warnings_to_option(warnings))
}

fn discover_launcher(root: &Path) -> (Vec<GameCandidate>, Option<String>) {
    if !is_real_directory(root) {
        return (
            Vec::new(),
            Some("Launcher data directory was not found".into()),
        );
    }
    let (candidates, warnings, _) = discover_profiles(root, SourceKind::OfficialLauncher);
    (candidates, warnings_to_option(warnings))
}

fn warnings_to_option(warnings: Vec<String>) -> Option<String> {
    (!warnings.is_empty()).then(|| warnings.join("; "))
}

fn discover_local_versions(root: &Path) -> (Vec<GameCandidate>, Option<String>) {
    let Ok(root_path) = root.canonicalize() else {
        return (Vec::new(), Some("Missing Minecraft directory".into()));
    };
    let versions = root_path.join("versions");
    if versions.canonicalize().is_ok_and(|p| p != versions) {
        return (
            Vec::new(),
            Some("Local versions directory contains an alias".into()),
        );
    }
    let entries = match fs::read_dir(&versions) {
        Ok(entries) => entries,
        Err(error) if error.kind() == io::ErrorKind::NotFound => {
            return (Vec::new(), None);
        }
        Err(error) => {
            return (
                Vec::new(),
                Some(format!("Could not inspect local versions: {error}")),
            );
        }
    };
    let mut candidates = Vec::new();
    let mut warnings = Vec::new();
    for entry in entries {
        if candidates.len() >= MAX_PROFILES {
            warnings.push(format!("More than {MAX_PROFILES} local versions were found; remaining versions were ignored"));
            break;
        }
        let entry = match entry {
            Ok(entry) => entry,
            Err(error) => {
                warnings.push(format!("Could not read a local version entry: {error}"));
                continue;
            }
        };
        let id = entry.file_name().to_string_lossy().into_owned();
        if !safe_version_id(&id) {
            continue;
        }
        let directory = entry.path();
        if !is_real_directory(&directory) {
            continue;
        }
        let manifest = directory.join(format!("{id}.json"));
        if manifest.symlink_metadata().is_err() {
            continue;
        }
        candidates.push(make_candidate(
            SourceKind::AdjacentMinecraft,
            root,
            &id,
            Some(id.clone()),
        ));
    }
    (candidates, warnings_to_option(warnings))
}

pub(super) fn make_candidate(
    source: SourceKind,
    source_root: &Path,
    name: &str,
    configured_version: Option<String>,
) -> GameCandidate {
    let resource_directory = source_root
        .canonicalize()
        .unwrap_or_else(|_| source_root.to_owned());
    let latest_release = latest_version(&resource_directory, "release");
    let latest_snapshot = latest_version(&resource_directory, "snapshot");
    let selected = match configured_version.as_deref() {
        Some("latest-release") => latest_release.as_deref(),
        Some("latest-snapshot") => latest_snapshot.as_deref(),
        concrete => concrete,
    };
    let metadata = resolve_version(&resource_directory, selected);
    let importable = metadata.warning.is_none();
    GameCandidate {
        id: format!(
            "{source:?}:{}:{}:{name}",
            resource_directory.display(),
            configured_version.as_deref().unwrap_or("")
        ),
        source,
        source_root: source_root.to_owned(),
        resource_directory,
        name: name.to_owned(),
        version_id: metadata.version,
        data: GameDataEvidence::Unknown,
        configured_version,
        minecraft_version: metadata.minecraft_version,
        loader: metadata.loader,
        latest_release,
        latest_snapshot,
        importable,
        unsupported_reason: metadata.warning.clone(),
        metadata_warning: metadata.warning,
    }
}

fn is_real_directory(path: &Path) -> bool {
    path.is_dir()
}
