use std::{fs, path::Path};

use anyhow::Context as _;
use block_launcher::{
    catalog::{Catalog, DataPolicy, InstanceConfiguration, InstanceOwnership},
    game_import::{DiscoveryRoots, discover},
};
use sha2::{Digest as _, Sha256};

fn sha256(bytes: &[u8]) -> String {
    format!("{:x}", Sha256::digest(bytes))
}

fn source_hashes(root: &Path) -> anyhow::Result<Vec<(String, String)>> {
    super::contents(root)?
        .into_iter()
        .filter(|(path, _)| root.join(path).is_file())
        .map(|(path, bytes)| Ok((path.display().to_string(), sha256(&bytes))))
        .collect()
}

#[derive(Debug)]
enum Parent {
    Unchanged,
    Removed,
    Replaced,
    AddedAfterReview,
}

#[test]
fn unchanged_parent_registers_only_the_child() -> anyhow::Result<()> {
    register(Parent::Unchanged)
}

#[test]
fn removed_parent_requires_rescan() -> anyhow::Result<()> {
    register(Parent::Removed)
}

#[test]
fn changed_parent_requires_rescan() -> anyhow::Result<()> {
    register(Parent::Replaced)
}

#[test]
fn adding_an_inheritance_edge_after_discovery_requires_rescan() -> anyhow::Result<()> {
    register(Parent::AddedAfterReview)
}

fn register(mutation: Parent) -> anyhow::Result<()> {
    let temp = tempfile::tempdir()?;
    let source = temp.path().join("minecraft");
    let child = "fabric-loader-0.15.11-1.20.1";
    let parent = "1.20.1";
    let parent_doc = source.join("versions/1.20.1/1.20.1.json");
    let child_dir = source.join("versions").join(child);
    fs::create_dir_all(&child_dir)?;
    fs::create_dir_all(parent_doc.parent().context("parent fixture")?)?;
    fs::write(&parent_doc, br#"{"id":"1.20.1","comment":"A"}"#)?;
    fs::create_dir(source.join("config"))?;
    fs::write(
        source.join("config/example.json"),
        br#"{"extends":"some-mod-defaults"}"#,
    )?;
    fs::write(
        child_dir.join(format!("{child}.json")),
        serde_json::to_vec(&if matches!(mutation, Parent::AddedAfterReview) {
            serde_json::json!({"id":child})
        } else {
            serde_json::json!({"id":child,"inheritsFrom":parent})
        })?,
    )?;
    let report = discover(&DiscoveryRoots {
        adjacent_minecraft: Some(source.clone()),
        official_launcher: None,
    });
    let candidate = report
        .candidates
        .iter()
        .find(|candidate| candidate.version_id.as_deref() == Some(child))
        .context("child candidate")?;
    assert!(candidate.importable);
    match mutation {
        Parent::Removed => fs::remove_file(&parent_doc)?,
        Parent::Replaced => fs::write(&parent_doc, br#"{"id":"1.20.1","comment":"B"}"#)?,
        Parent::Unchanged => {}
        Parent::AddedAfterReview => fs::write(
            child_dir.join(format!("{child}.json")),
            serde_json::to_vec(&serde_json::json!({"id":child,"inheritsFrom":parent}))?,
        )?,
    }
    let hashes = source_hashes(&source)?;
    let catalog = Catalog::open(temp.path().join("block"))?;
    let seed = super::common::instance(&catalog)?;
    catalog.delete_instance(&seed.id)?;
    let path = super::common::path(catalog.root());
    let before = fs::read(&path)?;
    assert!(catalog.snapshot()?.instances.is_empty());
    let result = catalog.register_existing(
        candidate,
        InstanceConfiguration {
            name: "Inherited".into(),
            data_policy: DataPolicy::Shared,
            game_directory: source.clone(),
            target_id: "fabric-0.15.11".into(),
            ..Default::default()
        },
    );
    let after = fs::read(&path)?;
    let stored = Catalog::open(catalog.root())?.snapshot()?.instances;
    let after_hashes = source_hashes(&source)?;
    println!(
        "case={mutation:?} catalog={} -> {}; stored={:?}; source_before={hashes:?}; source_after={after_hashes:?}",
        sha256(&before),
        sha256(&after),
        stored
            .iter()
            .map(|i| (&i.ownership, &i.name))
            .collect::<Vec<_>>()
    );
    assert_eq!(hashes, after_hashes);
    if matches!(mutation, Parent::Unchanged) {
        let instance = result?;
        assert_eq!(stored.len(), 1);
        assert_eq!(stored[0].id, instance.id);
        assert_eq!(stored[0].ownership, InstanceOwnership::Registered);
    } else {
        let error = result.as_ref().err().context("stale chain was accepted")?;
        let reason = error
            .downcast_ref::<block_launcher::game_import::ChainError>()
            .context("missing structured chain error")?;
        assert_eq!(
            reason.version,
            if matches!(mutation, Parent::AddedAfterReview) {
                child
            } else {
                parent
            }
        );
        assert!(
            result.is_err() && stored.is_empty() && before == after,
            "{mutation:?} parent was accepted or changed the on-disk catalog"
        );
    }
    Ok(())
}
