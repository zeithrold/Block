use anyhow::Context as _;
use block_launcher::{
    catalog::{Catalog, DataPolicy, InstanceConfiguration},
    game_import::{ChainError, ChainReason, DiscoveryRoots, GameCandidate, LocalVersion, discover},
};
use serde_json::json;
use std::{
    fs,
    path::{Path, PathBuf},
};

const CHILD: &str = "1.21.1";
const MIB: usize = 1024 * 1024;

fn path(root: &Path, id: &str) -> PathBuf {
    root.join("versions").join(id).join(format!("{id}.json"))
}

fn tree(root: &Path, sizes: &[usize]) -> anyhow::Result<()> {
    let id = |i| {
        if i == 0 {
            CHILD.into()
        } else {
            format!("1.20.{i}")
        }
    };
    for (i, size) in sizes.iter().enumerate() {
        let current = id(i);
        let path = path(root, &current);
        fs::create_dir_all(path.parent().context("fixture parent")?)?;
        let mut doc = json!({"id":current});
        if i + 1 < sizes.len() {
            doc["inheritsFrom"] = id(i + 1).into();
        }
        let mut bytes = serde_json::to_vec(&doc)?;
        bytes.resize(bytes.len().max(*size), b' ');
        fs::write(path, bytes)?;
    }
    Ok(())
}

fn select(root: &Path) -> anyhow::Result<GameCandidate> {
    discover(&DiscoveryRoots {
        official_launcher: Some(root.into()),
        adjacent_minecraft: None,
    })
    .candidates
    .into_iter()
    .next()
    .context("missing profile")
}

fn configure(root: &Path) -> InstanceConfiguration {
    InstanceConfiguration {
        name: "Reviewed".into(),
        data_policy: DataPolicy::Shared,
        game_directory: root.into(),
        ..Default::default()
    }
}

fn profile(root: &Path) -> anyhow::Result<()> {
    fs::write(
        root.join("launcher_profiles.json"),
        serde_json::to_vec(&json!({"profiles":{"fixture":{"gameDir":".","lastVersionId":CHILD}}}))?,
    )?;
    fs::write(
        root.join("version_manifest_v2.json"),
        br#"{"latest":{"release":"1.21.1","snapshot":"24w14a"}}"#,
    )?;
    Ok(())
}

fn rejected(
    catalog: &Catalog,
    candidate: &GameCandidate,
    expected: ChainReason,
    id: &str,
) -> anyhow::Result<()> {
    let root = &candidate.resource_directory;
    let invalid = select(root)?;
    assert!(!invalid.importable);
    let Some(LocalVersion::Invalid { error, .. }) = invalid.version_id else {
        anyhow::bail!("missing discovery failure");
    };
    assert_eq!((error.reason, error.version.as_str()), (expected, id));
    let error = catalog
        .register_existing(candidate, configure(root))
        .err()
        .context("bad chain was registered")?;
    let reason = error
        .downcast_ref::<ChainError>()
        .context("missing registration failure")?;
    assert_eq!((reason.reason, reason.version.as_str()), (expected, id));
    assert!(catalog.snapshot()?.instances.is_empty());
    assert!(!super::common::path(catalog.root()).exists());
    println!("rejected={expected:?} version={id:?} before=absent after=absent instances=0");
    Ok(())
}

#[test]
fn malformed_parent_documents_do_not_create_a_catalog() -> anyhow::Result<()> {
    use ChainReason::{
        Cycle, InvalidDocument, InvalidId, InvalidParent, MismatchedId, UnsupportedFormat,
    };
    let tmp = tempfile::tempdir()?;
    let root = tmp.path().canonicalize()?.join("minecraft");
    tree(&root, &[0; 2])?;
    profile(&root)?;
    let catalog = Catalog::open(tmp.path().join("control"))?;
    let candidate = select(&root)?;
    assert!(candidate.importable);
    let parent_id = "1.20.1";
    let parent = path(&root, parent_id);
    for (bytes, reason, id) in [
        ("[", InvalidDocument, parent_id),
        ("[]", InvalidDocument, parent_id),
        ("{}", MismatchedId, parent_id),
        (r#"{"id":"1.21.9"}"#, MismatchedId, parent_id),
        (
            r#"{"id":"1.20.1","inheritsFrom":null}"#,
            InvalidParent,
            parent_id,
        ),
        (
            r#"{"id":"1.20.1","inheritsFrom":"../outside"}"#,
            InvalidId,
            "../outside",
        ),
        (
            r#"{"id":"1.20.1","inheritsFrom":"1.20.1"}"#,
            Cycle,
            parent_id,
        ),
        (r#"{"id":"1.20.1","inheritsFrom":"1.21.1"}"#, Cycle, CHILD),
        (
            r#"{"id":"1.20.1","extends":"base"}"#,
            UnsupportedFormat,
            parent_id,
        ),
        (
            r#"{"id":"1.20.1","processors":[]}"#,
            UnsupportedFormat,
            parent_id,
        ),
        (
            r#"{"id":"1.20.1","mainClass":1}"#,
            InvalidDocument,
            parent_id,
        ),
    ] {
        fs::write(&parent, bytes)?;
        rejected(&catalog, &candidate, reason, id)?;
    }
    #[cfg(unix)]
    {
        let original = tmp.path().join("moved-parent");
        fs::rename(parent.parent().context("parent directory")?, &original)?;
        std::os::unix::fs::symlink(original, parent.parent().context("parent directory")?)?;
        rejected(&catalog, &candidate, ChainReason::Alias, parent_id)?;
    }
    Ok(())
}

#[test]
fn inclusive_limits_apply_at_discovery_and_registration() -> anyhow::Result<()> {
    use ChainReason::{ChainSize, Depth, DocumentSize};
    for (sizes, too_many, reason, offender) in [
        (vec![0; 16], vec![0; 17], Depth, "1.20.16"),
        (vec![8 * MIB], vec![8 * MIB + 1], DocumentSize, CHILD),
        // Four full documents exactly meet the aggregate budget. A fifth does not.
        (
            vec![8 * MIB; 4],
            vec![8 * MIB, 8 * MIB, 8 * MIB, 8 * MIB, 0],
            ChainSize,
            "1.20.4",
        ),
    ] {
        let tmp = tempfile::tempdir()?;
        let root = tmp.path().canonicalize()?.join("minecraft");
        tree(&root, &sizes)?;
        profile(&root)?;
        let candidate = select(&root)?;
        assert!(candidate.importable);
        let control = Catalog::open(tmp.path().join("valid"))?;
        control.register_existing(&candidate, configure(&root))?;
        assert_eq!(control.snapshot()?.instances.len(), 1);
        tree(&root, &too_many)?;
        rejected(
            &Catalog::open(tmp.path().join("invalid"))?,
            &candidate,
            reason,
            offender,
        )?;
    }
    Ok(())
}
