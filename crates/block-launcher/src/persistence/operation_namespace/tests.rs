use super::{Catalog, Locations, NAME, create_operation_namespace};
use crate::{catalog::InstanceConfiguration, library::Library, storage};
use anyhow::Result;
use std::{fs, path::Path, sync::Arc};

fn save_locations(root: &Path, locations: &Locations) -> Result<()> {
    let _lease = storage::acquire(root)?;
    locations.validate(root)?.save(root)
}

#[test]
fn creates_once_in_unprovisioned_default_storage() -> Result<()> {
    let temp = tempfile::tempdir()?;
    let root = temp.path();
    save_locations(root, &Locations::default())?;
    let settings = fs::read(root.join("block.toml"))?;
    create_operation_namespace(root)?;
    let private = root.join(".block-operations-v1");
    assert!(fs::read_dir(&private)?.next().is_none());
    assert!(create_operation_namespace(root).is_err());
    assert_eq!(fs::read(root.join("block.toml"))?, settings);
    Ok(())
}

#[test]
fn declines_unused_custom_locations_and_materialized_default_trees() -> Result<()> {
    let temp = tempfile::tempdir()?;
    let root = temp.path().join("control");
    for locations in [
        Locations {
            library: Some(temp.path().join("games")),
            ..Locations::default()
        },
        Locations {
            cache: Some(temp.path().join("downloads")),
            ..Locations::default()
        },
    ] {
        save_locations(&root, &locations)?;
        let settings = fs::read(root.join("block.toml"))?;
        assert!(create_operation_namespace(&root).is_err());
        assert!(!root.join(NAME).try_exists()?);
        assert_eq!(fs::read(root.join("block.toml"))?, settings);
    }
    save_locations(&root, &Locations::default())?;
    for name in ["instances", "objects"] {
        let existing = root.join(name);
        fs::create_dir(&existing)?;
        assert!(create_operation_namespace(&root).is_err());
        assert!(!root.join(NAME).try_exists()?);
        assert!(fs::read_dir(&existing)?.next().is_none());
        fs::remove_dir(existing)?;
    }
    Ok(())
}

#[test]
fn older_library_blocks_first_creation_after_settings_are_restored() -> Result<()> {
    let temp = tempfile::tempdir()?;
    let catalog = Catalog::open(temp.path())?;
    let root = catalog.root();
    save_locations(
        root,
        &Locations {
            library: Some(root.join(NAME)),
            ..Locations::default()
        },
    )?;
    let active = Library::new(root.to_owned(), Arc::new(|_| {}), Arc::new(|_| {}))?;
    save_locations(root, &Locations::default())?;
    let settings = fs::read(root.join("block.toml"))?;

    let error = create_operation_namespace(root).unwrap_err();
    assert!(format!("{error:#}").contains("Storage is busy"));
    assert!(!root.join(NAME).try_exists()?);
    assert_eq!(fs::read(root.join("block.toml"))?, settings);
    drop(active);
    create_operation_namespace(root)
}

#[test]
fn never_adopts_player_directories_files_or_plausible_markers() -> Result<()> {
    let temp = tempfile::tempdir()?;
    let root = temp.path();
    let path = root.join(NAME);
    fs::write(&path, b"player file")?;
    assert!(create_operation_namespace(root).is_err());
    assert_eq!(fs::read(&path)?, b"player file");
    fs::remove_file(&path)?;
    fs::create_dir(&path)?;
    assert!(create_operation_namespace(root).is_err());
    assert!(fs::read_dir(&path)?.next().is_none());
    fs::write(path.join("owner"), b"v1")?;
    assert!(create_operation_namespace(root).is_err());
    assert_eq!(fs::read(path.join("owner"))?, b"v1");
    assert!(!root.join("block.toml").try_exists()?);
    Ok(())
}

#[test]
fn rejects_prospective_cache_library_and_game_locations() -> Result<()> {
    let temp = tempfile::tempdir()?;
    let catalog = Catalog::open(temp.path())?;
    let root = catalog.root();
    let planned = root.join(NAME.to_ascii_uppercase()).join("future");
    for locations in [
        Locations {
            cache: Some(planned.clone()),
            ..Locations::default()
        },
        Locations {
            library: Some(planned.clone()),
            ..Locations::default()
        },
    ] {
        save_locations(root, &locations)?;
        let bytes = fs::read(root.join("block.toml"))?;
        assert!(create_operation_namespace(root).is_err());
        assert_eq!(fs::read(root.join("block.toml"))?, bytes);
        assert!(!root.join(NAME).try_exists()?);
    }
    save_locations(root, &Locations::default())?;
    let game = catalog.create_instance_configured(
        "1.20.6".into(),
        None,
        None,
        InstanceConfiguration {
            name: "Legacy".into(),
            game_directory: planned,
            ..Default::default()
        },
    )?;
    let bytes = fs::read(root.join("block.toml"))?;
    assert!(create_operation_namespace(root).is_err());
    assert_eq!(fs::read(root.join("block.toml"))?, bytes);
    assert!(!root.join(NAME).try_exists()?);
    catalog.save_instance(
        &game.id,
        InstanceConfiguration {
            name: "Still editable".into(),
            ..(&game).into()
        },
    )?;
    assert_eq!(catalog.snapshot()?.instances[0].name, "Still editable");
    Ok(())
}

#[test]
fn populated_catalog_denies_first_creation_but_preserves_ordinary_games() -> Result<()> {
    let temp = tempfile::tempdir()?;
    let catalog = Catalog::open(temp.path().join("control"))?;
    let root = catalog.root();
    let resources = temp.path().join("resources");
    let game = catalog.create_instance_configured(
        "1.20.6".into(),
        Some(resources.clone()),
        None,
        InstanceConfiguration {
            name: "Existing".into(),
            game_directory: root.join("world"),
            ..Default::default()
        },
    )?;
    fs::write(resources.join("world.txt"), b"preserve")?;
    let settings = fs::read(root.join("block.toml"))?;
    assert!(create_operation_namespace(root).is_err());
    assert_eq!(fs::read(root.join("block.toml"))?, settings);
    assert!(!root.join(NAME).try_exists()?);
    assert_eq!(fs::read(resources.join("world.txt"))?, b"preserve");
    assert_eq!(catalog.snapshot()?.instances[0].id, game.id);
    catalog.save_instance(&game.id, InstanceConfiguration::from(&game))
}

#[cfg(unix)]
#[test]
fn refuses_live_and_dangling_links_without_touching_their_targets() -> Result<()> {
    use std::os::unix::fs::symlink;
    let temp = tempfile::tempdir()?;
    let root = temp.path();
    let target = root.join("player");
    let path = root.join(NAME);
    symlink(&target, &path)?;
    assert!(create_operation_namespace(root).is_err());
    assert!(!target.try_exists()?);
    fs::create_dir(&target)?;
    fs::write(target.join("save"), b"unchanged")?;
    assert!(create_operation_namespace(root).is_err());
    assert_eq!(fs::read_link(&path)?, target);
    assert_eq!(fs::read(target.join("save"))?, b"unchanged");
    fs::remove_file(&path)?;
    symlink(&path, root.join("preparations"))?;
    assert!(create_operation_namespace(root).is_err());
    assert_eq!(fs::read_link(root.join("preparations"))?, path);
    assert!(!path.try_exists()?);
    Ok(())
}

#[test]
fn invalid_catalog_or_migration_state_is_preserved_not_recovered() -> Result<()> {
    let temp = tempfile::tempdir()?;
    let root = temp.path();
    let config = root.join("block.toml");
    fs::write(&config, b"[catalog]\nschema_version = 1\n")?;
    assert!(create_operation_namespace(root).is_err());
    assert_eq!(fs::read(&config)?, b"[catalog]\nschema_version = 1\n");
    fs::remove_file(config)?;
    let journal = root.join(super::JOURNAL);
    fs::write(&journal, b"retained bytes")?;
    assert!(create_operation_namespace(root).is_err());
    assert_eq!(fs::read(journal)?, b"retained bytes");
    assert!(!root.join(NAME).try_exists()?);
    Ok(())
}
