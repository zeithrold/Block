use super::*;
use std::{env, process::Command};

#[test]
fn failed_config_write_preserves_first_insert_but_revokes_before_delete() -> Result<()> {
    const CHILD: &str = "BLOCK_FENCE_WRITE_FAILURE_OPERATION";
    if let Some(operation) = env::var_os(CHILD) {
        let catalog = Catalog::open(env::current_dir()?)?;
        let control = Catalog::open(catalog.root().join("control"))?.snapshot()?;
        let [proposal] = control.instances.as_slice() else {
            anyhow::bail!("missing fixture proposal")
        };
        let operation = OperationId(Uuid::parse_str(
            operation.to_str().context("invalid operation")?,
        )?);
        let error = if catalog.snapshot()?.instances.is_empty() {
            resume(&catalog, operation, proposal).unwrap_err()
        } else {
            catalog.delete_instance(&proposal.id).unwrap_err()
        };
        assert_eq!(
            error
                .downcast_ref::<std::io::Error>()
                .map(std::io::Error::kind),
            Some(ErrorKind::FileTooLarge)
        );
        return Ok(());
    }

    let f = Fixture::new()?;
    let catalog = f.open()?;
    let limited = || -> Result<()> {
        let test = std::thread::current();
        let output = Command::new("/bin/sh")
            .args([
                "-c",
                r#"trap '' XFSZ; ulimit -f 0 || exit 2; exec "$@""#,
                "sh",
            ])
            .arg(env::current_exe()?)
            .args(["--exact", test.name().context("missing test name")?])
            .current_dir(catalog.root())
            .env(CHILD, f.operation.0.to_string())
            .output()?;
        ensure!(
            output.status.success()
                && String::from_utf8_lossy(&output.stdout).contains("1 passed;"),
            "limited test failed: {output:?}"
        );
        Ok(())
    };

    limited()?;
    assert!(f.open()?.snapshot()?.instances.is_empty());
    assert_eq!(
        commit_membership(&catalog, f.operation, &f.proposal)?,
        Membership::FirstInsert
    );
    let document = catalog.root().join(crate::config::FILE);
    let before = fs::read(&document)?;
    limited()?;
    assert_eq!(fs::read(document)?, before);
    assert!(
        !slot(catalog.root(), Uuid::parse_str(&f.proposal.id)?)
            .join("first")
            .try_exists()?
    );
    assert_eq!(
        resume(&f.open()?, f.operation, &f.proposal)?,
        Membership::Present
    );
    f.open()?.delete_instance(&f.proposal.id)?;
    assert_eq!(
        resume(&f.open()?, f.operation, &f.proposal)?,
        Membership::Retired
    );
    assert_eq!(
        fs::read(f.proposal.game_directory.join(WORLD))?,
        b"original world"
    );
    Ok(())
}
