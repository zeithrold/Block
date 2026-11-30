use std::{collections::BTreeSet, fs::File, io::Write as _, sync::Arc};

use anyhow::Context as _;
use tokio_util::sync::CancellationToken;
use zip::{ZipWriter, write::SimpleFileOptions};

use super::{
    BatchReview, GameSource, inspect, profile_evidence::decode, projection::Projection,
    source_association::Block,
};
use crate::modpack::{CandidateTarget, PlainCandidate, archive::Entry};

#[test]
fn declared_item_and_repeated_shared_excess_report_full_totals() -> anyhow::Result<()> {
    use super::{SelectionError, budget::BatchBudgetError};
    use crate::modpack::CandidateKey;

    // Planner arithmetic only: no large payload or crafted archive.
    let rows: Vec<_> = ["A", "B", "C"]
        .map(|id| PlainCandidate {
            key: CandidateKey {
                archive_sha256: [1; 32],
                root: String::new(),
                document: format!("versions/{id}/{id}.json"),
            },
            version_id: id.to_owned(),
            target: CandidateTarget::NeedsTarget {
                minecraft: "1.20.1".into(),
            },
        })
        .into();
    let keys = rows.iter().map(|r| &r.key).collect();
    let gib = 1_u64 << 30;
    for size in [2 * gib, 2 * gib + 1] {
        let entries = [Entry {
            index: 0,
            path: "saves/world.garden".into(),
            directory: false,
            size,
        }];
        let cancelled = CancellationToken::new();
        cancelled.cancel();
        assert_eq!(
            Projection::scan(&rows, &entries, &cancelled)
                .err()
                .context("cancelled scan returned plans")?
                .to_string(),
            "pack import cancelled"
        );
        let projection = Projection::scan(&rows, &entries, &CancellationToken::new())?;
        let plans = projection.associate(decode(None, None)).unwrap();
        let err = plans.selected_output(&keys).unwrap_err();
        match (size, err) {
            (s, SelectionError::Item(excess)) if s > 2 * gib => {
                assert_eq!(
                    plans.rows()[&rows[0].key].as_ref().unwrap().output,
                    Err(excess)
                );
                assert_eq!(
                    (excess.measured.bytes.0, excess.allowed.bytes.0),
                    (2 * gib + 1, 2 * gib)
                );
            }
            (s, SelectionError::Batch(BatchBudgetError::Limit(excess))) if s == 2 * gib => {
                assert_eq!(
                    (excess.measured.bytes.0, excess.allowed.bytes.0),
                    (6 * gib, 4 * gib)
                );
                assert_eq!(excess.measured.entries.0, 6);
            }
            (_, error) => panic!("wrong budget failure: {error:?}"),
        }
    }
    Ok(())
}

#[test]
fn admitted_game_data() -> anyhow::Result<()> {
    let temp = tempfile::tempdir()?;
    let path = temp.path().join("Garden.zip");
    let mut zip = ZipWriter::new(File::create(&path)?);
    let opts = SimpleFileOptions::default();
    let members = [
        ("versions/A/config/garden.weave", "abcd"),
        ("versions/A/.minecraft/saves/other.dat", "not merged"),
        ("versions/A/config/deep/sample.Js", "not executed"),
        ("versions/A/config/.block-state/value", "private"),
        ("versions/A/config/launcher_settings.json", "{}"),
        ("versions/A/config/credentials.json", "{}"),
        ("versions/A/options.txt/note", "not a direct game file"),
        ("versions/A/mods/flower.jar", "jar"),
        ("versions/B/.minecraft/saves/W/map.unknown", "world"),
        ("versions/B/options.txt", "not merged"),
        ("versions/C/config/nested/sample.SH", "not executed"),
        ("versions/D/config/settings.mystery", "unassociated"),
        ("saves/Shared/custom.garden", "common"),
        ("options.txt", "opt"),
    ];
    for (path, bytes) in members {
        zip.start_file(format!("Game/{path}"), opts)?;
        zip.write_all(bytes.as_bytes())?;
    }
    // Late explicit directory upgrades an implicit ancestor in-place.
    zip.add_directory("Game/versions/A/config/", opts)?;
    zip.add_directory("Game/versions/A/resourcepacks/", opts)?;
    zip.add_directory("Game/versions/E/.minecraft/", opts)?;
    zip.start_file("Game/launcher_profiles.json", opts)?;
    zip.write_all(br#"{"profiles":{"one":{"lastVersionId":"A","gameDir":"versions/A"}}}"#)?;
    zip.start_file("Game/launcher_profiles_microsoft_store.json", opts)?;
    zip.write_all(br#"{"profiles":{"two":{"lastVersionId":"B","gameDir":"versions/B/.minecraft"},"three":{"lastVersionId":"E","gameDir":"versions/E/.minecraft"}}}"#)?;
    zip.start_file("Game/versions/lost/lost.json", opts)?;
    zip.write_all(br#"{"id":"lost","inheritsFrom":"absent"}"#)?;
    for id in ["1.20.1", "A", "B", "C", "D", "E"] {
        zip.start_file(format!("Game/versions/{id}/{id}.json"), opts)?;
        let value = if id == "1.20.1" {
            serde_json::json!({"id":id,"mainClass":"net.minecraft.client.main.Main"})
        } else {
            serde_json::json!({"id":id,"inheritsFrom":"1.20.1"})
        };
        serde_json::to_writer(&mut zip, &value)?;
    }
    drop(zip.finish()?);

    let cancel = CancellationToken::new();
    let BatchReview::Versions(plans) = inspect(&path, &cancel)? else {
        anyhow::bail!("missing candidate plans");
    };
    let key = |id: &str| {
        plans
            .rows()
            .keys()
            .find(|k| k.document == format!("versions/{id}/{id}.json"))
            .unwrap()
    };
    let plan = |id| plans.rows()[key(id)].as_ref().unwrap();
    assert_eq!(plan("A").source, GameSource::VersionDirectory);
    assert!(plan("A").inventory.has_mods);
    assert!(
        matches!(&plan("A").target, CandidateTarget::NeedsTarget { minecraft } if minecraft == "1.20.1")
    );
    assert_eq!(plan("A").output.unwrap().totals().bytes.0, 7);
    assert_eq!(plan("B").source, GameSource::VersionMinecraftDirectory);
    assert_eq!(plan("E").source, GameSource::VersionMinecraftDirectory);
    assert!(plan("E").inventory.destinations.is_empty());
    assert!(matches!(
        plans.rows()[key("D")],
        Err(Block::CompetingLocalData)
    ));
    assert!(
        matches!(&plans.rows()[key("lost")], Err(Block::CandidateBlocked(e)) if e.version == "absent" && e.reason == crate::game_import::ChainReason::Missing)
    );
    assert_eq!(plan("C").source, GameSource::SharedRoot);
    assert!(Arc::ptr_eq(&plan("C").inventory, &plan("1.20.1").inventory));

    for (id, expected) in [
        (
            "A",
            vec![
                ("config", Some((14, "Game/versions/A/config", true, 0))),
                (
                    "config/garden.weave",
                    Some((0, "Game/versions/A/config/garden.weave", false, 4)),
                ),
                ("mods", None),
                (
                    "mods/flower.jar",
                    Some((7, "Game/versions/A/mods/flower.jar", false, 3)),
                ),
                (
                    "resourcepacks",
                    Some((15, "Game/versions/A/resourcepacks", true, 0)),
                ),
            ],
        ),
        (
            "B",
            vec![
                ("saves", None),
                ("saves/W", None),
                (
                    "saves/W/map.unknown",
                    Some((
                        8,
                        "Game/versions/B/.minecraft/saves/W/map.unknown",
                        false,
                        5,
                    )),
                ),
            ],
        ),
        (
            "C",
            vec![
                ("options.txt", Some((13, "Game/options.txt", false, 3))),
                ("saves", None),
                ("saves/Shared", None),
                (
                    "saves/Shared/custom.garden",
                    Some((12, "Game/saves/Shared/custom.garden", false, 6)),
                ),
            ],
        ),
    ] {
        let actual: Vec<_> = plan(id)
            .inventory
            .destinations
            .iter()
            .map(|(path, explicit)| {
                (
                    path.as_str(),
                    explicit
                        .as_ref()
                        .map(|e| (e.index, e.path.as_str(), e.directory, e.size)),
                )
            })
            .collect();
        assert_eq!(actual, expected, "{id}");
    }
    for (ids, expected) in [
        (vec!["A"], (7, 5)),
        (vec!["B"], (5, 3)),
        (vec!["E"], (0, 0)),
        (vec!["1.20.1", "A", "B", "C", "E"], (30, 16)),
    ] {
        let keys = ids.into_iter().map(key).collect::<BTreeSet<_>>();
        let total = plans.selected_output(&keys).expect("available selection");
        assert_eq!((total.bytes.0, total.entries.0), expected);
    }
    cancel.cancel();
    assert_eq!(
        inspect(&path, &cancel)
            .err()
            .context("cancelled scan returned a partial plan")?
            .to_string(),
        "pack import cancelled"
    );
    Ok(())
}
