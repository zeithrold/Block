use anyhow::Context as _;
use serde_json::{Value, json};

use super::{CandidateTarget, ChainReason, FreshPackReview, inspect_routes, pack};
use crate::{catalog::LoaderKind, game_import::ChainError};

fn targets(parent: &Value, child: &Value) -> anyhow::Result<(CandidateTarget, CandidateTarget)> {
    let temp = tempfile::tempdir()?;
    let path = temp.path().join("Garden.zip");
    pack(
        &path,
        &[
            ("versions/1.20.1/1.20.1.json", &serde_json::to_vec(parent)?),
            ("versions/Garden/Garden.json", &serde_json::to_vec(child)?),
        ],
    )?;
    let FreshPackReview::MultipleVersions { candidates, .. } = inspect_routes(&path)? else {
        anyhow::bail!("expected parent and child");
    };
    let row = |id| {
        candidates
            .iter()
            .find(|row| row.version_id == id)
            .map(|row| row.target.clone())
            .context("missing version")
    };
    Ok((row("1.20.1")?, row("Garden")?))
}

fn blocked(origin: &str) -> CandidateTarget {
    CandidateTarget::Blocked(ChainError {
        version: origin.to_owned(),
        reason: ChainReason::UnsupportedFormat,
    })
}

#[test]
fn bootstrap_override_needs_a_compatible_pinned_loader() -> anyhow::Result<()> {
    let parent = json!({"id":"1.20.1","mainClass":"net.minecraft.client.main.Main"});
    let mut child = json!({"id":"Garden","inheritsFrom":"1.20.1","mainClass":"cpw.mods.bootstraplauncher.BootstrapLauncher"});
    let vanilla = CandidateTarget::Ready {
        minecraft: "1.20.1".into(),
        loader: None,
    };
    assert_eq!(
        targets(&parent, &child)?,
        (vanilla.clone(), blocked("Garden"))
    );
    child["libraries"] = json!([{"name":"net.neoforged:neoforge:47.1.106"}]);
    assert_eq!(
        targets(&parent, &child)?,
        (
            vanilla,
            CandidateTarget::Ready {
                minecraft: "1.20.1".into(),
                loader: Some((LoaderKind::NeoForge, "1.20.1-47.1.106".into()))
            }
        )
    );
    child["mainClass"] = json!("net.fabricmc.loader.impl.launch.knot.KnotClient");
    assert_eq!(targets(&parent, &child)?.1, blocked("Garden"));
    Ok(())
}

#[test]
fn inherited_invalid_build_or_main_reports_its_source_document() -> anyhow::Result<()> {
    let child = json!({"id":"Garden","inheritsFrom":"1.20.1"});
    for parent in [
        json!({"id":"1.20.1","mainClass":"cpw.mods.modlauncher.Launcher","libraries":[{"name":"net.minecraftforge:forge:preview"}]}),
        json!({"id":"1.20.1","mainClass":"net.minecraft.launchwrapper.Launch"}),
    ] {
        assert_eq!(
            targets(&parent, &child)?,
            (blocked("1.20.1"), blocked("1.20.1"))
        );
    }
    // The child establishes Forge, but it borrows the invalid build from its parent.
    let parent = json!({"id":"1.20.1","mainClass":"cpw.mods.modlauncher.Launcher","libraries":[{"name":"net.minecraftforge:forge:preview"}]});
    let child =
        json!({"id":"Garden","inheritsFrom":"1.20.1","mainClass":"cpw.mods.modlauncher.Launcher"});
    assert_eq!(targets(&parent, &child)?.1, blocked("1.20.1"));
    Ok(())
}

#[test]
fn restating_a_shared_entry_point_preserves_the_inherited_neoforge_pin() -> anyhow::Result<()> {
    let ready = CandidateTarget::Ready {
        minecraft: "1.20.1".into(),
        loader: Some((LoaderKind::NeoForge, "1.20.1-47.1.106".into())),
    };
    for main in [
        "cpw.mods.modlauncher.Launcher",
        "cpw.mods.bootstraplauncher.BootstrapLauncher",
    ] {
        let parent = json!({"id":"1.20.1","mainClass":main,"libraries":[{"name":"net.neoforged:neoforge:47.1.106"}]});
        let mut child = json!({"id":"Garden","inheritsFrom":"1.20.1"});
        assert_eq!(targets(&parent, &child)?, (ready.clone(), ready.clone()));
        child["mainClass"] = json!(main);
        assert_eq!(targets(&parent, &child)?, (ready.clone(), ready.clone()));
        child["mainClass"] = json!("net.fabricmc.loader.impl.launch.knot.KnotClient");
        assert_eq!(targets(&parent, &child)?.1, blocked("Garden"));
    }
    Ok(())
}

#[test]
fn a_declared_invalid_pin_and_an_absent_pin_have_different_evidence() -> anyhow::Result<()> {
    let main = "cpw.mods.modlauncher.Launcher";
    let mut parent = json!({"id":"1.20.1","mainClass":main});
    let mut child = json!({"id":"Garden","inheritsFrom":"1.20.1","mainClass":main});
    // Without any supplied build the failing requirement is the effective main.
    assert_eq!(
        targets(&parent, &child)?,
        (blocked("1.20.1"), blocked("Garden"))
    );
    for value in ["", "preview"] {
        parent["libraries"] = json!([{"name":format!("net.minecraftforge:forge:{value}")}]);
        assert_eq!(
            targets(&parent, &child)?,
            (blocked("1.20.1"), blocked("1.20.1"))
        );
    }
    parent["libraries"] = json!([{"name":"net.minecraftforge:forge:1.20.1-47.2.0"}]);
    child["libraries"] = json!([{"name":"net.minecraftforge:forge:"}]);
    assert_eq!(targets(&parent, &child)?.1, blocked("Garden"));
    Ok(())
}

#[test]
fn two_explicit_families_do_not_become_one_pin_through_a_shared_main() -> anyhow::Result<()> {
    let parent = json!({"id":"1.20.1","mainClass":"net.minecraft.client.main.Main"});
    let mut child =
        json!({"id":"Garden","inheritsFrom":"1.20.1","mainClass":"cpw.mods.modlauncher.Launcher"});
    child["libraries"] = json!([
        {"name":"net.minecraftforge:forge:1.20.1-47.2.0"},
        {"name":"net.neoforged:neoforge:47.1.106"}
    ]);
    assert_eq!(targets(&parent, &child)?.1, blocked("Garden"));
    Ok(())
}
