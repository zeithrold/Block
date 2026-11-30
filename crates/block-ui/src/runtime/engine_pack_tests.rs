use std::{fs, time::Duration};

use anyhow::Context as _;
use block_launcher::{
    ProxyMode,
    catalog::{InstallStatus, PackStatus},
    modpack::{PackSelection, inspect_for_creation},
};

use super::{CancellationToken, Catalog, Message, PackInstallRequest, Preferences};

// manifest.json declares vanilla 1.20.1 and one required file (101, 202)
// by ID only. The only other entry is overrides/config/example.toml ("value").
const CURSEFORGE_ZIP: &[u8] = b"\
    \x50\x4b\x03\x04\x14\x00\x00\x00\x08\x00\x00\x00\x21\x00\xd5\xf3\x86\xfe\
    \x97\x00\x00\x00\xdf\x00\x00\x00\x0d\x00\x00\x00\x6d\x61\x6e\x69\x66\x65\
    \x73\x74\x2e\x6a\x73\x6f\x6e\x4d\x8d\xc1\x0a\xc2\x30\x10\x44\x7f\x45\xe6\
    \x1c\x42\x92\x63\xae\x7a\x11\x14\x3c\x88\x17\xe9\x21\x34\x5b\x88\xda\xa4\
    \x6e\x53\x41\x4a\xff\xdd\x86\x52\xe9\x6d\x96\xf7\x66\x76\x44\xeb\x62\x68\
    \xa8\xcf\xd7\x6f\x47\xb0\x68\x43\xa4\x9a\x5d\x93\xcf\xc9\x77\xae\x7e\x42\
    \xfc\x8d\x1b\x71\x1f\x52\x84\xd5\x02\xd1\xb5\xc5\xde\x0f\xdc\xd3\xee\xb2\
    \x78\x9f\x95\xc3\x48\x2d\x55\x69\xae\x63\xb0\xe3\x06\x6b\x69\x94\xd4\x85\
    \x27\x7f\x4a\xce\xcf\x00\xf6\x5e\x4d\x02\x4d\x78\x51\xc9\x23\x3a\x4e\x0f\
    \xaa\xf3\xf1\x30\xbf\x53\x7a\x21\xe5\x30\xca\x08\x30\xbd\x87\xc0\xe4\x61\
    \x33\x0f\x34\x55\x02\x69\x5e\xe7\xe0\x4b\x79\x93\xa7\x1f\x50\x4b\x03\x04\
    \x14\x00\x00\x00\x08\x00\x00\x00\x21\x00\x34\x58\x77\x1d\x07\x00\x00\x00\
    \x05\x00\x00\x00\x1d\x00\x00\x00\x6f\x76\x65\x72\x72\x69\x64\x65\x73\x2f\
    \x63\x6f\x6e\x66\x69\x67\x2f\x65\x78\x61\x6d\x70\x6c\x65\x2e\x74\x6f\x6d\
    \x6c\x2b\x4b\xcc\x29\x4d\x05\x00\x50\x4b\x01\x02\x14\x03\x14\x00\x00\x00\
    \x08\x00\x00\x00\x21\x00\xd5\xf3\x86\xfe\x97\x00\x00\x00\xdf\x00\x00\x00\
    \x0d\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x80\x01\x00\x00\x00\x00\
    \x6d\x61\x6e\x69\x66\x65\x73\x74\x2e\x6a\x73\x6f\x6e\x50\x4b\x01\x02\x14\
    \x03\x14\x00\x00\x00\x08\x00\x00\x00\x21\x00\x34\x58\x77\x1d\x07\x00\x00\
    \x00\x05\x00\x00\x00\x1d\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x80\
    \x01\xc2\x00\x00\x00\x6f\x76\x65\x72\x72\x69\x64\x65\x73\x2f\x63\x6f\x6e\
    \x66\x69\x67\x2f\x65\x78\x61\x6d\x70\x6c\x65\x2e\x74\x6f\x6d\x6c\x50\x4b\
    \x05\x06\x00\x00\x00\x00\x02\x00\x02\x00\x86\x00\x00\x00\x04\x01\x00\x00\
    \x00\x00";

#[test]
fn ordinary_zip_admission_preserves_recents_when_required_file_is_unavailable() -> anyhow::Result<()>
{
    const NAME: &str = "Curse Pack";
    const VERSION: &str = "1.20.1";
    const RECENTS: [&str; 3] = ["1.21.4", "1.20.6", "1.19.4"];
    const MISSING_FILE: &str = "pack files cannot be verified from their CurseForge IDs";

    let temporary = tempfile::tempdir()?;
    let source = temporary.path().join("curse.zip");
    let root = temporary.path().join("block");
    fs::write(&source, CURSEFORGE_ZIP)?;
    let inspection = inspect_for_creation(&source)?;

    let mut preferences = Preferences::default();
    // The missing-ID guard must return before any transfer, even with a cold cache.
    // A non-service loopback proxy keeps any regression away from remote hosts.
    preferences.downloads.proxy = ProxyMode::Http {
        url: "http://127.0.0.1:0".into(),
    };
    preferences.downloads.max_retries = 0;
    preferences.save(&root)?;
    for version in RECENTS.into_iter().rev() {
        Preferences::record_created_version(&root, version)?;
    }
    assert_eq!(Preferences::load(&root)?.recent_minecraft_versions, RECENTS);

    let (engine, runtime, mut receiver) = super::tests::fixture_engine(&root)?;
    let request = uuid::Uuid::new_v4();
    let instance_id = uuid::Uuid::new_v4().to_string();
    engine.install_pack(PackInstallRequest {
        request,
        instance_id: instance_id.clone(),
        instance_name: NAME.into(),
        source,
        inspection,
        selection: PackSelection::default(),
        defaults: preferences.game,
        cancel: CancellationToken::new(),
    });

    let (created, finished) = runtime.block_on(async {
        tokio::time::timeout(Duration::from_secs(5), async {
            let mut created = Vec::new();
            while let Some(message) = receiver.recv().await {
                match message {
                    Message::PackCreated {
                        request: got,
                        instance,
                        name,
                    } if got == request => created.push((instance, name)),
                    Message::PackFinished {
                        request: got,
                        result,
                    } if got == request => return Ok((created, result)),
                    _ => {}
                }
            }
            anyhow::bail!("engine closed before the ZIP import settled");
        })
        .await
    })
    .context("timed out waiting for the matching PackFinished")??;
    assert_eq!(created, [(instance_id.clone(), NAME.into())]);
    assert_eq!(finished, Err(MISSING_FILE.into()));

    let catalog = Catalog::open(&root)?.snapshot()?;
    assert_eq!(catalog.instances.len(), 1);
    let (instance, target) = catalog.selection(&instance_id)?;
    assert_eq!(instance.minecraft_version, VERSION);
    assert_eq!(instance.name, NAME);
    assert_eq!(
        instance.pack.as_ref().map(|pack| pack.status),
        Some(PackStatus::Pending)
    );
    assert_eq!(
        target.status,
        InstallStatus::Failed {
            message: MISSING_FILE.into(),
        }
    );
    let staged = instance.resource_directory.join(".block-pack");
    assert_eq!(fs::read(staged.join("overrides/config/example.toml"))?, b"value");
    let descriptor: serde_json::Value = serde_json::from_slice(&fs::read(staged.join("pack.json"))?)?;
    assert_eq!(
        descriptor.get("missing_files"),
        Some(&serde_json::json!([{
            "project_id": 101, "file_id": 202, "required": true, "selected": true
        }]))
    );
    assert_eq!(Preferences::load(&root)?.recent_minecraft_versions, RECENTS);
    Ok(())
}
