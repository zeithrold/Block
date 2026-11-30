use super::*;
use crate::{
    catalog::{InstanceConfiguration, PackStatus},
    modpack::{
        CandidateKey, CandidateTarget, PlainCandidate,
        batch::{
            GameSource,
            operation::{Selection, SourceOffer},
        },
    },
};

const WORLD: &str = "saves/Garden/level.dat";
const REOPEN: &str = "BLOCK_FENCE_REOPEN_OPERATION";

#[cfg(unix)]
mod write_failure;

struct Fixture {
    root: tempfile::TempDir,
    operation: OperationId,
    proposal: Instance,
}

fn ordinary(catalog: &Catalog, id: &str, directory: &Path) -> Result<Instance> {
    catalog.create_pack_instance(
        id.into(),
        "1.21.4".into(),
        directory.into(),
        None,
        InstanceConfiguration {
            name: "Garden".into(),
            ..Default::default()
        },
    )
}

impl Fixture {
    fn new() -> Result<Self> {
        let root = tempfile::tempdir()?;
        let catalog = Catalog::open(root.path())?;
        fs::create_dir(namespace(catalog.root()))?;
        let choice = Selection {
            candidate: PlainCandidate {
                key: CandidateKey {
                    archive_sha256: [7; 32],
                    root: String::new(),
                    document: "versions/Garden/Garden.json".into(),
                },
                version_id: "Garden".into(),
                target: CandidateTarget::Ready {
                    minecraft: "1.21.4".into(),
                    loader: None,
                },
            },
            name: "Garden".into(),
            source: GameSource::SharedRoot,
            explicit_target: None,
        };
        let pending = Confirmation::freeze(
            SourceOffer {
                locator: catalog.root().join("fixture.zip"),
                label: "Garden".into(),
            },
            vec![choice],
        )?;
        let operation = pending.header().operation;
        let id = pending
            .header()
            .items
            .first()
            .context("fixture lacks item")?
            .instance
            .to_string();
        confirm(&catalog, pending)?;
        let directory = crate::storage::acquire(catalog.root())?.library.join(&id);
        fs::create_dir_all(directory.join("saves/Garden"))?;
        fs::write(directory.join(WORLD), b"original world")?;
        fs::create_dir(directory.join(".block-pack"))?;
        fs::write(
            directory.join(".block-pack/pack.json"),
            br#"{
            "schema_version":1,"format":"plain","name":"Garden","version":null,
            "minecraft_version":"1.21.4","loader":null,"files":[],"missing_files":[],
            "content":{"format":"plain","root":""},"content_entries":[]
        }"#,
        )?;
        // This second disposable catalog supplies a valid Pending proposal and
        // positive control for ordinary adoption. It is NOT publication proof.
        let control = Catalog::open(catalog.root().join("control"))?;
        let proposal = ordinary(&control, &id, &directory)?;
        Ok(Self {
            root,
            operation,
            proposal,
        })
    }

    fn open(&self) -> Result<Catalog> {
        Catalog::open(self.root.path())
    }

    fn restart(&self, expected: Membership) -> Result<()> {
        let name = concat!(
            module_path!(),
            "::interrupted_before_first_insert_recovers_one_pending_member"
        );
        let (_, name) = name.split_once("::").context("missing test module")?;
        let output = std::process::Command::new(std::env::current_exe()?)
            .args(["--exact", name, "--nocapture"])
            .env(REOPEN, self.operation.0.to_string())
            .current_dir(self.root.path())
            .output()?;
        let stdout = String::from_utf8_lossy(&output.stdout);
        ensure!(
            output.status.success()
                && stdout.contains("1 passed;")
                && stdout
                    .lines()
                    .any(|line| line == format!("membership: {expected:?}")),
            "reopen did not yield {expected:?}: {output:?}"
        );
        Ok(())
    }
}

#[test]
fn interrupted_before_first_insert_recovers_one_pending_member() -> Result<()> {
    if let Some(operation) = std::env::var_os(REOPEN) {
        let catalog = Catalog::open(std::env::current_dir()?)?;
        let proposals = Catalog::open(catalog.root().join("control"))?.snapshot()?;
        let [proposal] = proposals.instances.as_slice() else {
            anyhow::bail!("missing fixture proposal")
        };
        let operation = OperationId(Uuid::parse_str(
            operation.to_str().context("invalid operation")?,
        )?);
        let outcome = resume(&catalog, operation, proposal)?;
        println!("membership: {outcome:?}");
        return Ok(());
    }
    let f = Fixture::new()?;
    assert!(f.open()?.snapshot()?.instances.is_empty());
    for expected in [Membership::FirstInsert, Membership::Present] {
        f.restart(expected)?;
        let state = f.open()?.snapshot()?;
        let [member] = state.instances.as_slice() else {
            anyhow::bail!("expected exactly one member")
        };
        assert_eq!(member.id, f.proposal.id);
        assert_eq!(
            member.pack.as_ref().context("missing attachment")?.status,
            PackStatus::Pending
        );
        assert_eq!(
            fs::read(member.game_directory.join(WORLD))?,
            b"original world"
        );
    }
    Ok(())
}

#[test]
fn operation_reopens_only_current_version_without_rewriting() -> Result<()> {
    let f = Fixture::new()?;
    let catalog = f.open()?;
    let namespace = namespace(catalog.root());
    let record = namespace.join(format!("{}.json", f.operation.0));
    let config = catalog.root().join(crate::config::FILE);
    let config_bytes = b"# disposable catalog; a rewrite would strip this comment\n";
    let source = catalog.root().join("fixture.zip");
    let source_bytes = b"disposable source bytes";
    fs::write(&config, config_bytes)?;
    fs::write(&source, source_bytes)?;

    let current = fs::read_to_string(&record)?;
    let header = Header::reopen(&namespace, f.operation)?;
    let [item] = header.items.as_slice() else {
        anyhow::bail!("expected exactly one confirmed item");
    };
    assert_eq!(header.operation, f.operation);
    assert_eq!(item.instance.to_string(), f.proposal.id);
    assert_eq!(header.offer.locator, source);
    assert_eq!(fs::read(&record)?, current.as_bytes());

    let unsupported = current.replacen(r#""version":1,"#, r#""version":2,"#, 1);
    assert_ne!(unsupported, current);
    fs::write(&record, &unsupported)?;
    assert_eq!(
        resume(&catalog, f.operation, &f.proposal)
            .unwrap_err()
            .to_string(),
        "unsupported confirmation version"
    );
    assert_eq!(fs::read(&record)?, unsupported.as_bytes());
    assert_eq!(fs::read(&config)?, config_bytes);
    assert_eq!(fs::read(&source)?, source_bytes);
    Ok(())
}

#[test]
fn reopen_after_insert_adopts_player_edits_without_resetting_them() -> Result<()> {
    let f = Fixture::new()?;
    commit_membership(&f.open()?, f.operation, &f.proposal)?;
    let catalog = f.open()?;
    let mut settings = InstanceConfiguration::from(&f.proposal);
    settings.name = "Played Garden".into();
    catalog.save_instance(&f.proposal.id, settings)?;
    let world = f.proposal.game_directory.join(WORLD);
    fs::write(&world, b"played world")?;
    f.restart(Membership::Present)?;
    assert_eq!(
        f.open()?.snapshot()?.selection(&f.proposal.id)?.0.name,
        "Played Garden"
    );
    assert_eq!(fs::read(world)?, b"played world");
    Ok(())
}

#[test]
fn deletion_before_permission_consumption_survives_two_reopens() -> Result<()> {
    let f = Fixture::new()?;
    commit_membership(&f.open()?, f.operation, &f.proposal)?;
    let world = f.proposal.game_directory.join(WORLD);
    fs::write(&world, b"played world")?;
    f.open()?.delete_instance(&f.proposal.id)?;
    for _ in 0..2 {
        let catalog = f.open()?;
        f.restart(Membership::Retired)?;
        assert_eq!(
            ordinary(&catalog, &f.proposal.id, &f.proposal.resource_directory)
                .unwrap_err()
                .to_string(),
            "reserved item ID"
        );
        assert!(f.open()?.snapshot()?.instances.is_empty());
        assert_eq!(fs::read(&world)?, b"played world");
    }
    Ok(())
}
