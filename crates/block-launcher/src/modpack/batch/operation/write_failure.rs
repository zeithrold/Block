use super::*;
use std::{env, fs, io, process::Command};

#[test]
fn failed_confirmation_write_preserves_raw_errno_without_publishing() -> Result<()> {
    const CHILD: &str = "BLOCK_CONFIRMATION_WRITE_FAILURE_CHILD";
    const PRIOR: &str = "prior";
    const SENTINEL: &[u8] = b"existing unrelated record";

    if env::var_os(CHILD).is_some() {
        let namespace = env::current_dir()?;
        assert_eq!(fs::read(namespace.join(PRIOR))?, SENTINEL);
        let pending = Confirmation::freeze(
            SourceOffer {
                locator: namespace.join("garden.zip"),
                label: "Garden".into(),
            },
            vec![Selection {
                candidate: PlainCandidate {
                    key: CandidateKey {
                        archive_sha256: [7; 32],
                        root: String::new(),
                        document: "versions/Garden/Garden.json".into(),
                    },
                    version_id: "Garden".into(),
                    target: CandidateTarget::Ready {
                        minecraft: "1.20.1".into(),
                        loader: None,
                    },
                },
                name: "My game".into(),
                source: GameSource::SharedRoot,
                explicit_target: None,
            }],
        )?;
        let header = pending.header().operation.path(&namespace);

        // Take EFBIG from a direct write of the same bytes, not a fixed errno number.
        let mut control = tempfile::NamedTempFile::new_in(&namespace)?;
        let direct = control
            .as_file_mut()
            .write_all(&pending.encoded)
            .unwrap_err();
        assert_eq!(direct.kind(), io::ErrorKind::FileTooLarge);
        let errno = direct.raw_os_error().context("direct write lost errno")?;
        assert_eq!(control.as_file().metadata()?.len(), 0);
        control.close()?;

        let error = pending.publish(&namespace).unwrap_err();
        assert!(!header.try_exists()?);
        let entries = fs::read_dir(&namespace)?
            .map(|entry| entry.map(|entry| entry.file_name()))
            .collect::<io::Result<Vec<_>>>()?;
        assert_eq!(entries, [PRIOR]);
        assert_eq!(fs::read(namespace.join(PRIOR))?, SENTINEL);
        let actual = error
            .chain()
            .filter_map(|cause| cause.downcast_ref::<io::Error>())
            .find_map(io::Error::raw_os_error);
        assert_eq!(actual, Some(errno), "publication lost raw write errno");
        return Ok(());
    }

    let namespace = tempfile::tempdir()?;
    fs::write(namespace.path().join(PRIOR), SENTINEL)?;
    let test = std::thread::current();
    let output = Command::new("/bin/sh")
        .args([
            "-c",
            r#"trap '' XFSZ && ulimit -f 0 || exit 2; exec "$@""#,
            "sh",
        ])
        .arg(env::current_exe()?)
        .args(["--exact", test.name().context("missing test name")?])
        .arg("--test-threads=1")
        .current_dir(namespace.path())
        .env(CHILD, "1")
        .output()?;
    let stdout = String::from_utf8_lossy(&output.stdout);
    ensure!(
        output.status.success()
            && stdout.lines().any(|line| line == "running 1 test")
            && stdout.lines().any(|line| {
                line.starts_with("test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured;")
            }),
        "limited confirmation test failed ({}):\n{stdout}\n{}",
        output.status,
        String::from_utf8_lossy(&output.stderr)
    );
    Ok(())
}
