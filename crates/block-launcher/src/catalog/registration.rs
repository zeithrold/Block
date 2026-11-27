//! Direct registration reads source metadata and commits only catalog metadata.
use super::{
    Catalog, InstallStatus, Instance, InstanceConfiguration, InstanceOwnership, LaunchTarget,
    LoaderKind, TargetSource, normalize_directory, validate_version_id,
};
use crate::game_import::{GameCandidate, LoaderKind as DetectedLoaderKind, LocalVersion};
use anyhow::{Context as _, ensure};

impl Catalog {
    /// Register an existing source without copying, installing or creating source directories.
    /// # Errors
    /// Rejects unsupported candidates, invalid metadata and policy/path mismatches.
    pub fn register_existing(
        &self,
        candidate: &GameCandidate,
        mut configuration: InstanceConfiguration,
    ) -> anyhow::Result<Instance> {
        if let Some(LocalVersion::Invalid { error, .. }) = &candidate.version_id {
            return Err(error.clone().into());
        }
        ensure!(
            candidate.importable,
            "candidate is not importable: {}",
            candidate
                .unsupported_reason
                .as_deref()
                .unwrap_or("unresolved installation")
        );
        let version = candidate
            .version_id
            .as_ref()
            .context("candidate has no concrete version ID")?;
        let version_id: &str = version;
        validate_version_id(version_id)?;
        let resource_directory = candidate
            .resource_directory
            .canonicalize()
            .context("Source root is unavailable; rescan required")?;
        ensure!(
            resource_directory.is_dir(),
            "resource directory is not a directory"
        );
        let offered = normalize_directory(&candidate.data_directory(configuration.data_policy)?)?;
        configuration.game_directory = normalize_directory(&configuration.game_directory)?;
        ensure!(
            configuration.game_directory == offered,
            "data policy and game directory do not match the offered candidate choice"
        );
        let detected = candidate
            .loader
            .as_ref()
            .context("candidate loader is unresolved")?;
        let kind = match detected.kind {
            DetectedLoaderKind::Vanilla => LoaderKind::Vanilla,
            DetectedLoaderKind::Fabric => LoaderKind::Fabric,
            DetectedLoaderKind::Quilt => LoaderKind::Quilt,
            DetectedLoaderKind::Forge => LoaderKind::Forge,
            DetectedLoaderKind::NeoForge => LoaderKind::NeoForge,
        };
        let id = detected.version.as_ref().map_or_else(
            || kind.name().to_lowercase(),
            |version| format!("{}-{version}", kind.name().to_lowercase()),
        );
        let targets = vec![LaunchTarget {
            id,
            kind,
            loader_version: detected.version.clone(),
            source: TargetSource::Existing {
                version_id: version_id.to_owned(),
            },
            status: InstallStatus::Pending,
            optifine: None,
            optifine_mod: None,
        }];
        let instance = Instance {
            id: uuid::Uuid::new_v4().to_string(),
            minecraft_version: candidate
                .minecraft_version
                .clone()
                .context("candidate Minecraft version is unresolved")?,
            resource_directory,
            ownership: InstanceOwnership::Registered,
            targets,
            compatibility: super::default_compatibility(),
            pack: None,
            name: configuration.name,
            target_id: configuration.target_id,
            runtime: configuration.runtime,
            memory_mib: configuration.memory_mib,
            jvm_args: configuration.jvm_args,
            game_args: configuration.game_args,
            default_account: configuration.default_account,
            appearance: configuration.appearance,
            server: configuration.server,
            width: configuration.width,
            height: configuration.height,
            fullscreen: configuration.fullscreen,
            data_policy: configuration.data_policy,
            game_directory: configuration.game_directory,
        };
        instance.validate()?;
        self.transaction(true, |state| {
            ensure!(
                normalize_directory(&instance.resource_directory)? == instance.resource_directory
                    && normalize_directory(&instance.game_directory)? == instance.game_directory,
                "candidate directory changed before registration"
            );
            candidate
                .verify_review(&instance.resource_directory, version)
                .map_err(|e| {
                    let message = format!("Rescan required for {version_id}: {e}");
                    anyhow::Error::new(e).context(message)
                })?;
            state.instances.push(instance.clone());
            Ok(instance)
        })
    }
}
