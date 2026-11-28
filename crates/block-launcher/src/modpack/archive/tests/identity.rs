use super::{index, pack};
use crate::modpack::{
    ImportReviewStatus, ResourceCounts, ReviewFact, descriptor, extract_overrides, inspect,
    inspect_with_review,
};
use std::fs;

#[test]
fn plain_root_requires_permitted_evidence_and_preserves_wrapped_spelling() -> anyhow::Result<()> {
    let temporary = tempfile::tempdir()?;
    let source = temporary.path().join("roots.zip");
    let version = (
        "Wrapper/Minecraft/versions/1.20.1/1.20.1.json",
        br#"{"id":"1.20.1","mainClass":"net.minecraft.client.main.Main"}"#.as_slice(),
    );
    let omitted = ("Competitor/mods/.git/HEAD", b"inert".as_slice());
    let options = ("Wrapper/Minecraft/options.txt", b"settings".as_slice());
    for (index, records) in [
        vec![version, options, omitted],
        vec![omitted, options, version],
    ]
    .into_iter()
    .enumerate()
    {
        pack(&source, &records)?;
        let (inspection, review) = inspect_with_review(&source)?;
        assert_eq!(review.status, ImportReviewStatus::Ready);
        let dest = temporary.path().join(index.to_string());
        extract_overrides(&source, &inspection, &dest, &Default::default())?;
        assert_eq!(fs::read(dest.join("options.txt"))?, b"settings");
        assert_eq!(fs::read_dir(dest)?.count(), 1);
    }
    for (records, reason) in [
        (vec![omitted], "no supported Minecraft"),
        (
            vec![omitted, ("Other/mods/.git/HEAD", b"inert")],
            "no supported Minecraft",
        ),
        (
            vec![options, ("Other/options.txt", b"settings")],
            "several possible Minecraft",
        ),
    ] {
        pack(&source, &records)?;
        let Err(error) = inspect(&source) else {
            anyhow::bail!("invalid root was accepted");
        };
        assert!(error.to_string().contains(reason));
    }
    Ok(())
}

#[test]
fn portable_categories_and_exclusions_keep_original_overlay_names() -> anyhow::Result<()> {
    let temp = tempfile::tempdir()?;
    let source = temp.path().join("local.zip");
    pack(
        &source,
        &[
            ("config/kept", b"ok"),
            ("modſ/sample.jar", b"unknown"),
            ("ſaves/World/level.dat", b"world"),
            ("logſ/latest.log", b"omit"),
            ("config/ſession.lock", b"omit"),
            ("aſſets/data", b"omit"),
            (".blocK-notes/data", b"omit"),
        ],
    )?;
    let (inspected, review) = inspect_with_review(&source)?;
    assert_eq!(review.client_mods, ReviewFact::Unknown);
    assert_eq!(
        review.resources,
        ReviewFact::Known(ResourceCounts {
            configs: 1,
            saves: 1,
            ..Default::default()
        })
    );
    let ReviewFact::Known(overlays) = review.overlays else {
        anyhow::bail!("missing overlay list");
    };
    assert_eq!(
        overlays
            .iter()
            .map(|file| file.path.as_str())
            .collect::<Vec<_>>(),
        ["config/kept", "modſ/sample.jar", "ſaves/World/level.dat"]
    );
    let dest = temp.path().join("result");
    extract_overrides(&source, &inspected, &dest, &Default::default())?;
    assert_eq!(fs::read(dest.join("modſ/sample.jar"))?, b"unknown");
    assert_eq!(fs::read(dest.join("ſaves/World/level.dat"))?, b"world");
    assert_eq!(fs::read_dir(&dest)?.count(), 3);
    assert!(!dest.join("config/ſession.lock").exists());
    Ok(())
}

#[test]
fn plain_mod_alias_prevents_an_automatic_vanilla_target() -> anyhow::Result<()> {
    let temp = tempfile::tempdir()?;
    let source = temp.path().join("game.zip");
    let profile = (
        "versions/1.20.1/1.20.1.json",
        br#"{"id":"1.20.1","mainClass":"net.minecraft.client.main.Main"}"#.as_slice(),
    );
    pack(&source, &[profile])?;
    assert_eq!(
        inspect_with_review(&source)?.1.status,
        ImportReviewStatus::Ready
    );
    pack(&source, &[profile, ("modſ/sample.jar", b"unknown")])?;
    assert_eq!(
        inspect_with_review(&source)?.1.status,
        ImportReviewStatus::NeedsTarget
    );
    // Without the version marker, the Unicode mod directory alone still identifies the game root.
    pack(&source, &[("modſ/sample.jar", b"unknown")])?;
    let (inspection, review) = inspect_with_review(&source)?;
    assert!(inspection.has_mods);
    assert_eq!(review.client_mods, ReviewFact::Unknown);
    let restricted = temp.path().join("game.mrpacK");
    fs::rename(source, &restricted)?;
    assert!(inspect_with_review(&restricted).is_err());
    Ok(())
}

#[test]
fn equivalent_destinations_are_rejected_before_extraction() -> anyhow::Result<()> {
    let temp = tempfile::tempdir()?;
    let source = temp.path().join("unicode.zip");
    pack(
        &source,
        &[("config/café.cfg", b"first"), ("config/設定.cfg", b"other")],
    )?;
    let (inspection, review) = inspect_with_review(&source)?;
    assert_eq!(
        review.resources,
        ReviewFact::Known(ResourceCounts {
            configs: 2,
            ..Default::default()
        })
    );
    let dest = temp.path().join("clean");
    extract_overrides(&source, &inspection, &dest, &Default::default())?;
    assert_eq!(fs::read_dir(dest.join("config"))?.count(), 2);
    assert_eq!(fs::read(dest.join("config/café.cfg"))?, b"first");
    assert_eq!(fs::read(dest.join("config/設定.cfg"))?, b"other");

    let dest = temp.path().join("changed");
    for (left, right) in [
        ("config/café.cfg", "config/cafe\u{301}.cfg"),
        ("config/café/a", "config/cafe\u{301}/b"),
    ] {
        pack(&source, &[(left, b"first"), (right, b"last")])?;
        assert!(inspect_with_review(&source).is_err(), "{left} / {right}");
        assert!(extract_overrides(&source, &inspection, &dest, &Default::default()).is_err());
        assert!(!dest.exists());
    }
    Ok(())
}

#[cfg(unix)]
#[test]
fn plain_review_file_reopens_with_the_offered_format_and_display_name() -> anyhow::Result<()> {
    use crate::modpack::ImportReviewSource;
    use std::os::unix::fs::symlink;

    let temp = tempfile::tempdir()?;
    let offered = temp.path().join("offered.zip");
    // The canonical path locates bytes; its extension isn't a second offer.
    let actual = temp.path().join("actual.mrpack");
    pack(&actual, &[("config/value", b"unchanged")])?;
    symlink(&actual, &offered)?;
    let (mut inspected, review) = inspect_with_review(&offered)?;
    assert_eq!(inspected, inspect(&offered)?);
    assert_eq!(review.name, "offered");
    let ImportReviewSource::Archive { file, .. } = review.source else {
        anyhow::bail!("missing archive file");
    };
    assert_eq!(file, actual.canonicalize()?);
    inspected.select_target("1.20.1".into(), None)?;
    for (source, name) in [(&file, "resolved"), (&offered, "original")] {
        let dest = temp.path().join(name);
        extract_overrides(source, &inspected, &dest, &Default::default())?;
        assert_eq!(fs::read(dest.join("config/value"))?, b"unchanged");
    }
    assert!(inspect_with_review(&actual).is_err());
    Ok(())
}

#[test]
fn reserved_client_declarations_cannot_reach_ready_even_when_optional() -> anyhow::Result<()> {
    let temp = tempfile::tempdir()?;
    let source = temp.path().join("declared.mrpack");
    let mut manifest: serde_json::Value = serde_json::from_slice(&index("1.20.1"))?;
    manifest["files"][0]["env"] = serde_json::json!({"client":"optional"});
    for path in [
        "config/.block-notes.txt",
        ".block-notes.txt",
        ".BLOCK-notes/a",
    ] {
        manifest["files"][0]["path"] = path.into();
        pack(
            &source,
            &[("modrinth.index.json", &serde_json::to_vec(&manifest)?)],
        )?;
        let result = inspect_with_review(&source);
        if path.starts_with("config/") {
            let (inspection, review) = result?;
            assert_eq!(review.status, ImportReviewStatus::Ready);
            descriptor::from_inspection(&inspection, &Default::default())?;
        } else {
            assert!(result.is_err(), "accepted reserved declaration {path}");
        }
    }
    Ok(())
}
