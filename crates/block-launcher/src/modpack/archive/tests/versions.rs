use super::{index, pack};
use crate::{
    game_import::ChainReason,
    modpack::{CandidateTarget, FreshPackReview, ImportReviewStatus, inspect, inspect_routes},
};
use anyhow::Context as _;
use sha2::{Digest as _, Sha256};
use std::fs;

const BASE: (&str, &[u8]) = (
    "Game/versions/1.20.1/1.20.1.json",
    br#"{"id":"1.20.1","mainClass":"net.minecraft.client.main.Main"}"#,
);
const MISSING: (&str, &[u8]) = (
    "Game/versions/lost/lost.json",
    br#"{"id":"lost","inheritsFrom":"absent"}"#,
);

mod fresh;
mod targets;

#[test]
fn repacking_changes_identity_but_not_version_mapping() -> anyhow::Result<()> {
    let temp = tempfile::tempdir()?;
    let path = temp.path().join("Garden.zip");
    let mut profiles = [
        BASE,
        (
            "Game/versions/b/b.json",
            br#"{"id":"b","inheritsFrom":"1.20.1"}"#.as_slice(),
        ),
        MISSING,
        (
            "Game/versions/a/a.json",
            br#"{"id":"a","inheritsFrom":"1.20.1"}"#.as_slice(),
        ),
    ];
    let mut first_digest = None;
    for _ in 0..2 {
        pack(&path, &profiles)?;
        let digest: [u8; 32] = Sha256::digest(fs::read(&path)?).into();
        assert_ne!(first_digest, Some(digest));
        first_digest = Some(digest);
        let FreshPackReview::MultipleVersions { candidates, .. } = inspect_routes(&path)? else {
            anyhow::bail!("expected version list");
        };
        assert_eq!(candidates.len(), 4);
        for (row, id) in candidates.iter().zip(["1.20.1", "a", "b", "lost"]) {
            assert_eq!(row.version_id, id);
            assert_eq!(row.key.document, format!("versions/{id}/{id}.json"));
            assert_eq!(row.key.root, "Game");
            assert_eq!(row.key.archive_sha256, digest);
            if id == "lost" {
                assert!(
                    matches!(&row.target, CandidateTarget::Blocked(error) if error.version == "absent" && error.reason == ChainReason::Missing)
                );
            } else {
                assert_eq!(
                    row.target,
                    CandidateTarget::Ready {
                        minecraft: "1.20.1".into(),
                        loader: None
                    }
                );
            }
        }
        let renamed = temp.path().join("Other.zip");
        fs::rename(&path, &renamed)?;
        let FreshPackReview::MultipleVersions {
            candidates: again, ..
        } = inspect_routes(&renamed)?
        else {
            anyhow::bail!("rename lost version list");
        };
        assert_eq!(again, candidates);
        assert!(
            inspect(&renamed)
                .err()
                .context("multiple versions returned one inspection")?
                .to_string()
                .contains("candidate selection required")
        );
        profiles.reverse();
    }
    Ok(())
}

#[test]
fn invalid_singleton_is_reviewable_but_never_a_manual_target() -> anyhow::Result<()> {
    let temp = tempfile::tempdir()?;
    let path = temp.path().join("Garden.zip");
    for (bytes, reason) in [
        (MISSING.1, ChainReason::Missing),
        (br#"{}"#.as_slice(), ChainReason::MismatchedId),
        (
            br#"{"id":"lost","extends":"other"}"#.as_slice(),
            ChainReason::UnsupportedFormat,
        ),
        (
            br#"{"id":"lost","inheritsFrom":"lost"}"#.as_slice(),
            ChainReason::Cycle,
        ),
    ] {
        pack(&path, &[(MISSING.0, bytes)])?;
        let FreshPackReview::SingleVersion { review, candidate } = inspect_routes(&path)? else {
            anyhow::bail!("expected single row");
        };
        assert!(matches!(
            review.status,
            ImportReviewStatus::Unsupported { .. }
        ));
        assert!(
            matches!(candidate.target, CandidateTarget::Blocked(error) if error.reason == reason)
        );
        let error = inspect(&path)
            .err()
            .context("blocked row returned an inspection")?;
        assert_eq!(
            error
                .downcast_ref::<crate::game_import::ChainError>()
                .context("expected chain failure")?
                .reason,
            reason
        );
    }
    Ok(())
}

#[test]
fn standard_marker_preempts_a_plain_version_tree() -> anyhow::Result<()> {
    let temp = tempfile::tempdir()?;
    let path = temp.path().join("Standard.zip");
    pack(
        &path,
        &[BASE, MISSING, ("modrinth.index.json", &index("1.21.1"))],
    )?;
    let FreshPackReview::Ordinary(review) = inspect_routes(&path)? else {
        anyhow::bail!("standard pack split into rows");
    };
    assert_eq!(review.name, "Synthetic pack");
    let crate::modpack::batch::BatchReview::Ordinary(batch) =
        crate::modpack::batch::inspect(&path, &Default::default())?
    else {
        anyhow::bail!("standard pack split into batch plans");
    };
    assert_eq!(*batch, review);
    Ok(())
}

#[test]
fn singular_copy_rechecks_exact_bytes_not_just_the_profile_declaration() -> anyhow::Result<()> {
    let temp = tempfile::tempdir()?;
    let path = temp.path().join("Garden.zip");
    pack(&path, &[BASE])?;
    let inspection = inspect(&path)?;
    let copy = temp.path().join("copy");
    pack(
        &path,
        &[(
            BASE.0,
            br#"{"mainClass":"net.minecraft.client.main.Main","id":"1.20.1"}"#,
        )],
    )?;
    let error = crate::modpack::extract_overrides(&path, &inspection, &copy, &Default::default())
        .err()
        .context("same declarations hid changed bytes")?;
    assert!(error.to_string().contains("inspect it again"));
    assert!(!copy.exists());
    Ok(())
}

#[test]
fn complete_inventory_or_count_error_and_depth_is_per_row() -> anyhow::Result<()> {
    let temp = tempfile::tempdir()?;
    let path = temp.path().join("Garden.zip");
    let mut profiles = vec![(BASE.0.to_owned(), BASE.1.to_vec())];
    for n in 1..=256 {
        let parent = if (2..=16).contains(&n) {
            format!("v{}", n - 1)
        } else {
            "1.20.1".to_owned()
        };
        profiles.push((
            format!("Game/versions/v{n}/v{n}.json"),
            format!(r#"{{"id":"v{n}","inheritsFrom":"{parent}"}}"#).into_bytes(),
        ));
    }
    let records: Vec<_> = profiles
        .iter()
        .map(|(path, bytes)| (path.as_str(), bytes.as_slice()))
        .collect();
    pack(&path, &records[..256])?;
    let FreshPackReview::MultipleVersions { candidates, .. } = inspect_routes(&path)? else {
        anyhow::bail!("missing candidate inventory");
    };
    assert_eq!(candidates.len(), 256);
    let row = |id| {
        candidates
            .iter()
            .find(|row| row.version_id == id)
            .context("missing row")
    };
    assert!(matches!(row("v15")?.target, CandidateTarget::Ready { .. }));
    assert!(
        matches!(&row("v16")?.target, CandidateTarget::Blocked(error) if error.reason == ChainReason::Depth && error.version == "1.20.1")
    );
    pack(&path, &records)?;
    let error = inspect_routes(&path)
        .err()
        .context("truncated inventory admitted")?;
    assert!(error.to_string().contains("count exceeds 256"));
    Ok(())
}

#[test]
fn batch_review_keeps_admitted_profiles_after_offer_replacement() -> anyhow::Result<()> {
    use super::super::{Offer, session::Session};
    use crate::modpack::batch::{self, BatchReview, GameSource};
    use tokio_util::sync::CancellationToken;
    let dir = tempfile::tempdir()?;
    let path = dir.path().join("Garden.zip");
    let cancel = CancellationToken::new();
    pack(
        &path,
        &[
            BASE,
            ("Game/mods/common.jar", b"inert"),
            ("Game/versions/1.20.1/options.txt", b"local"),
            (
                "Game/launcher_profiles_microsoft_store.json",
                br#"{"profiles":{"game":{"lastVersionId":"1.20.1","gameDir":"versions/1.20.1"}}}"#,
            ),
        ],
    )?;
    let session = Session::fresh(&path, Offer::fresh(&path, None), &cancel)?;
    // A new ordinary offer at the same path must not supply evidence for this session.
    fs::rename(&path, dir.path().join("original.zip"))?;
    pack(&path, &[("options.txt", b"replacement")])?;
    let BatchReview::Versions(plans) = session.batch_review(path.clone(), &cancel)? else {
        anyhow::bail!("lost admitted version");
    };
    let mut rows = plans.rows().values();
    let plan = rows
        .next()
        .context("lost admitted version")?
        .as_ref()
        .map_err(|error| anyhow::anyhow!("expected an admitted version: {error:?}"))?;
    assert!(rows.next().is_none());
    assert_eq!(plan.source, GameSource::VersionDirectory);
    assert!(
        matches!(&plan.target, CandidateTarget::Ready { minecraft, loader: None } if minecraft == "1.20.1")
    );
    let output = plan
        .output
        .map_err(|error| anyhow::anyhow!("expected a projection: {error:?}"))?;
    assert_eq!(output.totals().bytes.0, 5);
    let BatchReview::Ordinary(review) = batch::inspect(&path, &cancel)? else {
        anyhow::bail!("replacement split into versions");
    };
    assert_eq!(*review, crate::modpack::inspect_with_review(&path)?.1);
    Ok(())
}
