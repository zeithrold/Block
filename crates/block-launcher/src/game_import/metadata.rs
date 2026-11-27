use super::{
    DetectedLoader, LoaderKind, LocalVersion, chain, classification::classify_version,
    detect_loader, is_known_main_class, looks_like_minecraft_version, minecraft_version_from_id,
};
use std::{
    fs::{self, File},
    io::{self, Read as _},
    path::{Component, Path},
};
const MAX_MANIFEST_BYTES: u64 = 8 * 1024 * 1024;
const MAX_PROFILES: usize = 256;

pub(super) struct VersionMetadata {
    pub(super) version: Option<LocalVersion>,
    pub(super) minecraft_version: Option<String>,
    pub(super) loader: Option<DetectedLoader>,
    pub(super) warning: Option<String>,
}

pub(super) fn resolve_version(root: &Path, selected: Option<&str>) -> VersionMetadata {
    let Some(id) = selected else {
        return VersionMetadata {
            version: None,
            minecraft_version: None,
            loader: None,
            warning: Some("No concrete local version is selected".into()),
        };
    };
    let docs = match chain::read_chain(root, id) {
        Ok(docs) => docs,
        Err(error) => {
            let (loader, base) = classify_version(id);
            let minecraft_version = base.filter(|v| looks_like_minecraft_version(v));
            let inferred_loader = (error.reason == chain::ChainReason::Missing
                && error.version == id
                && (loader.kind != LoaderKind::Vanilla || minecraft_version.is_some()))
            .then_some(loader);
            let warning = Some(error.to_string());
            return VersionMetadata {
                version: Some(LocalVersion::Invalid {
                    selected: id.into(),
                    error,
                }),
                warning,
                loader: inferred_loader,
                minecraft_version,
            };
        }
    };
    match launch_identity(&docs, id) {
        Ok((minecraft_version, loader)) => VersionMetadata {
            version: Some(LocalVersion::reviewed(root, id, &docs)),
            minecraft_version: Some(minecraft_version),
            loader: Some(loader),
            warning: None,
        },
        Err(error) => VersionMetadata {
            warning: Some(error.to_string()),
            version: Some(LocalVersion::Invalid {
                selected: id.into(),
                error,
            }),
            minecraft_version: None,
            loader: None,
        },
    }
}

pub(super) fn launch_identity(
    docs: &[chain::Document],
    selected: &str,
) -> Result<(String, DetectedLoader), chain::ChainError> {
    let unsupported = |version: &str| chain::ChainError {
        version: version.into(),
        reason: chain::ChainReason::UnsupportedFormat,
    };
    let mut loader: Option<(DetectedLoader, &str)> = None;
    let mut mc = None;
    for doc in docs {
        let detected = detect_loader(&doc.value, doc.id());
        if doc
            .value
            .get("mainClass")
            .and_then(serde_json::Value::as_str)
            .is_some_and(|main| !is_known_main_class(main))
            && detected
                .as_ref()
                .is_none_or(|d| d.kind == LoaderKind::Vanilla)
        {
            return Err(unsupported(doc.id()));
        }
        if let Some(detected) = detected {
            match &mut loader {
                None => loader = Some((detected, doc.id())),
                Some((child, _)) if child.kind == detected.kind && child.version.is_none() => {
                    child.version = detected.version;
                }
                Some(_) => {}
            }
        }
        mc = mc.or_else(|| minecraft_version_from_id(doc.id()));
    }
    let (loader, origin) =
        loader.ok_or_else(|| unsupported(docs.last().map_or(selected, chain::Document::id)))?;
    if loader.kind != LoaderKind::Vanilla && loader.version.as_ref().is_none_or(String::is_empty) {
        return Err(unsupported(origin));
    }
    Ok((mc.ok_or_else(|| unsupported(selected))?, loader))
}

pub(super) fn latest_version(root: &Path, release_type: &str) -> Option<String> {
    let root = root.canonicalize().ok()?;
    for filename in [
        "version_manifest_v2.json",
        "version_manifest.json",
        "versions/manifest.json",
    ] {
        let path = root.join(filename);
        if path.canonicalize().ok().as_ref() != Some(&path) {
            continue;
        }
        let Ok(json) = read_json_bounded(&path, MAX_MANIFEST_BYTES) else {
            continue;
        };
        if let Some(version) = json
            .get("latest")
            .and_then(|latest| latest.get(release_type))
            .and_then(serde_json::Value::as_str)
            .filter(|version| safe_version_id(version) && looks_like_minecraft_version(version))
        {
            return Some(version.to_owned());
        }
    }
    let versions = fs::read_dir(root.join("versions")).ok()?;
    let mut latest: Option<(String, String)> = None;
    for entry in versions.take(MAX_PROFILES).flatten() {
        let id = entry.file_name().to_string_lossy().into_owned();
        if !safe_version_id(&id) || !entry.path().is_dir() {
            continue;
        }
        let path = entry.path().join(format!("{id}.json"));
        let Ok(canonical) = path.canonicalize() else {
            continue;
        };
        if canonical != path {
            continue;
        }
        let Ok(json) = read_json_bounded(&path, chain::DOCUMENT_BYTES as u64) else {
            continue;
        };
        let version_id = json
            .get("id")
            .and_then(serde_json::Value::as_str)
            .unwrap_or(&id);
        if json.get("inheritsFrom").is_some()
            || !looks_like_minecraft_version(version_id)
            || detect_loader(&json, version_id)
                .is_none_or(|loader| loader.kind != LoaderKind::Vanilla)
        {
            continue;
        }
        if json
            .get("type")
            .and_then(serde_json::Value::as_str)
            .is_none_or(|kind| !kind.eq_ignore_ascii_case(release_type))
        {
            continue;
        }
        let Some(release_time) = json
            .get("releaseTime")
            .and_then(serde_json::Value::as_str)
            .map(str::to_owned)
        else {
            continue;
        };
        let version = version_id.to_owned();
        if latest
            .as_ref()
            .is_none_or(|(best_time, _)| release_time > *best_time)
        {
            latest = Some((release_time, version));
        }
    }
    latest.map(|(_, version)| version)
}

pub(super) fn read_json_bounded(path: &Path, max_bytes: u64) -> io::Result<serde_json::Value> {
    let metadata = fs::symlink_metadata(path)?;
    if !metadata.is_file() || metadata.file_type().is_symlink() || metadata.len() > max_bytes {
        return Err(io::Error::new(
            io::ErrorKind::InvalidData,
            "not a regular file or exceeds size limit",
        ));
    }
    let file = File::open(path)?;
    let mut bytes = Vec::new();
    file.take(max_bytes + 1).read_to_end(&mut bytes)?;
    if u64::try_from(bytes.len()).map_err(io::Error::other)? > max_bytes {
        return Err(io::Error::new(
            io::ErrorKind::InvalidData,
            "file exceeds size limit",
        ));
    }
    serde_json::from_slice(&bytes)
        .map_err(|error| io::Error::new(io::ErrorKind::InvalidData, error))
}

pub(super) fn safe_version_id(id: &str) -> bool {
    !id.is_empty()
        && !id.chars().any(char::is_control)
        && !matches!(id, "latest-release" | "latest-snapshot")
        && id.len() <= 256
        && Path::new(id)
            .components()
            .all(|part| matches!(part, Component::Normal(_)))
        && !id.contains(['/', '\\', ':'])
}
