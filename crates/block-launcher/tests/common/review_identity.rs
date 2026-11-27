use anyhow::Context as _;
use block_launcher::{
    catalog::{Catalog, DataPolicy, InstanceConfiguration},
    game_import::{ChainError, ChainReason, DiscoveryRoots, GameCandidate, LocalVersion, discover},
};
use serde_json::{Value, json};
use std::{fs, path::Path};

fn document(root: &Path, id: &str, json: &Value) -> anyhow::Result<()> {
    let dir = root.join("versions").join(id);
    fs::create_dir_all(&dir)?;
    Ok(fs::write(
        dir.join(format!("{id}.json")),
        serde_json::to_vec(json)?,
    )?)
}

fn select(root: &Path, id: &str) -> anyhow::Result<GameCandidate> {
    discover(&DiscoveryRoots {
        adjacent_minecraft: Some(root.into()),
        official_launcher: None,
    })
    .candidates
    .into_iter()
    .find(|c| c.version_id.as_deref() == Some(id))
    .context("fixture not discovered")
}

fn submit(
    catalog: &Catalog,
    candidate: &GameCandidate,
) -> anyhow::Result<block_launcher::catalog::Instance> {
    catalog.register_existing(
        candidate,
        InstanceConfiguration {
            name: "Reviewed".into(),
            data_policy: DataPolicy::Shared,
            game_directory: candidate.resource_directory.clone(),
            ..Default::default()
        },
    )
}

#[test]
fn standalone_registration_requires_the_original_review() -> anyhow::Result<()> {
    let temp = tempfile::tempdir()?;
    let source = temp.path().join("game");
    let id = "1.20.1";
    document(&source, id, &json!({"id":id,"comment":"A"}))?;
    let candidate = select(&source, id)?;
    let mut bare = candidate.clone();
    bare.version_id = Some(id.into());
    let imported: GameCandidate = serde_json::from_value(serde_json::to_value(&candidate)?)?;
    let unreviewed_catalog = Catalog::open(temp.path().join("deserialized"))?;
    let error = submit(&unreviewed_catalog, &imported)
        .err()
        .context("deserialized input authorized a save")?;
    assert_eq!(
        error
            .downcast_ref::<ChainError>()
            .context("missing review error")?
            .reason,
        ChainReason::MissingReview
    );
    assert!(
        Catalog::open(unreviewed_catalog.root())?
            .snapshot()?
            .instances
            .is_empty()
    );
    document(&source, id, &json!({"id":id,"comment":"B"}))?;
    for (label, c) in [("reviewed", &candidate), ("bare", &bare)] {
        let catalog = Catalog::open(temp.path().join(label))?;
        let result = submit(&catalog, c);
        let stored = Catalog::open(catalog.root())?.snapshot()?.instances;
        let exists = super::common::path(catalog.root()).try_exists()?;
        println!(
            "standalone={label} catalog=absent->{exists} reopened=0->{} error={:?}",
            stored.len(),
            result.as_ref().err()
        );
        assert!(stored.is_empty() && !exists);
        let error = result.err().context("stale entry registered")?;
        let reason = error
            .downcast_ref::<ChainError>()
            .context("missing review error")?;
        assert_eq!(reason.version, id);
        assert_eq!(
            reason.reason,
            if label == "bare" {
                ChainReason::MissingReview
            } else {
                ChainReason::Changed
            }
        );
    }
    Ok(())
}

#[test]
fn numeric_child_cannot_hide_unresolved_inherited_fabric() -> anyhow::Result<()> {
    unresolved("1.21.1")
}

#[test]
fn unresolved_inherited_fabric_names_the_parent() -> anyhow::Result<()> {
    unresolved("my-install")
}

#[test]
fn numeric_child_inherits_a_recognized_fabric_build() -> anyhow::Result<()> {
    let temp = tempfile::tempdir()?;
    let root = temp.path().join("game");
    let parent = "1.20.1";
    let child = "1.21.1";
    document(
        &root,
        parent,
        &json!({"id":parent,"mainClass":"net.fabricmc.loader.impl.launch.knot.KnotClient","libraries":[{"name":"net.fabricmc:fabric-loader:0.15.11"}]}),
    )?;
    document(&root, child, &json!({"id":child,"inheritsFrom":parent}))?;
    let candidate = select(&root, child)?;
    let catalog = Catalog::open(temp.path().join("control"))?;
    catalog.register_existing(
        &candidate,
        InstanceConfiguration {
            name: "Inherited Fabric".into(),
            data_policy: DataPolicy::Shared,
            game_directory: root,
            target_id: "fabric-0.15.11".into(),
            ..Default::default()
        },
    )?;
    let stored = Catalog::open(catalog.root())?.snapshot()?.instances;
    assert_eq!(stored.len(), 1);
    let target = stored[0].targets.first().context("missing saved target")?;
    assert_eq!(target.kind, block_launcher::catalog::LoaderKind::Fabric);
    assert_eq!(target.loader_version.as_deref(), Some("0.15.11"));
    println!("pinned parent: reopened=0->1 target={}", target.id);
    Ok(())
}

fn unresolved(child: &str) -> anyhow::Result<()> {
    let temp = tempfile::tempdir()?;
    let source = temp.path().join("game");
    let parent = "1.20.1";
    document(
        &source,
        parent,
        &json!({"id":parent,"mainClass":"net.fabricmc.loader.impl.launch.knot.KnotClient"}),
    )?;
    document(&source, child, &json!({"id":child,"inheritsFrom":parent}))?;
    let candidate = select(&source, child)?;
    let catalog = Catalog::open(temp.path().join("catalog"))?;
    let result = submit(&catalog, &candidate);
    let count = Catalog::open(catalog.root())?.snapshot()?.instances.len();
    let exists = super::common::path(catalog.root()).try_exists()?;
    println!(
        "child={child} importable={} catalog=absent->{exists} reopened=0->{count} error={:?}",
        candidate.importable,
        result.as_ref().err()
    );
    assert!(!candidate.importable && count == 0 && !exists);
    let Some(LocalVersion::Invalid { error, .. }) = candidate.version_id else {
        anyhow::bail!("missing discovery diagnostic");
    };
    let failure = result.err().context("unsupported child registered")?;
    for observed in [
        &error,
        failure
            .downcast_ref::<ChainError>()
            .context("missing catalog diagnostic")?,
    ] {
        assert_eq!(
            (observed.reason, observed.version.as_str()),
            (ChainReason::UnsupportedFormat, parent)
        );
    }
    Ok(())
}
