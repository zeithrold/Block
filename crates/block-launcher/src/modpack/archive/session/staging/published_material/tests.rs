use std::io::Write as _;

use sha2::{Digest as _, Sha256};
use zip::{ZipWriter, write::SimpleFileOptions};

use super::{
    super::{Selected, Stage},
    *,
};
use crate::modpack::{
    CandidateTarget, PlainCandidate,
    batch::{
        GameSource,
        operation::{Confirmation, Header, Item, Selection, SourceOffer},
    },
};

const OPTIONS: &str = "options.txt";
const SAVE: &str = "saves/Garden/map.dat";
const EMPTY: &str = "resourcepacks";
const OPTIONS_BYTES: &[u8] = b"options";
const SAVE_BYTES: &[u8] = b"spring";

fn stage_fixture() -> Result<(tempfile::TempDir, Confirmation, Stage)> {
    let parent = tempfile::tempdir()?;
    let archive = tempfile::NamedTempFile::with_suffix(".zip")?;
    let mut zip = ZipWriter::new(archive.reopen()?);
    let options = SimpleFileOptions::default();
    for (path, contents) in [
        (
            "versions/1.20.1/1.20.1.json",
            br#"{"id":"1.20.1","mainClass":"net.minecraft.client.main.Main"}"#.as_slice(),
        ),
        (
            "versions/B/B.json",
            br#"{"id":"B","inheritsFrom":"1.20.1"}"#,
        ),
        (OPTIONS, OPTIONS_BYTES),
        (SAVE, SAVE_BYTES),
    ] {
        zip.start_file(path, options)?;
        zip.write_all(contents)?;
    }
    zip.add_directory(format!("{EMPTY}/"), options)?;
    zip.finish()?;
    let archive_sha256 = Sha256::digest(fs::read(archive.path())?).into();
    let selection = ["B", "1.20.1"]
        .into_iter()
        .map(|id| Selection {
            candidate: PlainCandidate {
                key: CandidateKey {
                    archive_sha256,
                    root: String::new(),
                    document: format!("versions/{id}/{id}.json"),
                },
                version_id: id.into(),
                target: CandidateTarget::Ready {
                    minecraft: "1.20.1".into(),
                    loader: None,
                },
            },
            name: id.into(),
            source: GameSource::SharedRoot,
            explicit_target: None,
        })
        .collect();
    let confirmation = Confirmation::freeze(
        SourceOffer {
            locator: archive.path().to_owned(),
            label: "Garden".into(),
        },
        selection,
    )?;
    let cancel = CancellationToken::new();
    let header = confirmation.header();
    let selected = header.items.first().context("missing fixture selection")?;
    let stage = Selected::admit(archive.path(), &selected.key, &cancel)?.stage(&parent, &cancel)?;
    Ok((parent, confirmation, stage))
}

fn expected<'a>(operation: OperationId, item: &'a Item) -> Result<ExpectedManifest<'a>> {
    let file = |bytes: &[u8]| -> Result<Entry> {
        Ok(Entry::File {
            length: ProjectedBytes(u64::try_from(bytes.len())?),
            digest: Sha256Digest(Sha256::digest(bytes).into()),
        })
    };
    Ok(ExpectedManifest {
        binding: Binding {
            operation,
            instance: item.instance,
            key: &item.key,
        },
        entries: BTreeMap::from([
            (OPTIONS, file(OPTIONS_BYTES)?),
            (SAVE, file(SAVE_BYTES)?),
            (EMPTY, Entry::Directory),
            ("saves", Entry::Directory),
            ("saves/Garden", Entry::Directory),
        ]),
    })
}

fn offered<'a>(header: &Header, item: &Item, stage: &'a Stage) -> OfferedMaterial<'a> {
    OfferedMaterial {
        root: stage.directory.path(),
        claimed: Binding {
            operation: header.operation,
            instance: item.instance,
            key: &stage.key,
        },
    }
}

#[test]
fn real_stage_matches_independent_fixture_material() -> Result<()> {
    let (_parent, confirmation, stage) = stage_fixture()?;
    let header = confirmation.header();
    let item = header.items.first().context("missing fixture selection")?;
    let manifest = expected(header.operation, item)?;
    manifest.verify(offered(header, item, &stage), &CancellationToken::new())
}

#[test]
fn identical_bytes_do_not_substitute_for_the_exact_item_candidate_or_operation() -> Result<()> {
    let (_parent, confirmation, stage) = stage_fixture()?;
    let header = confirmation.header();
    let [item, sibling] = header.items.as_slice() else {
        anyhow::bail!("expected two fixture selections");
    };
    let mut manifest = expected(header.operation, item)?;
    let binding = manifest.binding;
    for wrong in [
        Binding {
            instance: sibling.instance,
            ..binding
        },
        Binding {
            key: &sibling.key,
            ..binding
        },
        Binding {
            operation: OperationId(Uuid::new_v4()),
            ..binding
        },
    ] {
        manifest.binding = wrong;
        let error = manifest
            .verify(offered(header, item, &stage), &CancellationToken::new())
            .expect_err("material matched a different expected identity");
        assert_eq!(error.downcast::<Rejection>()?, Rejection::Binding);
    }
    Ok(())
}

#[test]
fn immutable_trees_with_added_missing_or_changed_material_are_rejected() -> Result<()> {
    for (relative, edit, reason) in [
        (OPTIONS, None, Rejection::Missing),
        (EMPTY, None, Rejection::Missing),
        (
            "saves/Garden/extra.dat",
            Some(b"extra".as_slice()),
            Rejection::Extra,
        ),
        (SAVE, Some(b"autumn"), Rejection::Digest),
        (SAVE, Some(b"short"), Rejection::Length),
    ] {
        let (_parent, confirmation, stage) = stage_fixture()?;
        let header = confirmation.header();
        let item = header.items.first().context("missing fixture selection")?;
        let manifest = expected(header.operation, item)?;
        let path = stage.directory.path().join(relative);
        match edit {
            Some(bytes) => fs::write(path, bytes)?,
            None if relative == EMPTY => fs::remove_dir(path)?,
            None => fs::remove_file(path)?,
        }
        let error = manifest
            .verify(offered(header, item, &stage), &CancellationToken::new())
            .expect_err("material with a different projected set or payload was accepted");
        assert_eq!(
            error.downcast::<Rejection>()?,
            reason,
            "{relative}: {edit:?}"
        );
    }
    Ok(())
}
