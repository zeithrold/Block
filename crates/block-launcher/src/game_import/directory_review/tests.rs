use super::*;
use crate::game_import::{DiscoveryRoots, discover};
use anyhow::Context as _;
use std::{fs, path::Path};

fn offer(root: &Path, data: &str) -> anyhow::Result<GameCandidate> {
    let version = root.join("versions/1.20.1");
    fs::create_dir_all(&version)?;
    fs::write(version.join("1.20.1.json"), br#"{"id":"1.20.1"}"#)?;
    fs::write(
        root.join("launcher_profiles.json"),
        serde_json::to_vec(&serde_json::json!({
            "profiles":{"example":{"lastVersionId":"1.20.1","gameDir":data}}
        }))?,
    )?;
    discover(&DiscoveryRoots {
        official_launcher: Some(root.into()),
        ..Default::default()
    })
    .candidates
    .pop()
    .context("fixture discovery produced no offer")
}

#[test]
fn missing_game_data_does_not_turn_the_install_root_into_an_empty_inventory() -> anyhow::Result<()>
{
    let temp = tempfile::tempdir()?;
    let root = temp.path().canonicalize()?;
    let review = inspect_directory(&offer(&root, "absent")?);
    assert_eq!(
        review.source,
        ImportReviewSource::Directory {
            game_directory: root.clone()
        }
    );
    assert_eq!(review.isolation, ReviewFact::Unknown);
    assert_eq!((review.client_mods, review.resources), UNKNOWN);
    assert_eq!(review.status, ImportReviewStatus::Ready);
    assert!(!root.join("absent").exists());
    Ok(())
}

#[test]
fn changed_version_does_not_show_a_ready_directory_offer() -> anyhow::Result<()> {
    let temp = tempfile::tempdir()?;
    let candidate = offer(temp.path(), ".")?;
    fs::write(
        temp.path().join("versions/1.20.1/1.20.1.json"),
        br#"{"id":"1.20.1","new":true}"#,
    )?;
    assert!(matches!(
        inspect_directory(&candidate).status,
        ImportReviewStatus::Unsupported { .. }
    ));
    Ok(())
}

#[cfg(unix)]
#[test]
fn reference_counts_only_permitted_files_at_the_actual_data_location() -> anyhow::Result<()> {
    let temp = tempfile::tempdir()?;
    let data = temp.path().canonicalize()?.join("external");
    for path in [
        "config/one",
        "config/sub/two",
        "config/.env",
        "config/tokens/excluded",
        "config/.ssh/excluded",
        "config/ſession.lock",
        "config/.ſsh/inert",
        "config/ſecrets/inert",
        "saves/world/level.dat",
        "resourcepacks/pack.zip",
        "shaderpacks/one.zip",
        "mods/unproven.jar",
    ] {
        let path = data.join(path);
        fs::create_dir_all(path.parent().context("fixture path missing parent")?)?;
        fs::write(path, b"fixture")?;
    }
    let deep = (0..17).fold(std::path::PathBuf::new(), |path, _| path.join("nested"));
    fs::create_dir_all(data.join("config/ſecrets").join(&deep))?;
    let candidate = offer(temp.path(), "external")?;
    let review = inspect_directory(&candidate);
    assert_eq!(
        review.source,
        ImportReviewSource::Directory {
            game_directory: data.clone()
        }
    );
    assert_eq!(
        review.isolation,
        ReviewFact::Known(GameDataEvidence::Isolated {
            directory: data.clone()
        })
    );
    assert_eq!(review.client_mods, ReviewFact::Unknown);
    assert_eq!(
        review.resources,
        ReviewFact::Known(ResourceCounts {
            configs: 2,
            saves: 1,
            resource_packs: 1,
            shader_packs: 1
        })
    );
    assert_eq!(review.overlays, ReviewFact::NotApplicable);
    assert_eq!(fs::read(data.join("config/ſecrets/inert"))?, b"fixture");
    fs::create_dir_all(data.join("config/permitted").join(deep))?;
    assert_eq!(inspect_directory(&candidate).resources, ReviewFact::Unknown);
    Ok(())
}

#[cfg(unix)]
#[test]
fn nested_link_does_not_count_its_targets_or_discard_independent_mod_fact() -> anyhow::Result<()> {
    let temp = tempfile::tempdir()?;
    let external = tempfile::tempdir()?;
    fs::write(external.path().join("outside"), b"fixture")?;
    fs::create_dir(temp.path().join("config"))?;
    std::os::unix::fs::symlink(external.path(), temp.path().join("config/nested"))?;
    let review = inspect_directory(&offer(temp.path(), ".")?);
    assert_eq!(review.client_mods, ReviewFact::Known(0));
    assert_eq!(review.resources, ReviewFact::Unknown);
    Ok(())
}
