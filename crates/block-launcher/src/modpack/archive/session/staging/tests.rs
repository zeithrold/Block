use std::{
    fs::File,
    io::{self, Write as _},
};

use sha2::{Digest as _, Sha256};
use zip::{ZipWriter, write::SimpleFileOptions};

use super::*;

const WORLD: &str = "saves/Garden/map.unknown";

fn offer(path: &Path, world: &[u8]) -> Result<()> {
    let mut zip = ZipWriter::new(File::create(path)?);
    let options = SimpleFileOptions::default();
    for (name, payload) in [
        (
            "Game/versions/1.20.1/1.20.1.json",
            br#"{"id":"1.20.1","mainClass":"net.minecraft.client.main.Main"}"#.as_slice(),
        ),
        (
            "Game/versions/B/B.json",
            br#"{"id":"B","inheritsFrom":"1.20.1"}"#,
        ),
        (
            "Game/versions/C/C.json",
            br#"{"id":"C","inheritsFrom":"1.20.1"}"#,
        ),
        (
            "Game/launcher_profiles.json",
            br#"{"profiles":{"private":{"lastVersionId":"C","gameDir":"versions/C"}}}"#,
        ),
        ("Game/versions/C/saves/Garden/map.unknown", b"private world"),
        ("Game/versions/C/config/example.js", b"inert text"),
        ("Game/saves/Garden/map.unknown", world),
        ("Game/options.txt", b"options"),
        ("Game/saves/Garden/example.sh", b"inert text"),
    ] {
        zip.start_file(name, options)?;
        zip.write_all(payload)?;
    }
    zip.add_directory("Game/resourcepacks/", options)?;
    zip.finish()?;
    Ok(())
}

fn key(bytes: &[u8], id: &str) -> CandidateKey {
    CandidateKey {
        archive_sha256: Sha256::digest(bytes).into(),
        root: "Game".into(),
        document: format!("versions/{id}/{id}.json"),
    }
}

fn names(path: &Path) -> io::Result<BTreeSet<String>> {
    fs::read_dir(path)?
        .map(|e| Ok(e?.file_name().to_string_lossy().into_owned()))
        .collect()
}

#[test]
fn shared_copies_are_independent_and_private_selection_uses_only_its_own_tree() -> Result<()> {
    let input = tempfile::tempdir()?;
    let stages = tempfile::tempdir()?;
    let path = input.path().join("Garden.zip");
    offer(&path, b"shared world")?;
    let original = fs::read(&path)?;
    let cancel = CancellationToken::new();
    let stage = |id| Selected::admit(&path, &key(&original, id), &cancel)?.stage(&stages, &cancel);
    let a = stage("1.20.1")?;
    let b = stage("B")?;
    let c = stage("C")?;
    for (copy, id, bytes) in [
        (&a, "1.20.1", b"shared world".as_slice()),
        (&b, "B", b"shared world"),
        (&c, "C", b"private world"),
    ] {
        assert_eq!(copy.key, key(&original, id));
        let root = copy.directory.path();
        let mut expected =
            BTreeMap::from([(WORLD.to_owned(), Sha256Digest(Sha256::digest(bytes).into()))]);
        let mut roots = BTreeSet::from(["saves".to_owned()]);
        if id != "C" {
            expected.insert(
                "options.txt".into(),
                Sha256Digest(Sha256::digest(b"options").into()),
            );
            roots.extend(["options.txt".into(), "resourcepacks".into()]);
            assert!(names(&root.join("resourcepacks"))?.is_empty());
        }
        assert_eq!(names(root)?, roots);
        assert_eq!(
            names(&root.join("saves"))?,
            BTreeSet::from(["Garden".into()])
        );
        assert_eq!(
            names(&root.join("saves/Garden"))?,
            BTreeSet::from(["map.unknown".into()])
        );
        assert_eq!(copy.digests, expected);
        assert_eq!(fs::read(root.join(WORLD))?, bytes);
        #[cfg(unix)]
        {
            use std::os::unix::fs::PermissionsExt as _;
            assert_eq!(fs::metadata(root)?.permissions().mode() & 0o077, 0);
        }
    }
    fs::write(a.directory.path().join(WORLD), b"edited")?;
    fs::remove_file(a.directory.path().join("options.txt"))?;
    assert_eq!(fs::read(b.directory.path().join(WORLD))?, b"shared world");
    assert_eq!(
        fs::read(b.directory.path().join("options.txt"))?,
        b"options"
    );
    assert_eq!(fs::read(&path)?, original);
    drop((a, b, c));
    assert!(names(stages.path())?.is_empty());
    Ok(())
}

#[test]
fn replacement_cannot_redirect_an_admitted_copy_or_accept_the_old_key() -> Result<()> {
    let input = tempfile::tempdir()?;
    let path = input.path().join("Garden.zip");
    let stages = tempfile::tempdir()?;
    let cancel = CancellationToken::new();
    offer(&path, b"spring")?;
    let bytes = fs::read(&path)?;
    let selected = key(&bytes, "B");
    let admitted = Selected::admit(&path, &selected, &cancel)?;
    let renamed = input.path().join("prior.zip");
    fs::rename(&path, &renamed)?;
    offer(&path, b"autumn")?;
    let alternate = fs::read(&path)?;
    let retained = admitted.stage(&stages, &cancel)?;
    let prior = names(stages.path())?;
    for wrong in [
        selected,
        key(&alternate, "Absent"),
        CandidateKey {
            root: "Other".into(),
            ..key(&alternate, "B")
        },
    ] {
        assert!(Selected::admit(&path, &wrong, &cancel).is_err());
    }
    let retry = Selected::admit(&path, &key(&alternate, "B"), &cancel)?;
    cancel.cancel();
    assert!(retry.stage(&stages, &cancel).is_err());
    assert_eq!(names(stages.path())?, prior);
    assert_eq!(fs::read(retained.directory.path().join(WORLD))?, b"spring");
    assert_eq!(fs::read(&renamed)?, bytes);
    assert_eq!(fs::read(&path)?, alternate);
    Ok(())
}

#[cfg(unix)]
#[test]
fn file_size_failure_discards_partial_tree_and_preserves_prior_stage() -> Result<()> {
    // Restrict only a fresh child of this test, never the shared test harness.
    const CHILD: &str = "BLOCK_PRIVATE_STAGE_FSIZE_CHILD";
    if std::env::var_os(CHILD).is_none() {
        let test = std::thread::current();
        let output = std::process::Command::new("/bin/sh")
            .args(["-c", r#"trap '' XFSZ && ulimit -f 8 && exec "$@""#, "sh"])
            .arg(std::env::current_exe()?)
            .args(["--exact", test.name().context("missing test name")?])
            .env(CHILD, "1")
            .output()?;
        let stdout = String::from_utf8_lossy(&output.stdout);
        let summary = stdout.lines().rfind(|line| !line.is_empty());
        anyhow::ensure!(
            output.status.success()
                && stdout.lines().any(|line| line == "running 1 test")
                && summary.is_some_and(|line| {
                    line.starts_with("test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured;")
                }),
            "file size child did not pass exactly one test ({}):\n{stdout}\n{}",
            output.status,
            String::from_utf8_lossy(&output.stderr)
        );
        return Ok(());
    }
    let input = tempfile::tempdir()?;
    let path = input.path().join("small-compressed.zip");
    offer(&path, &[b'g'; 32 * 1024])?;
    let bytes = fs::read(&path)?;
    let stages = tempfile::tempdir()?;
    let cancel = CancellationToken::new();
    let prior = Selected::admit(&path, &key(&bytes, "C"), &cancel)?.stage(&stages, &cancel)?;
    let before = names(stages.path())?;
    let failed = Selected::admit(&path, &key(&bytes, "B"), &cancel)?
        .stage(&stages, &cancel)
        .err()
        .context("file size limit did not stop stage")?;
    assert_eq!(
        failed.downcast::<io::Error>()?.kind(),
        io::ErrorKind::FileTooLarge
    );
    assert_eq!(names(stages.path())?, before);
    assert_eq!(
        fs::read(prior.directory.path().join(WORLD))?,
        b"private world"
    );
    assert_eq!(fs::read(path)?, bytes);
    Ok(())
}
