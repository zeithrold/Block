use super::{BASE, MISSING, index, pack};
use crate::{
    game_import::ChainReason,
    modpack::{
        CandidateKey, CandidateTarget, FreshInspection, batch, inspect_for_creation_cancellable,
        inspect_fresh_cancellable,
    },
};
use anyhow::Context as _;
use sha2::{Digest as _, Sha256};
use std::fs;
use tokio_util::sync::CancellationToken;

#[test]
fn ordinary_returns_the_complete_creation_inspection() -> anyhow::Result<()> {
    let dir = tempfile::tempdir()?;
    let cancel = CancellationToken::new();
    let mut manifest: serde_json::Value = serde_json::from_slice(&index("1.21.1"))?;
    manifest["files"][0]["env"] = serde_json::json!({"client":"optional","server":"unsupported"});
    let manifest = serde_json::to_vec(&manifest)?;
    let standard = [
        BASE,
        ("modrinth.index.json", &manifest),
        ("overrides/options.txt", b"ordinary".as_slice()),
    ];
    let plain = [("options.txt", b"manual".as_slice())];
    for (name, files) in [("Standard.mrpack", &standard[..]), ("Garden.zip", &plain)] {
        let path = dir.path().join(name);
        pack(&path, files)?;
        let expected = inspect_for_creation_cancellable(&path, &cancel)?;
        let FreshInspection::Ordinary(inspection) = inspect_fresh_cancellable(&path, &cancel)?
        else {
            anyhow::bail!("ordinary offer returned version plans");
        };
        assert_eq!(*inspection, expected);
    }
    Ok(())
}

#[test]
fn plans_keep_exact_keys_and_the_blocked_sibling() -> anyhow::Result<()> {
    let dir = tempfile::tempdir()?;
    let cancel = CancellationToken::new();
    for missing in [false, true] {
        let path = dir
            .path()
            .join(if missing { "Pair.zip" } else { "Single.zip" });
        let mut files = vec![BASE, ("Game/options.txt", b"game".as_slice())];
        if missing {
            files.push(MISSING);
        }
        pack(&path, &files)?;
        let bytes = fs::read(&path)?;
        let key = |document: &str| CandidateKey {
            archive_sha256: Sha256::digest(&bytes).into(),
            root: "Game".into(),
            document: document.into(),
        };
        let FreshInspection::Versions(plans) = inspect_fresh_cancellable(&path, &cancel)? else {
            anyhow::bail!("concrete version returned an ordinary inspection");
        };
        let rows = plans.rows();
        assert_eq!(rows.len(), if missing { 2 } else { 1 });
        let ready = rows[&key("versions/1.20.1/1.20.1.json")]
            .as_ref()
            .map_err(|error| anyhow::anyhow!("expected an admitted version: {error:?}"))?;
        assert_eq!(ready.source, batch::GameSource::SharedRoot);
        assert!(
            matches!(&ready.target, CandidateTarget::Ready { minecraft, loader: None } if minecraft == "1.20.1")
        );
        let output = ready
            .output
            .map_err(|error| anyhow::anyhow!("expected a projection: {error:?}"))?;
        assert_eq!(output.totals().bytes.0, 4);
        if missing {
            assert!(matches!(&rows[&key("versions/lost/lost.json")],
                Err(batch::Block::CandidateBlocked(e)) if e.version == "absent" && e.reason == ChainReason::Missing));
        }
        assert_eq!(fs::read(path)?, bytes);
    }
    assert_eq!(fs::read_dir(dir.path())?.count(), 2);
    Ok(())
}

#[test]
fn cancelled_fresh_offer_returns_no_result() -> anyhow::Result<()> {
    let dir = tempfile::tempdir()?;
    let path = dir.path().join("Garden.zip");
    pack(&path, &[BASE])?;
    let cancel = CancellationToken::new();
    cancel.cancel();
    let error = inspect_fresh_cancellable(&path, &cancel)
        .err()
        .context("cancelled inspection returned a result")?;
    assert_eq!(error.to_string(), "pack import cancelled");
    Ok(())
}
