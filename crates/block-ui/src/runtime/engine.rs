#![expect(
    clippy::redundant_pub_crate,
    reason = "Engine types are exposed only within this private UI module."
)]
use std::{
    collections::{HashMap, HashSet},
    fs::File,
    path::{Path, PathBuf},
    sync::{Arc, Mutex},
    time::{Duration, SystemTime},
};

use anyhow::{Context as _, ensure};
use block_auth::{
    Account, AccountProvider, AccountRef, AuthenticatedSession, MicrosoftAuth,
    PreparedMicrosoftSignIn,
};
use block_launcher::manifest::{
    decode,
    model::{VersionEntry, VersionIndex},
};
use block_launcher::{
    CancellationToken, Store,
    avatars::{ImageCache, ImageFetch, SkinImage},
    catalog::{
        Catalog, DataPolicy, InstanceAppearance, InstanceConfiguration, LoaderKind, Snapshot,
    },
    command::JavaCommand,
    crash::{CrashReport, ExitOutcome},
    executor::{ExecutionEvent, Executor},
    library::Library,
    modpack::{
        FreshInspection, PackInspection, PackSelection, batch::Plans, inspect_fresh_cancellable,
    },
    plan::compile,
    recipe::LaunchRecipe,
    resolver::{ResolveContext, resolve},
    session::{GameSession, SessionProvider},
    session_host::{self, RunRecord, RunState},
};
use tokio::sync::mpsc::{Receiver, Sender, channel};

use super::{appearance::Preferences, global_config, settings::GameDefaults};

#[derive(Clone, Debug)]
pub(super) struct InstanceDraftValues {
    pub name: String,
    pub defaults: GameDefaults,
    pub appearance: InstanceAppearance,
    pub target_id: Option<String>,
    pub server: block_launcher::catalog::ServerPreferences,
    pub data_policy: DataPolicy,
    pub game_directory: PathBuf,
    pub game_args: Vec<String>,
    pub default_account: Option<String>,
}

#[derive(Debug)]
pub(super) enum PackReview {
    Ordinary(Box<PackInspection>, PackSelection),
    Versions(Plans),
}

#[derive(Debug)]
pub(super) struct PackInstallRequest {
    pub request: uuid::Uuid,
    pub instance_id: String,
    pub instance_name: String,
    pub source: PathBuf,
    pub inspection: PackInspection,
    pub selection: PackSelection,
    pub defaults: GameDefaults,
    pub cancel: CancellationToken,
}

impl InstanceDraftValues {
    fn configuration(self) -> anyhow::Result<InstanceConfiguration> {
        self.defaults.validate()?;
        Ok(InstanceConfiguration {
            name: self.name.trim().to_owned(),
            runtime: if self.defaults.java.trim().is_empty() {
                block_launcher::recipe::RuntimeSelection::Managed
            } else {
                block_launcher::recipe::RuntimeSelection::Local {
                    java: PathBuf::from(self.defaults.java.trim()),
                }
            },
            memory_mib: self.defaults.memory_mib,
            jvm_args: super::parse_arguments(&self.defaults.jvm_arguments)?,
            game_args: self.game_args,
            default_account: self.default_account,
            width: self.defaults.width,
            height: self.defaults.height,
            fullscreen: self.defaults.fullscreen,
            data_policy: self.data_policy,
            game_directory: self.game_directory,
            appearance: self.appearance,
            server: self.server,
            target_id: self.target_id.unwrap_or_else(|| "vanilla".into()),
        })
    }
}

// Browser URLs contain transient authorization state and deliberately have no Debug representation.
#[expect(
    clippy::redundant_pub_crate,
    reason = "This private module exposes items only to its parent view."
)]
pub(crate) enum Message {
    Providers(Result<Vec<block_auth::AuthlibProvider>, String>),
    ProviderSaved(String),
    ProviderDetected(
        Box<block_auth::AuthlibProvider>,
        Option<block_launcher::avatars::ProviderIcon>,
    ),
    ForOperation {
        operation: u64,
        message: Box<Self>,
    },
    ForPack {
        request: uuid::Uuid,
        message: Box<Self>,
    },
    Versions(Result<Vec<VersionEntry>, String>),
    LoaderVersions {
        request: uuid::Uuid,
        result: Result<Vec<block_launcher::install::fabric::LoaderVersion>, String>,
    },
    GameDiscovery {
        request: uuid::Uuid,
        report: block_launcher::game_import::DiscoveryReport,
    },
    GameImported {
        request: uuid::Uuid,
        candidate: String,
        result: Result<String, String>,
    },
    GameImportFinished {
        request: uuid::Uuid,
    },
    PackInspected {
        request: uuid::Uuid,
        source: PathBuf,
        result: Result<PackReview, String>,
    },
    PackCreated {
        request: uuid::Uuid,
        instance: String,
        name: String,
    },
    PackFinished {
        request: uuid::Uuid,
        result: Result<(), String>,
    },
    Catalog(Result<Snapshot, String>),
    Accounts(Result<Vec<Account>, String>),
    AccountImages(Vec<(String, SkinImage)>),
    ProviderImages(Vec<(String, block_launcher::avatars::ProviderIcon)>),
    AuthlibCharacters(Vec<block_auth::AuthlibProfile>),
    AuthPrepared(Account, Option<SkinImage>),
    SignedIn(Account),
    DeviceCode {
        user_code: String,
        verification_uri: String,
        expires_at: std::time::Instant,
    },
    AuthStage(block_auth::SignInStage),
    ConnectionTest(super::connection_test::Request, Result<u16, String>),
    Browser(String),
    Created {
        instance: String,
    },
    Recipe(Result<LaunchRecipe, String>),
    Status(super::i18n::UiText),
    Downloads(Arc<Mutex<super::tasks::DownloadTracker>>),
    Log(String),
    Command(String),
    Session(Box<RunRecord>),
    SessionAccepted {
        operation: Option<u64>,
        record: Box<RunRecord>,
    },
    Crash {
        report: Box<CrashReport>,
        directory: PathBuf,
        guard: File,
    },
    Finished(Result<super::i18n::UiText, String>),
}

/// A task captures its identity when it starts. Late results cannot adopt the
/// identity of a later task that happens to use the same channel.
#[derive(Clone, Copy, Debug)]
enum EventScope {
    Operation(u64),
    Pack(uuid::Uuid),
}

#[derive(Clone, Debug)]
struct EventSender {
    sender: Sender<Message>,
    scope: Option<EventScope>,
    cancel: CancellationToken,
}

impl From<Sender<Message>> for EventSender {
    fn from(sender: Sender<Message>) -> Self {
        Self {
            sender,
            scope: None,
            cancel: CancellationToken::new(),
        }
    }
}

impl EventSender {
    fn wrap(&self, message: Message) -> Message {
        // Detached sessions and crash presentation have their own run identity.
        if matches!(
            message,
            Message::Session(_) | Message::SessionAccepted { .. } | Message::Crash { .. }
        ) {
            return message;
        }
        match self.scope {
            Some(EventScope::Operation(operation)) => Message::ForOperation {
                operation,
                message: Box::new(message),
            },
            Some(EventScope::Pack(request)) => Message::ForPack {
                request,
                message: Box::new(message),
            },
            None => message,
        }
    }

    async fn send(
        &self,
        message: Message,
    ) -> Result<(), Box<tokio::sync::mpsc::error::SendError<Message>>> {
        self.sender.send(self.wrap(message)).await.map_err(Box::new)
    }

    fn try_send(
        &self,
        message: Message,
    ) -> Result<(), Box<tokio::sync::mpsc::error::TrySendError<Message>>> {
        self.sender.try_send(self.wrap(message)).map_err(Box::new)
    }

    fn is_closed(&self) -> bool {
        self.sender.is_closed()
    }

    fn unscoped(&self) -> Self {
        Self {
            sender: self.sender.clone(),
            scope: None,
            cancel: CancellationToken::new(),
        }
    }

    fn for_pack(&self, request: uuid::Uuid) -> Self {
        Self {
            sender: self.sender.clone(),
            scope: Some(EventScope::Pack(request)),
            cancel: CancellationToken::new(),
        }
    }

    fn operation(&self) -> Option<u64> {
        match self.scope {
            Some(EventScope::Operation(operation)) => Some(operation),
            Some(EventScope::Pack(_)) | None => None,
        }
    }
}

#[derive(Debug, Clone)]
#[expect(
    clippy::redundant_pub_crate,
    reason = "This private module exposes items only to its parent view."
)]
pub(crate) struct Engine {
    runtime: Arc<tokio::runtime::Runtime>,
    sender: EventSender,
    pub root: PathBuf,
    prepared_sign_in: MicrosoftSignInSlot,
    pending_authlib: Arc<Mutex<Option<PendingAuthlib>>>,
    prepared_authlib: AuthlibSignInSlot,
}

type PendingAuthlib = (CancellationToken, Arc<block_auth::PendingAuthlibSignIn>);
type MicrosoftSignInSlot = Arc<Mutex<Option<(CancellationToken, PreparedMicrosoftSignIn)>>>;
type AuthlibSignInSlot = Arc<Mutex<Option<(CancellationToken, block_auth::PreparedAuthlibSignIn)>>>;

#[path = "provider_setup.rs"]
mod provider_setup;

impl Engine {
    pub(super) fn default_root() -> anyhow::Result<PathBuf> {
        std::env::var_os("BLOCK_DATA_DIR").map_or_else(
            || {
                directories::BaseDirs::new()
                    .map(|dirs| {
                        dirs.data_dir()
                            .join(super::setup_storage::global_application_directory())
                    })
                    .context("cannot determine the data directory")
            },
            |path| Ok(PathBuf::from(path)),
        )
    }

    pub(super) fn with_root(root: PathBuf) -> anyhow::Result<(Self, Receiver<Message>)> {
        block_launcher::storage::recover(&root)?;
        let runtime = Arc::new(
            tokio::runtime::Builder::new_multi_thread()
                .worker_threads(2)
                .enable_all()
                .build()?,
        );
        let (sender, receiver) = channel(256);
        let engine = Self {
            runtime,
            sender: sender.into(),
            root,
            prepared_sign_in: Default::default(),
            pending_authlib: Default::default(),
            prepared_authlib: Default::default(),
        };
        engine.watch_sessions();
        Ok((engine, receiver))
    }

    pub(super) fn begin_operation(&mut self, operation: u64, cancel: CancellationToken) {
        self.sender.scope = Some(EventScope::Operation(operation));
        self.sender.cancel = cancel;
    }

    fn watch_sessions(&self) {
        let root = self.root.clone();
        let sender = self.sender.unscoped();
        self.runtime.spawn(observe_sessions(root, sender));
    }

    pub(super) fn load_catalog(&self) {
        let root = self.root.clone();
        let sender = self.sender.unscoped();
        self.runtime.spawn(async move {
            let providers = load_providers(&root).map_err(|error| format!("{error:#}"));
            let _ = sender.send(Message::Providers(providers)).await;
            send_catalog(&root, &sender).await;
            let accounts = tokio::task::spawn_blocking(move || load_accounts(&root)).await;
            let result = match accounts {
                Ok(result) => result,
                Err(error) => Err(error.into()),
            };
            let _ = sender
                .send(Message::Accounts(
                    result.map_err(|error| format!("{error:#}")),
                ))
                .await;
        });
    }

    /// Discover existing game directories from only the roots selected by the UI.
    pub(super) fn discover_games(
        &self,
        request: uuid::Uuid,
        roots: block_launcher::game_import::DiscoveryRoots,
    ) {
        let sender = self.sender.unscoped();
        self.runtime.spawn(async move {
            let report =
                tokio::task::spawn_blocking(move || block_launcher::game_import::discover(&roots))
                    .await
                    .unwrap_or_default();
            let _ = sender
                .send(Message::GameDiscovery { request, report })
                .await;
        });
    }

    pub(super) fn inspect_pack(
        &self,
        request: uuid::Uuid,
        source: PathBuf,
        instance: Option<String>,
        cancel: CancellationToken,
    ) {
        let root = self.root.clone();
        let sender = self.sender.unscoped();
        self.runtime.spawn(async move {
            let selected = source.clone();
            let result = tokio::task::spawn_blocking(move || {
                ensure!(!cancel.is_cancelled(), "pack import cancelled");
                let Some(instance) = instance else {
                    return Ok(match inspect_fresh_cancellable(&selected, &cancel)? {
                        FreshInspection::Ordinary(pack) => {
                            PackReview::Ordinary(pack, PackSelection::default())
                        }
                        FreshInspection::Versions(plans) => PackReview::Versions(plans),
                    });
                };
                let library = Library::new(root, Arc::new(|_| {}), Arc::new(|_| {}))?;
                let (pack, selection) =
                    library.inspect_pack_cancellable(&selected, Some(&instance), &cancel)?;
                Ok::<_, anyhow::Error>(PackReview::Ordinary(Box::new(pack), selection))
            })
            .await
            .map_err(|error| format!("Pack inspection failed: {error}"))
            .and_then(|result| result.map_err(|error| format!("{error:#}")));
            let _ = sender
                .send(Message::PackInspected {
                    request,
                    source,
                    result,
                })
                .await;
        });
    }

    pub(super) fn install_pack(&self, job: PackInstallRequest) {
        let PackInstallRequest {
            request,
            instance_id,
            instance_name,
            source,
            inspection,
            selection,
            defaults,
            cancel,
        } = job;
        let root = self.root.clone();
        let sender = self.sender.unscoped();
        let events = sender.for_pack(request);
        self.runtime.spawn(async move {
            let result = async {
                let library = library(root.clone(), &events).await?;
                let snapshot = library.catalog().snapshot()?;
                let existing = snapshot
                    .instances
                    .iter()
                    .find(|item| item.id == instance_id);
                let instance = if let Some(existing) = existing {
                    ensure!(existing.pack.is_some(), "instance has no pack");
                    existing.clone()
                } else {
                    let config = InstanceDraftValues {
                        name: instance_name,
                        defaults,
                        appearance: InstanceAppearance::default(),
                        target_id: None,
                        server: block_launcher::catalog::ServerPreferences::default(),
                        data_policy: DataPolicy::Isolated,
                        game_directory: PathBuf::new(),
                        game_args: Vec::new(),
                        default_account: None,
                    }
                    .configuration()?;
                    let worker = library.clone();
                    let worker_source = source.clone();
                    let worker_id = instance_id.clone();
                    let worker_cancel = cancel.clone();
                    tokio::task::spawn_blocking(move || {
                        worker.create_pack(
                            &worker_id,
                            &worker_source,
                            &inspection,
                            &selection,
                            config,
                            &worker_cancel,
                        )
                    })
                    .await??
                };
                let _ = sender
                    .send(Message::PackCreated {
                        request,
                        instance: instance.id.clone(),
                        name: instance.name,
                    })
                    .await;
                send_catalog(&root, &sender).await;
                library.install_pack(&instance.id, &source, &cancel).await
            }
            .await;
            send_catalog(&root, &sender).await;
            let _ = sender
                .send(Message::PackFinished {
                    request,
                    result: result.map_err(|error| format!("{error:#}")),
                })
                .await;
        });
    }

    /// Register selected games independently without changing their files.
    pub(super) fn import_games(
        &self,
        request: uuid::Uuid,
        selections: Vec<block_launcher::game_import::ImportSelection>,
        defaults: GameDefaults,
        cancel: CancellationToken,
    ) {
        let root = self.root.clone();
        let sender = self.sender.unscoped();
        self.runtime.spawn(async move {
            for selection in selections {
                if cancel.is_cancelled() {
                    break;
                }
                let candidate = selection.candidate.id.clone();
                let task_root = root.clone();
                let task_defaults = defaults.clone();
                let task_cancel = cancel.clone();
                let result = tokio::task::spawn_blocking(move || {
                    register_selection(&task_root, selection, task_defaults, &task_cancel)
                })
                .await
                .map_err(|error| format!("Import task failed: {error}"))
                .and_then(|result| {
                    result
                        .map(|instance| instance.id)
                        .map_err(|error| format!("{error:#}"))
                });
                let saved = result.is_ok();
                let _ = sender
                    .send(Message::GameImported {
                        request,
                        candidate,
                        result,
                    })
                    .await;
                if saved {
                    send_catalog(&root, &sender).await;
                }
            }
            let _ = sender.send(Message::GameImportFinished { request }).await;
        });
    }

    /// Save a newly configured game without starting any installation or network work.
    #[expect(
        clippy::too_many_arguments,
        reason = "The setup-game commit passes explicit instance creation and component boundaries."
    )]
    pub(super) fn save_setup_game(
        &self,
        name: String,
        version: String,
        directory: Option<PathBuf>,
        loader: Option<(LoaderKind, String)>,
        optifine: Option<block_launcher::install::optifine::OptiFineJar>,
        mut values: InstanceDraftValues,
        cancel: CancellationToken,
    ) {
        let root = self.root.clone();
        let sender = self.sender.clone();
        self.runtime.spawn(async move {
            let save_root = root.clone();
            let result = tokio::task::spawn_blocking(move || {
                ensure!(
                    !cancel.is_cancelled(),
                    "Cancelled before the game was saved."
                );
                let _storage = block_launcher::storage::acquire(&save_root)?;
                values.name = name.clone();
                let mut configuration = values.configuration()?;
                if let Some((kind, version)) = &loader {
                    configuration.target_id = format!("{}-{version}", kind.name().to_lowercase());
                }
                let catalog = Catalog::open(save_root)?;
                catalog.create_instance_with_components(
                    version,
                    directory,
                    loader,
                    optifine,
                    configuration,
                )
            })
            .await
            .map_err(anyhow::Error::from)
            .and_then(|result| result);
            match result {
                Ok(instance) => {
                    let recent = Preferences::record_created_version(
                        &root,
                        &instance.minecraft_version,
                    )
                    .context(
                        "The game was saved, but its Minecraft version could not be remembered",
                    );
                    let _ = sender
                        .send(Message::Created {
                            instance: instance.id,
                        })
                        .await;
                    send_catalog(&root, &sender).await;
                    finish(&sender, recent.map(|()| msg!("completion.game_saved"))).await;
                }
                Err(error) => {
                    send_catalog(&root, &sender).await;
                    finish(&sender, Err(error)).await;
                }
            }
        });
    }

    /// Refresh real account avatars and provider icons without surfacing errors:
    /// every failure simply keeps the initials or monogram fallback.
    pub(super) fn load_images(&self) {
        let root = self.root.clone();
        let sender = self.sender.unscoped();
        self.runtime.spawn(async move {
            let cancel = CancellationToken::new();
            if let Ok(images) = account_images(&root, &cancel).await {
                let _ = sender.send(Message::AccountImages(images)).await;
            }
            if let Ok(icons) = provider_images(&root, &cancel).await {
                let _ = sender.send(Message::ProviderImages(icons)).await;
            }
        });
    }

    pub(super) fn test_connection(&self, request: super::connection_test::Request) {
        let root = self.root.clone();
        let sender = self.sender.unscoped();
        self.runtime.spawn(async move {
            let result = async {
                let storage = block_launcher::storage::acquire(&root)?;
                let store = Store::with_options(
                    storage.cache.clone(),
                    false,
                    Arc::new(|_| {}),
                    request.options.clone(),
                )?;
                store
                    .probe_connection(super::connection_test::ENDPOINT)
                    .await
            }
            .await
            .map_err(|error: anyhow::Error| format!("{error:#}"));
            let _ = sender.send(Message::ConnectionTest(request, result)).await;
        });
    }

    pub(super) fn load_versions(&self) {
        let root = self.root.clone();
        let sender = self.sender.unscoped();
        self.runtime.spawn(async move {
            let result = version_index(
                root,
                "https://piston-meta.mojang.com/mc/game/version_manifest_v2.json",
            )
            .await;
            let _ = sender
                .send(Message::Versions(
                    result.map_err(|error| format!("{error:#}")),
                ))
                .await;
        });
    }

    pub(super) async fn import_optifine(
        &self,
        path: PathBuf,
    ) -> anyhow::Result<block_launcher::install::optifine::OptiFineJar> {
        let root = self.root.clone();
        self.runtime
            .spawn_blocking(move || {
                let storage = block_launcher::storage::acquire(&root)?;
                let context = ResolveContext {
                    store: Store::new(storage.cache.clone(), false, Arc::new(|_| {}))?,
                    cancel: CancellationToken::new(),
                };
                block_launcher::install::optifine::import(&path, &context)
            })
            .await?
    }

    pub(super) fn loader_versions(
        &self,
        request: uuid::Uuid,
        kind: LoaderKind,
        minecraft: String,
        cancel: CancellationToken,
    ) {
        let root = self.root.clone();
        let sender = self.sender.unscoped();
        self.runtime.spawn(async move {
            let result = async {
                let options = Preferences::load(&root)?.downloads;
                let storage = block_launcher::storage::acquire(&root)?;
                let store =
                    Store::with_options(storage.cache.clone(), false, Arc::new(|_| {}), options)?;
                let context = ResolveContext { store, cancel };
                match kind {
                    LoaderKind::Forge => {
                        block_launcher::install::forge::versions(&minecraft, &context).await
                    }
                    LoaderKind::NeoForge => {
                        block_launcher::install::neoforge::versions(&minecraft, &context).await
                    }
                    _ => {
                        block_launcher::install::fabric::versions(&kind, &minecraft, &context).await
                    }
                }
            }
            .await
            .map_err(|error| format!("{error:#}"));
            let _ = sender
                .send(Message::LoaderVersions { request, result })
                .await;
        });
    }

    pub(super) async fn wizard_forge_catalog(
        &self,
        minecraft: String,
        cancel: CancellationToken,
    ) -> anyhow::Result<(
        Vec<block_launcher::install::fabric::LoaderVersion>,
        block_launcher::install::forge::Promotions,
    )> {
        use block_launcher::install::forge;
        let root = self.root.clone();
        self.runtime
            .spawn(async move {
                let options = Preferences::load(&root)?.downloads;
                let storage = block_launcher::storage::acquire(&root)?;
                let store =
                    Store::with_options(storage.cache.clone(), false, Arc::new(|_| {}), options)?;
                let context = ResolveContext { store, cancel };
                let builds = forge::versions(&minecraft, &context).await?;
                // Promotions are optional evidence; missing evidence does not delist builds.
                let promotions = forge::promotions(&minecraft, &builds, &context)
                    .await
                    .unwrap_or_default();
                Ok((builds, promotions))
            })
            .await?
    }

    #[expect(
        clippy::too_many_arguments,
        reason = "The draft commit passes explicit instance creation and installation boundaries."
    )]
    pub(super) fn create_instance_configured(
        &self,
        pending_account: Option<Account>,
        name: String,
        version: String,
        directory: Option<PathBuf>,
        loader: Option<(LoaderKind, String)>,
        optifine: Option<block_launcher::install::optifine::OptiFineJar>,
        defaults: GameDefaults,
        draft: Option<InstanceDraftValues>,
        cancel: CancellationToken,
    ) {
        let root = self.root.clone();
        let sender = self.sender.clone();
        let prepared_sign_in = self.prepared_sign_in.clone();
        let prepared_authlib = self.prepared_authlib.clone();
        self.runtime.spawn(async move {
            let result = async {
                // First-run saves the verified identity and the game as one
                // commit: the identity is only written here, together with the
                // catalog entry, and is rolled back if the game cannot be saved.
                let committed = match pending_account {
                    None => None,
                    Some(account) => {
                        ensure!(
                            !cancel.is_cancelled(),
                            "Cancelled before the account was saved."
                        );
                        let (accounts, existed) = persist_prepared_identity(
                            &root,
                            &account,
                            &prepared_sign_in,
                            &prepared_authlib,
                        )
                        .await?;
                        let _ = sender
                            .unscoped()
                            .send(Message::Accounts(Ok(accounts)))
                            .await;
                        Some((account, existed))
                    }
                };
                let created = async {
                    // General catalog creation is unaffected by an already
                    // cancelled install token; only the first-run identity
                    // commit treats cancellation as a failure to roll back.
                    if committed.is_some() {
                        ensure!(
                            !cancel.is_cancelled(),
                            "Cancelled before the game was created."
                        );
                    }
                    let configuration = draft
                        .unwrap_or_else(|| InstanceDraftValues {
                            name: name.clone(),
                            defaults,
                            appearance: InstanceAppearance::default(),
                            target_id: None,
                            server: block_launcher::catalog::ServerPreferences::default(),
                            data_policy: DataPolicy::Isolated,
                            game_directory: PathBuf::new(),
                            game_args: Vec::new(),
                            default_account: None,
                        })
                        .configuration()?;
                    let mut configuration = configuration;
                    if let Some((kind, version)) = &loader {
                        configuration.target_id =
                            format!("{}-{version}", kind.name().to_lowercase());
                    }
                    let catalog_root = root.clone();
                    let instance = tokio::task::spawn_blocking(move || {
                        let catalog = Catalog::open(catalog_root)?;
                        catalog.create_instance_with_components(
                            version,
                            directory,
                            loader,
                            optifine,
                            configuration,
                        )
                    })
                    .await??;
                    let _ = sender
                        .send(Message::Created {
                            instance: instance.id.clone(),
                        })
                        .await;
                    send_catalog(&root, &sender).await;
                    let library = library(root.clone(), &sender).await?;
                    library
                        .install(&instance.id, &instance.target_id, &cancel)
                        .await?;
                    Ok::<_, anyhow::Error>(instance.minecraft_version)
                }
                .await;
                match (created, committed) {
                    (Ok(version), _) => {
                        Preferences::record_created_version(&root, &version)
                            .context("The game was installed, but its Minecraft version could not be remembered")?;
                        Ok(msg!("completion.installation"))
                    }
                    (Err(error), Some((account, false))) => {
                        // The identity was saved for this commit only; remove its
                        // credential and metadata so a failed game save leaves
                        // neither half behind.
                        if let Err(rollback) = remove_persisted_account(&root, &account).await {
                            let _ = sender
                                .unscoped()
                                .send(Message::Accounts(Ok(
                                    load_accounts(&root).unwrap_or_default()
                                )))
                                .await;
                            return Err(error.context(format!(
                                "the new account could not be rolled back: {rollback:#}"
                            )));
                        }
                        let _ = sender
                            .unscoped()
                            .send(Message::Accounts(Ok(load_accounts(&root)?)))
                            .await;
                        Err(error)
                    }
                    (Err(error), _) => Err(error),
                }
            }
            .await;
            send_catalog(&root, &sender).await;
            finish(&sender, result).await;
        });
    }

    pub(super) fn save_instance(
        &self,
        id: String,
        draft: InstanceDraftValues,
        optifine: Option<block_launcher::install::optifine::OptiFineJar>,
    ) {
        let root = self.root.clone();
        let sender = self.sender.clone();
        self.runtime.spawn(async move {
            let catalog_root = root.clone();
            let saved = tokio::task::spawn_blocking(move || {
                let catalog = Catalog::open(catalog_root)?;
                let configuration = draft.configuration()?;
                let snapshot = catalog.snapshot()?;
                let (instance, _) = snapshot.selection(&id)?;
                let target = instance
                    .targets
                    .iter()
                    .find(|target| target.id == configuration.target_id)
                    .context("instance launch target is missing")?;
                let changed = target.optifine != optifine;
                let target_id = configuration.target_id.clone();
                if changed {
                    catalog.save_instance_with_optifine(&id, configuration, optifine)?;
                } else {
                    catalog.save_instance(&id, configuration)?;
                }
                Ok::<_, anyhow::Error>((id, target_id, changed))
            })
            .await;
            let result = async {
                let (id, target, changed) = saved??;
                if changed {
                    library(root.clone(), &sender)
                        .await?
                        .install(&id, &target, &sender.cancel)
                        .await?;
                }
                Ok(msg!("completion.instance_saved"))
            }
            .await;
            send_catalog(&root, &sender).await;
            finish(&sender, result).await;
        });
    }

    pub(super) fn delete_instance(&self, id: String) {
        self.catalog_change(
            move |catalog| catalog.delete_instance(&id),
            "completion.instance_deleted",
        );
    }

    fn catalog_change(
        &self,
        operation: impl FnOnce(Catalog) -> anyhow::Result<()> + Send + 'static,
        success: &'static str,
    ) {
        let root = self.root.clone();
        let sender = self.sender.clone();
        self.runtime.spawn(async move {
            let catalog_root = root.clone();
            let result =
                tokio::task::spawn_blocking(move || operation(Catalog::open(catalog_root)?)).await;
            let result = match result {
                Ok(result) => result.map(|()| msg!(success)),
                Err(error) => Err(error.into()),
            };
            send_catalog(&root, &sender).await;
            finish(&sender, result).await;
        });
    }

    pub(super) fn install(&self, instance: String, target: String, cancel: CancellationToken) {
        let root = self.root.clone();
        let sender = self.sender.clone();
        self.runtime.spawn(async move {
            let result = async {
                library(root.clone(), &sender)
                    .await?
                    .install(&instance, &target, &cancel)
                    .await?;
                Ok(msg!("completion.repair"))
            }
            .await;
            send_catalog(&root, &sender).await;
            finish(&sender, result).await;
        });
    }

    pub(super) fn discard_prepared_sign_in(&self) {
        if let Some((cancel, _)) = self
            .pending_authlib
            .lock()
            .unwrap_or_else(std::sync::PoisonError::into_inner)
            .take()
        {
            cancel.cancel();
        }
        if let Some((cancel, _)) = self
            .prepared_authlib
            .lock()
            .unwrap_or_else(std::sync::PoisonError::into_inner)
            .take()
        {
            cancel.cancel();
        }
        if let Some((cancel, _)) = self
            .prepared_sign_in
            .lock()
            .unwrap_or_else(std::sync::PoisonError::into_inner)
            .take()
        {
            cancel.cancel();
        }
    }

    pub(super) fn sign_in(&self, cancel: CancellationToken, device: bool) {
        let root = self.root.clone();
        let sender = self.sender.clone();
        let pending_account = self.prepared_sign_in.clone();
        self.runtime.spawn(async move {
            let result = async {
                // Reject unreadable/corrupt metadata before creating an OS credential.
                let accounts = load_accounts(&root)?;
                let observed = sender.clone();
                let auth = auth()?.with_stage_observer(Arc::new(move |stage| {
                    let _ = observed.try_send(Message::AuthStage(stage));
                }));
                let prepared = if device {
                    let pending = auth.begin_device_sign_in(&cancel).await?;
                    ensure!(!cancel.is_cancelled(), "Sign-in was cancelled.");
                    let _ = sender
                        .send(Message::DeviceCode {
                            user_code: pending.user_code().to_owned(),
                            verification_uri: pending.verification_uri().to_owned(),
                            expires_at: std::time::Instant::now() + pending.remaining(),
                        })
                        .await;
                    auth.complete_device_sign_in(pending, &cancel).await?
                } else {
                    let pending = auth.begin_sign_in().await?;
                    ensure!(!cancel.is_cancelled(), "Sign-in was cancelled.");
                    let _ = sender
                        .send(Message::Browser(pending.authorization_url().to_owned()))
                        .await;
                    auth.complete_sign_in(pending, &cancel).await?
                };
                let account = prepared.account().clone();
                // Validate registration conflicts before offering final confirmation.
                merge_signed_in_account(accounts, &account)?;
                // The cosmetic preview must not stall identity confirmation.
                let skin = if let Some(skin) = prepared.skin()
                    && let Ok(fetch) = ImageFetch::new()
                {
                    tokio::time::timeout(
                        Duration::from_secs(5),
                        cached_account_skin(
                            (&ImageCache::new(&root), &fetch),
                            &account.identity_key(),
                            (&skin.url, &["textures.minecraft.net".to_owned()]),
                            &cancel,
                        ),
                    )
                    .await
                    .ok()
                    .flatten()
                } else {
                    None
                };
                {
                    let mut pending = pending_account
                        .lock()
                        .unwrap_or_else(std::sync::PoisonError::into_inner);
                    ensure!(!cancel.is_cancelled(), "Sign-in was cancelled.");
                    *pending = Some((cancel.clone(), prepared));
                }
                let _ = sender.send(Message::AuthPrepared(account, skin)).await;
                Ok(msg!("completion.identity_verified"))
            }
            .await;
            finish(&sender, result).await;
        });
    }

    pub(super) fn save_sign_in(&self, expected: AccountRef) {
        let root = self.root.clone();
        let sender = self.sender.clone();
        let pending_account = self.prepared_sign_in.clone();
        self.runtime.spawn(async move {
            let result = async {
                let (cancel, prepared) = {
                    let mut pending = pending_account.lock().unwrap_or_else(std::sync::PoisonError::into_inner);
                    ensure!(pending.as_ref().is_some_and(|(_, prepared)| prepared.account().reference == expected), "The prepared identity is no longer available. Sign in again.");
                    pending.take().context("Prepared sign-in is unavailable")?
                };
                ensure!(!cancel.is_cancelled(), "Sign-in was cancelled.");
                let account = prepared.account().clone();
                let (accounts, existed) = merge_signed_in_account(load_accounts(&root)?, &account)?;
                let auth = auth()?.with_stage_observer({
                    let observed = sender.clone();
                    Arc::new(move |stage| { let _ = observed.try_send(Message::AuthStage(stage)); })
                });
                auth.save_sign_in(prepared).await?;
                let _ = sender.send(Message::AuthStage(block_auth::SignInStage::SaveMetadata)).await;
                if let Err(error) = save_accounts(&root, &accounts) {
                    if !existed {
                        auth.sign_out(&account).await.context("Account metadata could not be saved, and the new credential could not be removed from secure storage")?;
                    }
                    return Err(error);
                }
                let name = account.player_name.clone();
                // Durable state remains authoritative even if its child window closed.
                let _ = sender.unscoped().send(Message::Accounts(Ok(accounts))).await;
                let _ = sender.send(Message::SignedIn(account)).await;
                Ok(msg!("completion.signed_in", name = name))
            }
            .await;
            finish(&sender, result).await;
        });
    }

    pub(super) fn sign_in_authlib(
        &self,
        provider_id: uuid::Uuid,
        expected_api: String,
        login: String,
        password: block_auth::SecretString,
        cancel: CancellationToken,
    ) {
        let root = self.root.clone();
        let sender = self.sender.clone();
        let pending_slot = self.pending_authlib.clone();
        let prepared_slot = self.prepared_authlib.clone();
        self.runtime.spawn(async move {
            let result = async {
                let accounts = load_accounts(&root)?;
                let provider = provider_by_id(&root, provider_id)?;
                ensure!(provider.api_url==expected_api,"The provider changed before sign-in. Choose it again and re-enter your password.");
                let auth = block_auth::AuthlibAuth::new(&provider)?;
                let pending = auth.authenticate(&login, password, &cancel).await?;
                ensure!(!cancel.is_cancelled(), "Sign-in was cancelled.");
                if pending.selected_profile().is_some() || pending.profiles().len() == 1 {
                    let prepared = auth.prepare_sign_in(&pending, None, &cancel).await?;
                    let account = prepared.account().clone();
                    merge_signed_in_account(accounts, &account)?;
                    let skin = authlib_confirmation_skin(&root, &auth, &provider, &account, &cancel).await;
                    {
                        let mut slot = prepared_slot
                            .lock()
                            .unwrap_or_else(std::sync::PoisonError::into_inner);
                        ensure!(!cancel.is_cancelled(), "Sign-in was cancelled.");
                        *slot = Some((cancel.clone(), prepared));
                    }
                    let _ = sender.send(Message::AuthPrepared(account, skin)).await;
                    Ok(msg!("completion.external_identity"))
                } else {
                    let profiles = pending.profiles().to_vec();
                    {
                        let mut slot = pending_slot
                            .lock()
                            .unwrap_or_else(std::sync::PoisonError::into_inner);
                        ensure!(!cancel.is_cancelled(), "Sign-in was cancelled.");
                        *slot = Some((cancel.clone(), Arc::new(pending)));
                    }
                    let _ = sender.send(Message::AuthlibCharacters(profiles)).await;
                    Ok(msg!("completion.choose_character"))
                }
            }
            .await;
            finish(&sender, result).await;
        });
    }

    pub(super) fn select_authlib_character(
        &self,
        provider_id: uuid::Uuid,
        selected: uuid::Uuid,
        cancel: CancellationToken,
    ) {
        let root = self.root.clone();
        let sender = self.sender.clone();
        let pending_slot = self.pending_authlib.clone();
        let prepared_slot = self.prepared_authlib.clone();
        self.runtime.spawn(async move {
            let result = async {
                let pending = {
                    let slot = pending_slot
                        .lock()
                        .unwrap_or_else(std::sync::PoisonError::into_inner);
                    let (original, pending) = slot.as_ref().context(
                        "This provider sign-in is no longer available. Go back and sign in again.",
                    )?;
                    ensure!(!original.is_cancelled(), "Sign-in was cancelled.");
                    pending.clone()
                };
                let provider = provider_by_id(&root, provider_id)?;
                let auth = block_auth::AuthlibAuth::new(&provider)?;
                let prepared = auth
                    .prepare_sign_in(&pending, Some(selected), &cancel)
                    .await?;
                let account = prepared.account().clone();
                merge_signed_in_account(load_accounts(&root)?, &account)?;
                let skin =
                    authlib_confirmation_skin(&root, &auth, &provider, &account, &cancel).await;
                {
                    let mut prepared_slot = prepared_slot
                        .lock()
                        .unwrap_or_else(std::sync::PoisonError::into_inner);
                    ensure!(!cancel.is_cancelled(), "Sign-in was cancelled.");
                    *prepared_slot = Some((cancel.clone(), prepared));
                }
                {
                    let mut slot = pending_slot
                        .lock()
                        .unwrap_or_else(std::sync::PoisonError::into_inner);
                    if slot
                        .as_ref()
                        .is_some_and(|(_, stored)| Arc::ptr_eq(stored, &pending))
                    {
                        slot.take();
                    }
                }
                let _ = sender.send(Message::AuthPrepared(account, skin)).await;
                Ok(msg!("completion.external_character"))
            }
            .await;
            finish(&sender, result).await;
        });
    }

    pub(super) fn save_authlib_sign_in(&self, expected: String) {
        let root = self.root.clone();
        let sender = self.sender.clone();
        let slot = self.prepared_authlib.clone();
        self.runtime.spawn(async move {
            let result=async {
                let (cancel,prepared)={
                    let mut slot=slot.lock().unwrap_or_else(std::sync::PoisonError::into_inner);
                    ensure!(slot.as_ref().is_some_and(|(_,prepared)|prepared.account().identity_key()==expected),"This prepared character is no longer available. Sign in again.");
                    slot.take().context("Prepared external sign-in is unavailable")?
                };
                ensure!(!cancel.is_cancelled(),"Sign-in was cancelled.");
                let account=prepared.account().clone();
                let link=account.authlib.as_ref().context("Missing account provider")?;
                let provider=provider_by_id(&root,link.provider_id)?;
                let (_,existed)=merge_signed_in_account(load_accounts(&root)?,&account)?;
                let auth=block_auth::AuthlibAuth::new(&provider)?;
                // Finish authorizes the durable transaction. Closing the window
                // after this point cannot leave half-saved account metadata.
                auth.save_sign_in(prepared,&CancellationToken::new()).await?;
                let saved=(|| {
                    ensure!(provider_by_id(&root,link.provider_id)?.api_url==provider.api_url,"The provider API changed during sign-in. Sign in again.");
                    let (accounts,_)=merge_signed_in_account(load_accounts(&root)?,&account)?;
                    save_accounts(&root,&accounts)?; Ok::<_,anyhow::Error>(accounts)
                })();
                let accounts=match saved {
                    Ok(accounts)=>accounts,
                    Err(error)=> {if !existed {block_auth::AuthlibAuth::forget(&account).await.context("Account metadata could not be saved and its new credential could not be removed")?;}return Err(error);}
                };
                let name=account.player_name.clone();
                let _=sender.unscoped().send(Message::Accounts(Ok(accounts))).await;
                let _=sender.send(Message::SignedIn(account)).await;
                Ok(msg!("completion.external_saved", name = name))
            }.await;
            finish(&sender,result).await;
        });
    }

    pub(super) fn remove_provider(&self, id: String) {
        let root = self.root.clone();
        let sender = self.sender.clone();
        self.runtime.spawn(async move {
            let result = async {
                let providers = delete_provider(&root, id.parse()?)?;
                let _ = sender
                    .unscoped()
                    .send(Message::Providers(Ok(providers)))
                    .await;
                Ok(msg!("completion.provider_removed"))
            }
            .await;
            finish(&sender, result).await;
        });
    }

    pub(super) fn save_offline_account(&self, account: Account) {
        let root = self.root.clone();
        let sender = self.sender.clone();
        self.runtime.spawn(async move {
            let result = async {
                ensure!(
                    account == offline_account(&account.player_name)?,
                    "The offline identity is invalid."
                );
                let (accounts, _) = merge_signed_in_account(load_accounts(&root)?, &account)?;
                save_accounts(&root, &accounts)?;
                let _ = sender
                    .unscoped()
                    .send(Message::Accounts(Ok(accounts)))
                    .await;
                let name = account.player_name.clone();
                let _ = sender.send(Message::SignedIn(account)).await;
                Ok(msg!("completion.offline_saved", name = name))
            }
            .await;
            finish(&sender, result).await;
        });
    }

    pub(super) fn sign_out(&self, account: Account) {
        let root = self.root.clone();
        let sender = self.sender.clone();
        self.runtime.spawn(async move {
            let result = async {
                // Use the account's public registration ID, including after a build configuration change.
                let revocation_warning = remove_persisted_account(&root, &account).await?;
                let _ = sender
                    .send(Message::Accounts(Ok(load_accounts(&root)?)))
                    .await;
                Ok(if account.provider == AccountProvider::Offline {
                    msg!("completion.offline_removed")
                } else if revocation_warning {
                    msg!("completion.revocation_unconfirmed")
                } else {
                    msg!("completion.signed_out")
                })
            }
            .await;
            finish(&sender, result).await;
        });
    }

    pub(super) fn play(
        &self,
        instance: String,
        account: Account,
        cancel: CancellationToken,
        explicit_stop: CancellationToken,
    ) {
        let root = self.root.clone();
        let sender = self.sender.clone();
        self.runtime.spawn(async move {
            let result = async {
                let _ = sender
                    .send(Message::Status(msg!("runtime.checking_authorization")))
                    .await;
                let provider = match account.provider {
                    AccountProvider::Authlib => {
                        load_accounts(&root)?;
                        let link = account
                            .authlib
                            .as_ref()
                            .context("The external account has no provider")?;
                        let saved = provider_by_id(&root, link.provider_id)?;
                        let session = block_auth::AuthlibAuth::new(&saved)?
                            .refresh(&account, &cancel)
                            .await?;
                        let fresh = block_auth::AuthlibProvider::discover(
                            saved.id,
                            &saved.name,
                            &saved.api_url,
                            saved.allow_http,
                            &cancel,
                        )
                        .await?;
                        ensure!(
                            fresh.api_url == saved.api_url,
                            "The provider API changed. Sign in again before launching."
                        );
                        let _ = sender
                            .send(Message::Status(msg!("runtime.preparing_authlib_agent")))
                            .await;
                        let tracker =
                            Arc::new(Mutex::new(super::tasks::DownloadTracker::default()));
                        let _ = sender.send(Message::Downloads(tracker.clone())).await;
                        let storage = block_launcher::storage::acquire(&root)?;
                        let store = Store::with_options(
                            storage.cache.clone(),
                            false,
                            Arc::new(move |event| {
                                tracker
                                    .lock()
                                    .unwrap_or_else(std::sync::PoisonError::into_inner)
                                    .apply(event);
                            }),
                            Preferences::load(&root)?.downloads,
                        )?;
                        let agent =
                            block_launcher::install::authlib::prepare(&store, &cancel).await?;
                        ensure!(
                            provider_by_id(&root, link.provider_id)?.api_url == saved.api_url,
                            "The provider changed while preparing. Sign in again."
                        );
                        let (accounts, _) =
                            merge_signed_in_account(load_accounts(&root)?, &session.account)?;
                        save_accounts(&root, &accounts)?;
                        let _ = sender
                            .unscoped()
                            .send(Message::Accounts(Ok(accounts)))
                            .await;
                        let mut game = game_session(&session);
                        game.authlib = Some(block_launcher::session::AuthlibLaunch {
                            api_url: fresh.api_url,
                            metadata_json: fresh.metadata_json,
                            agent: agent.path,
                            sha256: agent.sha256,
                        });
                        OnlineSession {
                            game,
                            expires_at: session.expires_at,
                        }
                    }
                    AccountProvider::Microsoft => {
                        let session = auth()?.refresh(&account, &cancel).await?;
                        OnlineSession {
                            game: game_session(&session),
                            expires_at: session.expires_at,
                        }
                    }
                    AccountProvider::Offline => {
                        ensure!(
                            account == offline_account(&account.player_name)?,
                            "The saved offline identity is invalid. Remove it and add it again."
                        );
                        OnlineSession {
                            game: block_launcher::session::OfflineSession::Offline {
                                username: account.player_name.clone(),
                            }
                            .session()?,
                            // This bounds the private supervisor bootstrap, not account validity.
                            expires_at: SystemTime::now() + Duration::from_secs(24 * 60 * 60),
                        }
                    }
                };
                ensure!(!cancel.is_cancelled(), "Launch was cancelled.");
                let game = provider.session()?;
                let executable = std::env::current_exe()?;
                let record = session_host::spawn_session(
                    &root,
                    &executable,
                    &instance,
                    &game,
                    provider.expires_at,
                )
                .await?;
                // Window closure only cancels authentication. Only an explicit Stop
                // may terminate a session that completed its independent handshake.
                if explicit_stop.is_cancelled() {
                    return session_host::stop(&root, &record.context.run_id).await;
                }
                Ok::<_, anyhow::Error>(record)
            }
            .await;
            match result {
                Ok(record) => {
                    let _ = sender
                        .send(Message::SessionAccepted {
                            operation: sender.operation(),
                            record: Box::new(record),
                        })
                        .await;
                }
                Err(error) => {
                    send_catalog(&root, &sender).await;
                    finish(&sender, Err(error)).await;
                }
            }
        });
    }

    pub(super) fn stop_session(&self, id: String) {
        let root = self.root.clone();
        let sender = self.sender.unscoped();
        self.runtime.spawn(async move {
            match session_host::stop(&root, &id).await {
                Ok(record) => {
                    let _ = sender.send(Message::Session(Box::new(record))).await;
                }
                Err(error) => {
                    let _ = sender
                        .send(Message::Status(msg!(
                            "runtime.stop_failed",
                            error = format!("{error:#}")
                        )))
                        .await;
                }
            }
        });
    }

    pub(super) fn load_recipe(&self, path: PathBuf) {
        let sender = self.sender.unscoped();
        self.runtime.spawn(async move {
            let result = LaunchRecipe::load(&path).await;
            let _ = sender
                .send(Message::Recipe(
                    result.map_err(|error| format!("{error:#}")),
                ))
                .await;
        });
    }

    pub(super) fn launch(&self, recipe: LaunchRecipe, cancel: CancellationToken) {
        let root = self.root.clone();
        let sender = self.sender.clone();
        self.runtime.spawn(async move {
            let result = run_recipe(recipe, root, sender.clone(), cancel)
                .await
                .map(|code| msg!("completion.recipe_exited", code = format!("{code:?}")));
            finish(&sender, result).await;
        });
    }
}

pub(super) fn microsoft_client_id() -> String {
    std::env::var("MICROSOFT_CLIENT_ID")
        .ok()
        .or_else(|| option_env!("MICROSOFT_CLIENT_ID").map(str::to_owned))
        .unwrap_or_default()
}

fn auth() -> anyhow::Result<MicrosoftAuth> {
    Ok(MicrosoftAuth::new(&microsoft_client_id())?)
}

#[derive(Debug)]
struct OnlineSession {
    game: GameSession,
    expires_at: SystemTime,
}

impl SessionProvider for OnlineSession {
    fn session(&self) -> anyhow::Result<GameSession> {
        ensure!(
            self.expires_at
                .duration_since(SystemTime::now())
                .is_ok_and(|remaining| remaining >= Duration::from_secs(30)),
            "The account session expired while preparing. Click Play again to refresh it."
        );
        self.game.session()
    }
}

fn game_session(session: &AuthenticatedSession) -> GameSession {
    GameSession {
        username: session.account.player_name.clone(),
        uuid: session.account.reference.player_id.simple().to_string(),
        access_token: session.expose_access_token().to_owned(),
        user_type: if session.account.provider == AccountProvider::Authlib {
            "mojang"
        } else {
            "msa"
        }
        .into(),
        xuid: String::new(),
        client_id: session.account.client_id.clone(),
        user_properties: session.expose_user_properties().to_owned(),
        authlib: None,
    }
}

async fn library(root: PathBuf, sender: &EventSender) -> anyhow::Result<Library> {
    let options = Preferences::load(&root)?.downloads;
    let tracker = Arc::new(Mutex::new(super::tasks::DownloadTracker::default()));
    sender
        .send(Message::Downloads(tracker.clone()))
        .await
        .map_err(|_| anyhow::anyhow!("launcher window closed before downloads started"))?;
    let download = Arc::new(move |event| {
        tracker
            .lock()
            .unwrap_or_else(std::sync::PoisonError::into_inner)
            .apply(event);
    });
    let events = sender.clone();
    Library::with_options(
        root,
        download,
        Arc::new(move |event| forward_event(&events, event)),
        options,
    )
}

async fn version_index(root: PathBuf, url: &str) -> anyhow::Result<Vec<VersionEntry>> {
    let options = Preferences::load(&root)?.downloads;
    let storage = block_launcher::storage::acquire(&root)?;
    let store = Store::with_options(storage.cache.clone(), false, Arc::new(|_| {}), options)?;
    let bytes = store.metadata("version_manifest_v2.json", url).await?;
    let index: VersionIndex = decode(&bytes)?;
    Ok(index.versions)
}

fn forward_event(sender: &EventSender, event: ExecutionEvent) {
    let message = match event {
        ExecutionEvent::Stage { name } => Message::Status(super::i18n::UiText::Raw(name)),
        ExecutionEvent::Started { pid } => Message::Status(msg!("runtime.running_pid", pid = pid)),
        ExecutionEvent::Exited { .. } | ExecutionEvent::Terminated { .. } => return,
        ExecutionEvent::CaptureFailed { message } => Message::Log(message),
        ExecutionEvent::Log { line, .. } => {
            let Some(line) = readable_log(&line) else {
                return;
            };
            Message::Log(line)
        }
    };
    let _ = sender.try_send(message);
}

async fn observe_sessions(root: PathBuf, sender: EventSender) {
    let mut seen: HashMap<String, (u64, RunState)> = HashMap::new();
    let mut reported_failure = false;
    while !sender.is_closed() {
        let list_root = root.clone();
        let records =
            tokio::task::spawn_blocking(move || session_host::list_runs(&list_root)).await;
        match records {
            Ok(Ok(mut records)) => {
                reported_failure = false;
                records.sort_by_key(|record| std::cmp::Reverse(record.started_at_unix_ms));
                let (active, mut finished): (Vec<_>, Vec<_>) =
                    records.into_iter().partition(RunRecord::is_active);
                finished.truncate(128);
                let retained: HashSet<_> = active
                    .iter()
                    .chain(&finished)
                    .map(|record| record.context.run_id.as_str())
                    .collect();
                seen.retain(|id, _| retained.contains(id.as_str()));
                for record in finished {
                    if !publish_session(&root, &sender, &mut seen, record).await {
                        return;
                    }
                }
                if !observe_active_sessions(&root, &sender, &mut seen, active).await {
                    return;
                }
            }
            _ if !reported_failure => {
                reported_failure = true;
                let _ = sender
                    .send(Message::Log(
                        "Session monitoring is temporarily unavailable; retrying.".into(),
                    ))
                    .await;
            }
            _ => {}
        }
        tokio::time::sleep(Duration::from_millis(500)).await;
    }
}

async fn observe_active_sessions(
    root: &Path,
    sender: &EventSender,
    seen: &mut HashMap<String, (u64, RunState)>,
    active: Vec<RunRecord>,
) -> bool {
    // Restore every reservation immediately, even if older monitors are unreachable.
    for record in &active {
        if !seen.contains_key(&record.context.run_id)
            && !publish_session(root, sender, seen, record.clone()).await
        {
            return false;
        }
    }
    let mut pending = active.into_iter();
    let mut checks = tokio::task::JoinSet::new();
    loop {
        // Cap concurrent local IPC independently of the number of retained sessions.
        while checks.len() < 8 {
            let Some(record) = pending.next() else {
                break;
            };
            let root = root.to_owned();
            checks.spawn(async move { check_live_session(&root, record).await });
        }
        let Some(result) = checks.join_next().await else {
            return true;
        };
        if let Ok(record) = result
            && !publish_session(root, sender, seen, record).await
        {
            return false;
        }
    }
}

async fn check_live_session(root: &Path, mut record: RunRecord) -> RunRecord {
    if let Ok(current) = session_host::status(root, &record.context.run_id).await {
        current
    } else {
        record.state = RunState::MonitoringInterrupted;
        record.status = "Monitoring interrupted · Minecraft may still be running".into();
        record
    }
}

async fn publish_session(
    root: &Path,
    sender: &EventSender,
    seen: &mut HashMap<String, (u64, RunState)>,
    record: RunRecord,
) -> bool {
    let id = record.context.run_id.clone();
    let fingerprint = (record.revision, record.state);
    if seen.get(&id) == Some(&fingerprint) {
        return true;
    }
    let refresh_catalog = matches!(record.state, RunState::Running | RunState::Finished)
        && seen
            .get(&id)
            .is_none_or(|(_, state)| *state != record.state);
    seen.insert(id.clone(), fingerprint);
    if refresh_catalog {
        send_catalog(root, sender).await;
    }
    let notify = record
        .outcome
        .as_ref()
        .is_some_and(ExitOutcome::should_notify);
    if sender
        .send(Message::Session(Box::new(record)))
        .await
        .is_err()
    {
        return false;
    }
    if notify {
        let crash_root = root.to_owned();
        let crash = tokio::task::spawn_blocking(move || {
            let Some(guard) = session_host::claim_help(&crash_root, &id)? else {
                return Ok::<_, anyhow::Error>(None);
            };
            let report = session_host::read_crash(&crash_root, &id)?;
            let directory = session_host::report_directory(&crash_root, &id)?;
            Ok(Some((report, directory, guard)))
        })
        .await;
        if let Ok(Ok(Some((report, directory, guard)))) = crash {
            return sender
                .send(Message::Crash {
                    report: Box::new(report),
                    directory,
                    guard,
                })
                .await
                .is_ok();
        }
    }
    true
}

async fn send_catalog(root: &Path, sender: &EventSender) {
    let root = root.to_owned();
    let result = tokio::task::spawn_blocking(move || Catalog::open(root)?.snapshot()).await;
    let result = match result {
        Ok(result) => result,
        Err(error) => Err(error.into()),
    };
    let _ = sender
        .send(Message::Catalog(
            result.map_err(|error| format!("{error:#}")),
        ))
        .await;
}

fn register_selection(
    root: &Path,
    selection: block_launcher::game_import::ImportSelection,
    defaults: GameDefaults,
    cancel: &CancellationToken,
) -> anyhow::Result<block_launcher::catalog::Instance> {
    ensure!(!cancel.is_cancelled(), "Import cancelled");
    let _storage = block_launcher::storage::acquire(root)?;
    let candidate = &selection.candidate;
    let target_id = candidate.loader.as_ref().map_or_else(
        || "vanilla".to_owned(),
        |loader| {
            let kind = match loader.kind {
                block_launcher::game_import::LoaderKind::Vanilla => "vanilla",
                block_launcher::game_import::LoaderKind::Fabric => "fabric",
                block_launcher::game_import::LoaderKind::Quilt => "quilt",
                block_launcher::game_import::LoaderKind::Forge => "forge",
                block_launcher::game_import::LoaderKind::NeoForge => "neoforge",
            };
            loader
                .version
                .as_ref()
                .map_or_else(|| kind.to_owned(), |version| format!("{kind}-{version}"))
        },
    );
    let configuration = InstanceDraftValues {
        name: candidate.name.clone(),
        defaults,
        appearance: InstanceAppearance::default(),
        target_id: Some(target_id),
        server: block_launcher::catalog::ServerPreferences::default(),
        data_policy: selection.data_policy,
        game_directory: selection.game_directory,
        game_args: Vec::new(),
        default_account: None,
    }
    .configuration()?;
    let catalog = Catalog::open(root)?;
    ensure!(!cancel.is_cancelled(), "Import cancelled");
    // A committed registration remains Saved even if cancellation arrives afterward.
    catalog.register_existing(candidate, configuration)
}

async fn finish(sender: &EventSender, result: anyhow::Result<super::i18n::UiText>) {
    let _ = sender
        .send(Message::Finished(
            result.map_err(|error| format!("{error:#}")),
        ))
        .await;
}

fn load_accounts(root: &Path) -> anyhow::Result<Vec<Account>> {
    match global_config::read(root) {
        Ok(Some(config)) => Ok(config.accounts),
        Ok(None) => Ok(Vec::new()),
        Err(error) => Err(error).context("Saved account metadata could not be read"),
    }
}

/// Resolve every saved account's real skin through its own provider. Any
/// failure is skipped: the UI keeps the initials fallback, silently.
async fn account_images(
    root: &Path,
    cancel: &CancellationToken,
) -> anyhow::Result<Vec<(String, SkinImage)>> {
    let accounts = load_accounts(root)?;
    // Avatars are display-only: a damaged configuration must not prevent the
    // UI from rendering, so this path uses the lenient loader instead of the
    // strict account/provider readers.
    let providers = global_config::load(root).providers;
    let fetch = ImageFetch::new()?;
    let cache = ImageCache::new(root);
    let mut images = Vec::new();
    for account in accounts {
        let identity = account.identity_key();
        let Some((url, domains)) = skin_source(&account, &providers, cancel).await else {
            continue;
        };
        if let Some(image) =
            cached_account_skin((&cache, &fetch), &identity, (&url, &domains), cancel).await
        {
            images.push((identity, image));
        }
    }
    Ok(images)
}

async fn authlib_confirmation_skin(
    root: &Path,
    auth: &block_auth::AuthlibAuth,
    provider: &block_auth::AuthlibProvider,
    account: &Account,
    cancel: &CancellationToken,
) -> Option<SkinImage> {
    tokio::time::timeout(Duration::from_secs(5), async {
        let skin = auth
            .profile_skin(account.reference.player_id, cancel)
            .await?;
        let fetch = ImageFetch::new().ok()?;
        cached_account_skin(
            (&ImageCache::new(root), &fetch),
            &account.identity_key(),
            (&skin.url, &provider.metadata.skin_domains),
            cancel,
        )
        .await
    })
    .await
    .ok()
    .flatten()
}

async fn cached_account_skin(
    (cache, fetch): (&ImageCache, &ImageFetch),
    identity: &str,
    (url, domains): (&str, &[String]),
    cancel: &CancellationToken,
) -> Option<SkinImage> {
    if let Some(image) = cache.skin(identity, url) {
        return Some(image);
    }
    let image = fetch.skin(url, domains, cancel).await.ok()?;
    let _ = cache.store_skin(identity, url, &image);
    Some(image)
}

async fn skin_source(
    account: &Account,
    providers: &[block_auth::AuthlibProvider],
    cancel: &CancellationToken,
) -> Option<(String, Vec<String>)> {
    match account.provider {
        AccountProvider::Offline => None,
        AccountProvider::Microsoft => {
            let auth = auth().ok()?;
            let session = auth.refresh(account, cancel).await.ok()?;
            let skin = auth.profile_skin(&session, cancel).await.ok()??;
            Some((skin.url, vec!["textures.minecraft.net".to_owned()]))
        }
        AccountProvider::Authlib => {
            let link = account.authlib.as_ref()?;
            let provider = providers
                .iter()
                .find(|provider| provider.id == link.provider_id)?;
            let auth = block_auth::AuthlibAuth::new(provider).ok()?;
            let session = auth.refresh(account, cancel).await.ok()?;
            let skin = block_auth::skin_texture(&session, provider)?;
            Some((skin.url, provider.metadata.skin_domains.clone()))
        }
    }
}

/// Resolve provider icons from the discovered icon URL, bounded to its API host.
async fn provider_images(
    root: &Path,
    cancel: &CancellationToken,
) -> anyhow::Result<Vec<(String, block_launcher::avatars::ProviderIcon)>> {
    let providers = load_providers(root)?;
    let fetch = ImageFetch::new()?;
    let cache = ImageCache::new(root);
    let mut icons = Vec::new();
    for provider in providers {
        let id = provider.id.to_string();
        let source = provider.metadata.icon_url.clone();
        if let Some(icon) = cache.icon(&id, &source) {
            icons.push((id, icon));
            continue;
        }
        let Ok(icon) = fetch.icon(&source, &provider.api_url, cancel).await else {
            continue;
        };
        let _ = cache.store_icon(&id, &source, &icon);
        icons.push((id, icon));
    }
    Ok(icons)
}

fn load_providers(root: &Path) -> anyhow::Result<Vec<block_auth::AuthlibProvider>> {
    match global_config::read(root) {
        Ok(Some(config)) => {
            validate_providers(&config.providers)?;
            Ok(config.providers)
        }
        Ok(None) => Ok(Vec::new()),
        Err(error) => Err(error).context("Saved provider metadata could not be read"),
    }
}

fn provider_by_id(root: &Path, id: uuid::Uuid) -> anyhow::Result<block_auth::AuthlibProvider> {
    load_providers(root)?
        .into_iter()
        .find(|provider| provider.id == id)
        .context("This provider is no longer saved. Add it again before signing in.")
}

fn validate_providers(providers: &[block_auth::AuthlibProvider]) -> anyhow::Result<()> {
    ensure!(providers.len() <= 64, "At most 64 providers may be saved");
    for (index, provider) in providers.iter().enumerate() {
        provider.validate()?;
        ensure!(
            !providers[..index]
                .iter()
                .any(|p| p.id == provider.id || p.api_url == provider.api_url),
            "A provider with this API address is already saved"
        );
    }
    Ok(())
}

fn delete_provider(
    root: &Path,
    id: uuid::Uuid,
) -> anyhow::Result<Vec<block_auth::AuthlibProvider>> {
    let mut providers = load_providers(root)?;
    ensure!(
        !load_accounts(root)?.iter().any(|a| a
            .authlib
            .as_ref()
            .is_some_and(|link| link.provider_id == id)),
        "This provider is used by saved accounts. Remove those accounts before removing the provider."
    );
    let count = providers.len();
    providers.retain(|provider| provider.id != id);
    ensure!(
        providers.len() != count,
        "This provider is no longer saved."
    );
    save_providers(root, &providers)?;
    Ok(providers)
}

fn save_providers(root: &Path, providers: &[block_auth::AuthlibProvider]) -> anyhow::Result<()> {
    validate_providers(providers)?;
    ensure!(
        serde_json::to_vec_pretty(providers)?.len() <= 16 * 1024 * 1024,
        "Saved providers are too large"
    );
    global_config::update(root, |config| config.providers = providers.to_vec())
}

fn persist_provider(
    root: &Path,
    original: Option<&block_auth::AuthlibProvider>,
    provider: &block_auth::AuthlibProvider,
) -> anyhow::Result<()> {
    let mut providers = load_providers(root)?;
    let saved = providers.iter().find(|p| p.id == provider.id);
    ensure!(
        saved == original,
        "The provider changed while editing. Open it again before saving."
    );
    if original.is_some_and(|old| old.api_url != provider.api_url) {
        ensure!(
            !load_accounts(root)?.iter().any(|a| a
                .authlib
                .as_ref()
                .is_some_and(|link| link.provider_id == provider.id)),
            "This provider is used by saved accounts. Its API address cannot change while accounts are linked."
        );
    }
    providers.retain(|p| p.id != provider.id);
    providers.push(provider.clone());
    save_providers(root, &providers)
}

pub(super) fn offline_account(username: &str) -> anyhow::Result<Account> {
    let game = block_launcher::session::OfflineSession::Offline {
        username: username.to_owned(),
    }
    .session()?;
    Ok(Account {
        reference: AccountRef {
            player_id: game.uuid.parse()?,
        },
        provider: AccountProvider::Offline,
        player_name: game.username,
        client_id: String::new(),
        credential_ref: String::new(),
        authlib: None,
    })
}

fn merge_signed_in_account(
    mut accounts: Vec<Account>,
    account: &Account,
) -> anyhow::Result<(Vec<Account>, bool)> {
    ensure!(
        !accounts
            .iter()
            .any(|saved| saved.identity_key() == account.identity_key()
                && (saved.provider != account.provider
                    || saved.credential_ref != account.credential_ref)),
        "This player already has a saved account for a different provider or Microsoft application registration. Remove that account before adding it again."
    );
    let existed = accounts.iter().any(|saved| {
        saved.identity_key() == account.identity_key()
            && saved.provider == account.provider
            && saved.credential_ref == account.credential_ref
    });
    accounts.retain(|saved| saved.identity_key() != account.identity_key());
    accounts.push(account.clone());
    Ok((accounts, existed))
}

fn save_accounts(root: &Path, accounts: &[Account]) -> anyhow::Result<()> {
    global_config::update(root, |config| config.accounts = accounts.to_vec())
}

/// Durably saves one verified identity and returns the updated account list.
/// Preparation alone never reaches secure storage; only this call does.
async fn persist_prepared_identity(
    root: &Path,
    account: &Account,
    prepared_sign_in: &MicrosoftSignInSlot,
    prepared_authlib: &AuthlibSignInSlot,
) -> anyhow::Result<(Vec<Account>, bool)> {
    match account.provider {
        AccountProvider::Offline => {
            ensure!(
                account == &offline_account(&account.player_name)?,
                "The offline identity is invalid."
            );
            let (accounts, existed) = merge_signed_in_account(load_accounts(root)?, account)?;
            save_accounts(root, &accounts)?;
            Ok((accounts, existed))
        }
        AccountProvider::Microsoft => {
            let (cancel, prepared) = {
                let mut pending = prepared_sign_in
                    .lock()
                    .unwrap_or_else(std::sync::PoisonError::into_inner);
                ensure!(
                    pending.as_ref().is_some_and(|(_, prepared)| {
                        prepared.account().reference == account.reference
                    }),
                    "The prepared identity is no longer available. Sign in again."
                );
                pending.take().context("Prepared sign-in is unavailable")?
            };
            ensure!(!cancel.is_cancelled(), "Sign-in was cancelled.");
            let signed_in = prepared.account().clone();
            let (accounts, existed) = merge_signed_in_account(load_accounts(root)?, &signed_in)?;
            let auth = auth()?;
            auth.save_sign_in(prepared).await?;
            if let Err(error) = save_accounts(root, &accounts) {
                if !existed {
                    auth.sign_out(&signed_in).await.context("Account metadata could not be saved, and the new credential could not be removed from secure storage")?;
                }
                return Err(error);
            }
            Ok((accounts, existed))
        }
        AccountProvider::Authlib => {
            let link = account
                .authlib
                .as_ref()
                .context("Missing account provider")?;
            let (cancel, prepared) = {
                let mut slot = prepared_authlib
                    .lock()
                    .unwrap_or_else(std::sync::PoisonError::into_inner);
                ensure!(
                    slot.as_ref().is_some_and(|(_, prepared)| {
                        prepared.account().identity_key() == account.identity_key()
                    }),
                    "This prepared character is no longer available. Sign in again."
                );
                slot.take()
                    .context("Prepared external sign-in is unavailable")?
            };
            ensure!(!cancel.is_cancelled(), "Sign-in was cancelled.");
            let signed_in = prepared.account().clone();
            let provider = provider_by_id(root, link.provider_id)?;
            let (_, existed) = merge_signed_in_account(load_accounts(root)?, &signed_in)?;
            let auth = block_auth::AuthlibAuth::new(&provider)?;
            auth.save_sign_in(prepared, &CancellationToken::new())
                .await?;
            let saved = (|| {
                ensure!(
                    provider_by_id(root, link.provider_id)?.api_url == provider.api_url,
                    "The provider API changed during sign-in. Sign in again."
                );
                let (accounts, _) = merge_signed_in_account(load_accounts(root)?, &signed_in)?;
                save_accounts(root, &accounts)?;
                Ok::<_, anyhow::Error>(accounts)
            })();
            match saved {
                Ok(accounts) => Ok((accounts, existed)),
                Err(error) => {
                    if !existed {
                        block_auth::AuthlibAuth::forget(&signed_in).await.context("Account metadata could not be saved and its new credential could not be removed")?;
                    }
                    Err(error)
                }
            }
        }
    }
}

/// Removes an account's durable credentials and metadata. Returns whether a
/// provider-side revocation could not be confirmed.
async fn remove_persisted_account(root: &Path, account: &Account) -> anyhow::Result<bool> {
    let mut accounts = load_accounts(root)?;
    let mut revocation_warning = false;
    if account.provider == AccountProvider::Authlib {
        if let Some(link) = &account.authlib {
            let remote = async {
                let provider = provider_by_id(root, link.provider_id)?;
                block_auth::AuthlibAuth::new(&provider)?
                    .invalidate(account, &CancellationToken::new())
                    .await?;
                Ok::<_, anyhow::Error>(())
            }
            .await;
            revocation_warning = remote.is_err();
        }
        block_auth::AuthlibAuth::forget(account).await?;
    } else if account.provider == AccountProvider::Microsoft {
        MicrosoftAuth::new(&account.client_id)?
            .sign_out(account)
            .await?;
    }
    accounts.retain(|saved| saved.identity_key() != account.identity_key());
    save_accounts(root, &accounts)?;
    Ok(revocation_warning)
}

async fn run_recipe(
    recipe: LaunchRecipe,
    root: PathBuf,
    sender: EventSender,
    cancel: CancellationToken,
) -> anyhow::Result<Option<i32>> {
    let _storage = block_launcher::storage::acquire(&root)?;
    let options = Preferences::load(&root)?.downloads;
    let store = Store::with_options(root, false, Arc::new(|_| {}), options)?;
    let metadata = resolve(
        &recipe,
        &ResolveContext {
            store: store.clone(),
            cancel: cancel.clone(),
        },
    )
    .await?;
    let plan = compile(&recipe, &metadata)?;
    let events = sender.clone();
    let executor = Executor::new(store, Arc::new(move |event| forward_event(&events, event)));
    let prepared = executor.prepare(plan, &cancel).await?;
    let command = JavaCommand::bind(
        &prepared.plan,
        &prepared.root,
        &prepared.run_id,
        &recipe.session,
    )?;
    let _ = sender
        .send(Message::Command(serde_json::to_string_pretty(
            &command.preview(),
        )?))
        .await;
    let code = executor.launch(prepared, &recipe.session, &cancel).await?;
    ensure!(
        cancel.is_cancelled() || code == Some(0),
        "Minecraft exited with code {code:?}"
    );
    Ok(code)
}

fn readable_log(line: &str) -> Option<String> {
    let trimmed = line.trim();
    if let Some((_, content)) = trimmed.split_once("<![CDATA[") {
        return Some(
            content
                .split("]]> ")
                .next()
                .unwrap_or(content)
                .trim_end_matches("]]>")
                .to_owned(),
        );
    }
    if trimmed.is_empty() || trimmed.starts_with('<') {
        None
    } else {
        Some(trimmed.to_owned())
    }
}

#[cfg(test)]
#[path = "engine_pack_tests.rs"]
mod pack_tests;

#[cfg(test)]
mod tests {
    use anyhow::Context as _;
    use block_launcher::session::{OfflineSession, SessionProvider as _};
    use std::{
        path::PathBuf,
        time::{Duration, SystemTime},
    };

    #[test]
    fn execution_event_bridge_preserves_raw_stages_and_localizes_typed_pid() {
        use block_launcher::executor::ExecutionEvent;
        let (sender, mut receiver) = tokio::sync::mpsc::channel(2);
        let sender = super::EventSender::from(sender);
        super::forward_event(
            &sender,
            ExecutionEvent::Stage {
                name: "untranslated raw stage".into(),
            },
        );
        super::forward_event(&sender, ExecutionEvent::Started { pid: 42 });
        assert!(matches!(
            receiver.try_recv(),
            Ok(super::Message::Status(crate::i18n::UiText::Raw(text)))
                if text == "untranslated raw stage"
        ));
        assert!(matches!(
            receiver.try_recv(),
            Ok(super::Message::Status(text))
                if text.text(crate::Language::English) == "Running · Minecraft PID 42"
                    && text.text(crate::Language::Japanese) == "実行中 · Minecraft PID 42"
        ));
    }

    #[test]
    fn pack_execution_events_keep_their_request_identity() -> anyhow::Result<()> {
        use block_launcher::executor::ExecutionEvent;
        let (sender, mut receiver) = tokio::sync::mpsc::channel(2);
        let request = uuid::Uuid::new_v4();
        let sender = super::EventSender::from(sender).for_pack(request);
        super::forward_event(
            &sender,
            ExecutionEvent::Stage {
                name: "pack stage".into(),
            },
        );
        super::forward_event(
            &sender,
            ExecutionEvent::CaptureFailed {
                message: String::from("pack log"),
            },
        );
        for expected in ["pack stage", "pack log"] {
            let super::Message::ForPack {
                request: actual,
                message,
            } = receiver.try_recv()?
            else {
                anyhow::bail!("pack event lost its request identity");
            };
            assert_eq!(actual, request);
            match *message {
                super::Message::Status(text) => {
                    assert_eq!(text.text(crate::Language::English), expected);
                }
                super::Message::Log(line) => assert_eq!(line, expected),
                _ => anyhow::bail!("unexpected forwarded pack event"),
            }
        }
        Ok(())
    }

    #[test]
    fn provider_persistence_preserves_drafts_duplicates_links_and_corrupt_files()
    -> anyhow::Result<()> {
        let root = tempfile::tempdir()?;
        let provider = crate::providers::fixture_provider(false)?;
        super::persist_provider(root.path(), None, &provider)?;
        assert_eq!(super::load_providers(root.path())?, vec![provider.clone()]);
        let original_bytes = std::fs::read(root.path().join(crate::global_config::FILE))?;
        let mut duplicate = provider.clone();
        duplicate.id = uuid::Uuid::new_v4();
        assert!(super::persist_provider(root.path(), None, &duplicate).is_err());
        assert_eq!(
            std::fs::read(root.path().join(crate::global_config::FILE))?,
            original_bytes
        );
        let mut account = super::offline_account("Player")?;
        account.provider = block_auth::AccountProvider::Authlib;
        account.authlib = Some(block_auth::AuthlibAccount {
            provider_id: provider.id,
            login: "fixture-user".into(),
        });
        super::save_accounts(root.path(), &[account])?;
        assert!(super::delete_provider(root.path(), provider.id).is_err());
        let mut moved = crate::providers::fixture_provider(true)?;
        moved.id = provider.id;
        assert!(super::persist_provider(root.path(), Some(&provider), &moved).is_err());
        let mut renamed = provider.clone();
        renamed.name = "Renamed community".into();
        super::persist_provider(root.path(), Some(&provider), &renamed)?;
        assert!(super::persist_provider(root.path(), Some(&provider), &provider).is_err());
        assert_eq!(super::load_providers(root.path())?, vec![renamed]);
        super::save_accounts(root.path(), &[])?;
        assert!(super::delete_provider(root.path(), provider.id)?.is_empty());
        std::fs::write(
            root.path().join(crate::global_config::FILE),
            b"broken cache",
        )?;
        assert!(super::load_providers(root.path()).is_err());
        assert!(super::persist_provider(root.path(), None, &provider).is_err());
        assert_eq!(
            std::fs::read(root.path().join(crate::global_config::FILE))?,
            b"broken cache"
        );
        Ok(())
    }

    #[test]
    fn offline_identity_matches_java_and_rejects_invalid_or_colliding_metadata()
    -> anyhow::Result<()> {
        let steve = super::offline_account("Steve")?;
        assert_eq!(
            steve.reference.player_id.simple().to_string(),
            "5627dd98e6be3c21b8a8e92344183641"
        );
        assert_ne!(steve.reference, super::offline_account("steve")?.reference);
        assert!(steve.client_id.is_empty() && steve.credential_ref.is_empty());
        for name in [
            "",
            "bad name",
            "name-with-dash",
            "中文",
            "abcdefghijklmnopq",
            "line\n",
        ] {
            assert!(super::offline_account(name).is_err(), "{name:?}");
        }
        let alex = super::offline_account("Alex_123")?;
        let (accounts, existed) = super::merge_signed_in_account(vec![steve.clone()], &alex)?;
        assert!(!existed);
        let (accounts, existed) = super::merge_signed_in_account(accounts, &steve)?;
        assert!(existed);
        assert_eq!(accounts.len(), 2);
        let mut microsoft = steve.clone();
        microsoft.provider = block_auth::AccountProvider::Microsoft;
        microsoft.credential_ref = "synthetic-keychain-reference".into();
        assert!(super::merge_signed_in_account(vec![microsoft], &steve).is_err());
        Ok(())
    }

    #[test]
    fn offline_identity_persists_reopens_and_removes_without_a_credential_store()
    -> anyhow::Result<()> {
        let root = tempfile::tempdir()?;
        let runtime = std::sync::Arc::new(
            tokio::runtime::Builder::new_multi_thread()
                .worker_threads(2)
                .enable_all()
                .build()?,
        );
        let (sender, mut receiver) = tokio::sync::mpsc::channel(32);
        let engine = super::Engine {
            runtime: runtime.clone(),
            sender: sender.into(),
            root: root.path().to_owned(),
            prepared_sign_in: Default::default(),
            pending_authlib: Default::default(),
            prepared_authlib: Default::default(),
        };
        let account = super::offline_account("Local_Player")?;
        let finish = |receiver: &mut tokio::sync::mpsc::Receiver<super::Message>| {
            runtime.block_on(async {
                tokio::time::timeout(Duration::from_secs(3), async {
                    while let Some(message) = receiver.recv().await {
                        if let super::Message::Finished(result) = message {
                            return result.map_err(anyhow::Error::msg);
                        }
                    }
                    anyhow::bail!("The account operation ended without completion")
                })
                .await?
            })
        };
        engine.save_offline_account(account.clone());
        finish(&mut receiver)?;
        assert_eq!(super::load_accounts(root.path())?, vec![account.clone()]);
        engine.save_offline_account(account.clone());
        finish(&mut receiver)?;
        assert_eq!(super::load_accounts(root.path())?.len(), 1);
        let original = std::fs::read(root.path().join(crate::global_config::FILE))?;
        let mut forged = account.clone();
        forged.client_id = "must-not-be-treated-as-microsoft".into();
        engine.save_offline_account(forged);
        assert!(finish(&mut receiver).is_err());
        assert_eq!(
            std::fs::read(root.path().join(crate::global_config::FILE))?,
            original
        );
        engine.sign_out(account.clone());
        finish(&mut receiver)?;
        assert!(super::load_accounts(root.path())?.is_empty());
        std::fs::write(root.path().join(crate::global_config::FILE), b"corrupt")?;
        engine.save_offline_account(account);
        assert!(finish(&mut receiver).is_err());
        assert_eq!(
            std::fs::read(root.path().join(crate::global_config::FILE))?,
            b"corrupt"
        );
        Ok(())
    }

    #[test]
    fn observer_restores_an_old_active_session_after_more_than_128_finished_runs()
    -> anyhow::Result<()> {
        use block_launcher::{
            crash::CrashContext,
            session_host::{RunRecord, RunState},
        };

        let directory = tempfile::tempdir()?;
        let id = |index| format!("00000000-0000-4000-8000-{index:012x}");
        let active_id = id(1);
        let template = RunRecord {
            schema_version: 2,
            context: CrashContext {
                run_id: active_id.clone(),
                instance_id: "instance".into(),
                instance_name: "Older game".into(),
                minecraft_version: "1.20.6".into(),
                loader: None,
            },
            game_directory: directory.path().join("game"),
            supervisor_pid: None,
            java_pid: None,
            state: RunState::Running,
            outcome: None,
            status: "Running".into(),
            revision: 1,
            recent_output: Vec::new(),
            capture_warnings: Vec::new(),
            started_at_unix_ms: 1,
            finished_at_unix_ms: None,
        };
        for index in 1_u64..=130 {
            let mut record = template.clone();
            record.context.run_id = id(index);
            record.started_at_unix_ms = index;
            if index > 1 {
                record.state = RunState::Finished;
                record.finished_at_unix_ms = Some(index + 1);
            }
            let path = directory.path().join("sessions").join(id(index));
            std::fs::create_dir_all(&path)?;
            std::fs::write(path.join("session.json"), serde_json::to_vec(&record)?)?;
        }
        let (engine, mut receiver) = super::Engine::with_root(directory.path().to_path_buf())?;
        let (finished, active) = engine.runtime.block_on(async {
            tokio::time::timeout(Duration::from_secs(3), async {
                let mut finished = Vec::new();
                while let Some(message) = receiver.recv().await {
                    if let super::Message::Session(record) = message {
                        if record.context.run_id == active_id {
                            return Ok::<_, anyhow::Error>((finished, record));
                        }
                        if !record.is_active() {
                            finished.push(record.context.run_id);
                        }
                    }
                }
                anyhow::bail!("session observer closed before restoring the active run")
            })
            .await
        })??;
        assert!(active.is_active());
        assert_eq!(active.started_at_unix_ms, 1);
        assert_eq!(finished.len(), 128);
        assert!(
            !finished.contains(&id(2)),
            "Only terminal history may be capped"
        );
        Ok(())
    }

    #[tokio::test]
    async fn observer_refreshes_catalog_after_preflight_but_not_output_revisions()
    -> anyhow::Result<()> {
        use block_launcher::{catalog::Catalog, crash::CrashContext};

        for states in [
            vec![super::RunState::Running, super::RunState::Finished],
            vec![super::RunState::Finished],
        ] {
            let directory = tempfile::tempdir()?;
            let catalog = Catalog::open(directory.path())?;
            let instance =
                catalog.create_instance("Before preflight".into(), "1.20.6".into(), None, None)?;
            let (sender, mut receiver) = tokio::sync::mpsc::channel(16);
            let sender = super::EventSender::from(sender);
            let mut seen = std::collections::HashMap::new();
            let mut record = super::RunRecord {
                schema_version: 2,
                context: CrashContext {
                    run_id: uuid::Uuid::new_v4().to_string(),
                    instance_id: instance.id.clone(),
                    instance_name: instance.name.clone(),
                    minecraft_version: "1.20.6".into(),
                    loader: None,
                },
                game_directory: instance.game_directory.clone(),
                supervisor_pid: None,
                java_pid: None,
                state: super::RunState::Preparing,
                outcome: None,
                status: "Preparing".into(),
                revision: 1,
                recent_output: Vec::new(),
                capture_warnings: Vec::new(),
                started_at_unix_ms: 1,
                finished_at_unix_ms: None,
            };
            assert!(
                super::publish_session(directory.path(), &sender, &mut seen, record.clone()).await
            );
            assert!(matches!(
                receiver.recv().await,
                Some(super::Message::Session(_))
            ));
            assert!(receiver.try_recv().is_err());
            for state in states {
                let mut configuration =
                    block_launcher::catalog::InstanceConfiguration::from(&instance);
                configuration.name = format!("Observed {state:?}");
                catalog.save_instance(&instance.id, configuration.clone())?;
                record.state = state;
                record.revision += 1;
                assert!(
                    super::publish_session(directory.path(), &sender, &mut seen, record.clone())
                        .await
                );
                let Some(super::Message::Catalog(Ok(snapshot))) = receiver.recv().await else {
                    anyhow::bail!("preflight transition did not refresh the catalog");
                };
                assert_eq!(snapshot.selection(&instance.id)?.0.name, configuration.name);
                assert!(matches!(
                    receiver.recv().await,
                    Some(super::Message::Session(_))
                ));
                record.revision += 1;
                record.recent_output.push("another line".into());
                assert!(
                    super::publish_session(directory.path(), &sender, &mut seen, record.clone())
                        .await
                );
                assert!(matches!(
                    receiver.recv().await,
                    Some(super::Message::Session(_))
                ));
                assert!(receiver.try_recv().is_err());
            }
        }
        Ok(())
    }

    #[test]
    fn online_provider_rejects_expiry_before_command_binding() -> anyhow::Result<()> {
        let game = OfflineSession::Offline {
            username: "Synthetic".into(),
        }
        .session()?;
        let provider = super::OnlineSession {
            game,
            expires_at: SystemTime::now() + Duration::from_secs(15),
        };
        assert!(provider.session().is_err());
        let valid = super::OnlineSession {
            game: provider.game,
            expires_at: SystemTime::now() + Duration::from_secs(300),
        };
        assert!(valid.session().is_ok());
        Ok(())
    }

    #[test]
    fn account_metadata_is_atomic_and_corruption_is_not_reset() -> anyhow::Result<()> {
        let root = tempfile::tempdir()?;
        assert_eq!(super::load_accounts(root.path())?, Vec::new());
        let account = block_auth::Account {
            reference: block_auth::AccountRef {
                player_id: "00000000-0000-4000-8000-000000000001".parse()?,
            },
            provider: block_auth::AccountProvider::Microsoft,
            player_name: "Synthetic".into(),
            client_id: "synthetic-public-client".into(),
            credential_ref: "synthetic-store-reference".into(),
            authlib: None,
        };
        super::save_accounts(root.path(), std::slice::from_ref(&account))?;
        assert_eq!(super::load_accounts(root.path())?, vec![account]);
        super::save_accounts(root.path(), &[])?;
        assert_eq!(super::load_accounts(root.path())?, Vec::new());
        std::fs::write(
            root.path().join(crate::global_config::FILE),
            b"invalid catalog",
        )?;
        assert!(super::load_accounts(root.path()).is_err());
        assert_eq!(
            std::fs::read(root.path().join(crate::global_config::FILE))?,
            b"invalid catalog"
        );
        Ok(())
    }
    #[test]
    fn account_registration_changes_cannot_replace_metadata_and_orphan_old_credentials()
    -> anyhow::Result<()> {
        let old = block_auth::Account {
            reference: block_auth::AccountRef {
                player_id: "00000000-0000-4000-8000-000000000001".parse()?,
            },
            provider: block_auth::AccountProvider::Microsoft,
            player_name: "BeforeRename".into(),
            client_id: "old-public-client".into(),
            credential_ref: "old-store-reference".into(),
            authlib: None,
        };
        let mut renamed = old.clone();
        renamed.player_name = "AfterRename".into();
        let (accounts, existed) = super::merge_signed_in_account(vec![old.clone()], &renamed)?;
        assert!(existed);
        assert_eq!(accounts, vec![renamed.clone()]);
        renamed.client_id = "new-public-client".into();
        renamed.credential_ref = "new-store-reference".into();
        assert!(super::merge_signed_in_account(vec![old], &renamed).is_err());
        let (accounts, existed) = super::merge_signed_in_account(Vec::new(), &renamed)?;
        assert!(!existed);
        assert_eq!(accounts, vec![renamed]);
        Ok(())
    }
    #[test]
    fn authlib_confirmation_fetches_and_decodes_the_verified_characters_skin() -> anyhow::Result<()>
    {
        use tokio::io::{AsyncReadExt as _, AsyncWriteExt as _};

        let directory = tempfile::tempdir()?;
        let (_, runtime, _) = fixture_engine(directory.path())?;
        runtime.block_on(async {
            let listener = tokio::net::TcpListener::bind("127.0.0.1:0").await?;
            let origin = format!("http://{}", listener.local_addr()?);
            let mut provider = crate::providers::fixture_provider(true)?;
            provider.api_url = format!("{origin}/api/");
            provider.metadata.icon_url = format!("{origin}/favicon.ico");
            provider.metadata.skin_domains = vec!["127.0.0.1".into()];
            let mut metadata: serde_json::Value = serde_json::from_str(&provider.metadata_json)?;
            metadata["skinDomains"] = serde_json::json!(["127.0.0.1"]);
            provider.metadata_json = metadata.to_string();
            let auth = block_auth::AuthlibAuth::new(&provider)?;
            let account = super::offline_account("Selected")?;
            let id = account.reference.player_id;
            let texture = serde_json::json!({"textures":{"SKIN":{"url":format!("{origin}/chosen.png")}}});
            // TOML is the product's config format; the public texture property is base64 JSON.
            let encoded = encode_fixture_texture(texture.to_string().as_bytes());
            let profile = serde_json::json!({
                "id": id.simple().to_string(),
                "properties": [{"name": "textures", "value": encoded}],
            })
            .to_string();
            let mut png = std::io::Cursor::new(Vec::new());
            image::RgbaImage::from_pixel(64, 64, image::Rgba([32, 97, 184, 255]))
                .write_to(&mut png, image::ImageFormat::Png)?;
            let png = png.into_inner();
            let expected = png.clone();
            let server = tokio::spawn(async move {
                for (path, content_type, body) in [
                    (format!("/api/sessionserver/session/minecraft/profile/{}", id.simple()), "application/json", profile.into_bytes()),
                    ("/chosen.png".into(), "image/png", png),
                ] {
                    let (mut stream, _) = listener.accept().await?;
                    let mut request = Vec::new();
                    while !request.ends_with(b"\r\n\r\n") {
                        request.push(stream.read_u8().await?);
                        anyhow::ensure!(request.len() <= 8192, "oversized fixture request");
                    }
                    let request = std::str::from_utf8(&request)?;
                    assert!(request.starts_with(&format!("GET {path} HTTP/")));
                    assert!(!request.to_ascii_lowercase().contains("authorization:"));
                    let headers = format!("HTTP/1.1 200 OK\r\nConnection: close\r\nContent-Type: {content_type}\r\nContent-Length: {}\r\n\r\n", body.len());
                    stream.write_all(headers.as_bytes()).await?;
                    stream.write_all(&body).await?;
                }
                Ok::<_, anyhow::Error>(())
            });
            let result = super::authlib_confirmation_skin(
                directory.path(), &auth, &provider, &account, &block_launcher::CancellationToken::new(),
            ).await.context("confirmation must receive the provider's PNG")?;
            tokio::time::timeout(Duration::from_secs(5), server).await???;
            assert_eq!(result.bytes, expected);
            assert!(crate::components::AccountAvatar::from_skin(result).is_some());
            Ok(())
        })
    }

    fn encode_fixture_texture(input: &[u8]) -> String {
        const ALPHABET: &[u8; 64] =
            b"ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/";
        let mut result = String::new();
        for chunk in input.chunks(3) {
            let [a, b, c] = [
                chunk[0],
                *chunk.get(1).unwrap_or(&0),
                *chunk.get(2).unwrap_or(&0),
            ];
            result.push(char::from(ALPHABET[usize::from(a >> 2)]));
            result.push(char::from(ALPHABET[usize::from((a & 3) << 4 | b >> 4)]));
            result.push(if chunk.len() > 1 {
                char::from(ALPHABET[usize::from((b & 15) << 2 | c >> 6)])
            } else {
                '='
            });
            result.push(if chunk.len() > 2 {
                char::from(ALPHABET[usize::from(c & 63)])
            } else {
                '='
            });
        }
        result
    }

    #[test]
    fn external_password_exchange_rechecks_the_exact_provider_address_before_io()
    -> anyhow::Result<()> {
        let directory = tempfile::tempdir()?;
        let listener = std::net::TcpListener::bind("127.0.0.1:0")?;
        listener.set_nonblocking(true)?;
        let mut provider = crate::providers::fixture_provider(true)?;
        provider.api_url = format!("http://{}/api/", listener.local_addr()?);
        provider.metadata.icon_url = format!("http://{}/favicon.ico", listener.local_addr()?);
        provider.validate()?;
        super::save_providers(directory.path(), &[provider.clone()])?;
        let (engine, mut receiver) = super::Engine::with_root(directory.path().into())?;
        engine.sign_in_authlib(
            provider.id,
            "https://old.example.test/api/".into(),
            "User".into(),
            block_auth::SecretString::new("SYNTHETIC_PASSWORD".into()),
            block_launcher::CancellationToken::new(),
        );
        let message = engine.runtime.block_on(async {
            tokio::time::timeout(Duration::from_secs(3), receiver.recv()).await
        })?;
        assert!(
            matches!(message,Some(super::Message::Finished(Err(error))) if error.contains("provider changed before sign-in")&&!error.contains("SYNTHETIC_PASSWORD"))
        );
        assert!(
            listener
                .accept()
                .is_err_and(|error| error.kind() == std::io::ErrorKind::WouldBlock)
        );
        assert!(super::load_accounts(directory.path())?.is_empty());
        Ok(())
    }

    #[test]
    fn corrupt_account_metadata_blocks_oauth_before_any_browser_or_credential_operation()
    -> anyhow::Result<()> {
        let directory = tempfile::tempdir()?;
        std::fs::write(
            directory.path().join(crate::global_config::FILE),
            b"corrupt account document",
        )?;
        let runtime = std::sync::Arc::new(
            tokio::runtime::Builder::new_multi_thread()
                .worker_threads(1)
                .enable_all()
                .build()?,
        );
        let (sender, mut receiver) = tokio::sync::mpsc::channel(8);
        let engine = super::Engine {
            runtime: runtime.clone(),
            sender: sender.into(),
            root: directory.path().to_owned(),
            prepared_sign_in: Default::default(),
            pending_authlib: Default::default(),
            prepared_authlib: Default::default(),
        };
        engine.sign_in(block_launcher::CancellationToken::new(), false);
        let message = runtime.block_on(async {
            tokio::time::timeout(Duration::from_secs(3), receiver.recv()).await
        })?;
        assert!(
            matches!(message, Some(super::Message::Finished(Err(error))) if error.contains("Saved account metadata could not be read"))
        );
        assert_eq!(
            std::fs::read(directory.path().join(crate::global_config::FILE))?,
            b"corrupt account document"
        );
        Ok(())
    }

    #[test]
    fn new_game_settings_reach_the_instance_without_changing_existing_games() -> anyhow::Result<()>
    {
        use super::GameDefaults;
        use block_launcher::{CancellationToken, catalog::Catalog, recipe::RuntimeSelection};
        let root = tempfile::tempdir()?;
        let catalog = Catalog::open(root.path())?;
        let existing = catalog.create_instance("Existing".into(), "26.3".into(), None, None)?;
        let runtime = std::sync::Arc::new(
            tokio::runtime::Builder::new_multi_thread()
                .worker_threads(1)
                .enable_all()
                .build()?,
        );
        let (sender, mut receiver) = tokio::sync::mpsc::channel(32);
        let engine = super::Engine {
            runtime: runtime.clone(),
            sender: sender.into(),
            root: root.path().to_owned(),
            prepared_sign_in: Default::default(),
            pending_authlib: Default::default(),
            prepared_authlib: Default::default(),
        };
        let java = std::env::current_exe()?;
        let defaults = GameDefaults {
            memory_mib: 4096,
            java: java.display().to_string(),
            jvm_arguments: "-Dlabel=\"My world\"".into(),
            width: 1600,
            height: 900,
            fullscreen: true,
            show_snapshots: true,
        };
        let cancel = CancellationToken::new();
        cancel.cancel(); // Test instance creation, with installation prevented from networking.
        engine.create_instance_configured(
            None,
            "Configured".into(),
            "26.3".into(),
            None,
            None,
            None,
            defaults,
            None,
            cancel,
        );
        let instance_id = runtime.block_on(async {
            tokio::time::timeout(Duration::from_secs(3), async {
                while let Some(message) = receiver.recv().await {
                    if let super::Message::Created { instance, .. } = message {
                        return Ok::<_, anyhow::Error>(instance);
                    }
                }
                anyhow::bail!("instance creation did not report a saved instance")
            })
            .await
        })??;
        let state = catalog.snapshot()?;
        let (saved, _) = state.selection(&instance_id)?;
        assert_eq!(saved.memory_mib, 4096);
        assert!(matches!(&saved.runtime, RuntimeSelection::Local { java: path } if path == &java));
        assert_eq!(saved.jvm_args, ["-Dlabel=My world"]);
        assert_eq!(
            saved.launch_game_args(),
            ["--width", "1600", "--height", "900", "--fullscreen"]
        );
        assert_eq!(
            state.selection(&existing.id)?.0.memory_mib,
            existing.memory_mib
        );
        assert_eq!(
            state.selection(&existing.id)?.0.game_args,
            existing.game_args
        );
        Ok(())
    }

    #[test]
    fn selected_loader_reaches_atomic_creation_instead_of_falling_back_to_vanilla()
    -> anyhow::Result<()> {
        let root = tempfile::tempdir()?;
        let runtime = std::sync::Arc::new(
            tokio::runtime::Builder::new_multi_thread()
                .worker_threads(1)
                .enable_all()
                .build()?,
        );
        let (sender, mut receiver) = tokio::sync::mpsc::channel(32);
        let engine = super::Engine {
            runtime: runtime.clone(),
            sender: sender.into(),
            root: root.path().into(),
            prepared_sign_in: Default::default(),
            pending_authlib: Default::default(),
            prepared_authlib: Default::default(),
        };
        for (kind, version, minecraft) in [
            (super::LoaderKind::Fabric, "0.16.14", "1.20.6"),
            (super::LoaderKind::Quilt, "0.29.2", "1.20.6"),
            (super::LoaderKind::NeoForge, "21.1.219", "1.21.1"),
            (super::LoaderKind::Forge, "1.20.1-47.4.13", "1.20.1"),
        ] {
            let cancel = super::CancellationToken::new();
            cancel.cancel();
            engine.create_instance_configured(
                None,
                kind.name().into(),
                minecraft.into(),
                None,
                Some((kind.clone(), version.into())),
                None,
                super::GameDefaults::default(),
                None,
                cancel,
            );
            let selected = runtime.block_on(async {
                tokio::time::timeout(Duration::from_secs(5), async {
                    let mut selected = None;
                    while let Some(message) = receiver.recv().await {
                        match message {
                            super::Message::Created { instance: id, .. } => selected = Some(id),
                            super::Message::Finished(result) => {
                                assert!(result.is_err());
                                return selected
                                    .ok_or_else(|| anyhow::anyhow!("Missing saved instance"));
                            }
                            _ => {}
                        }
                    }
                    anyhow::bail!("Creation channel closed")
                })
                .await
            })??;
            let state = super::Catalog::open(root.path())?.snapshot()?;
            let (instance, target) = state.selection(&selected)?;
            assert_eq!(instance.minecraft_version, minecraft);
            assert_eq!(
                instance.target_id,
                format!("{}-{version}", kind.name().to_lowercase())
            );
            assert_eq!(target.kind, kind);
            assert_eq!(target.loader_version.as_deref(), Some(version));
            assert!(matches!(
                target.status,
                block_launcher::catalog::InstallStatus::Failed { .. }
            ));
        }
        Ok(())
    }

    #[test]
    fn saved_network_settings_route_version_metadata_through_a_real_loopback_proxy()
    -> anyhow::Result<()> {
        use tokio::io::{AsyncReadExt as _, AsyncWriteExt as _};
        let runtime = tokio::runtime::Builder::new_current_thread()
            .enable_all()
            .build()?;
        let root = tempfile::tempdir()?;
        runtime.block_on(async {
            let proxy = tokio::net::TcpListener::bind("127.0.0.1:0").await?;
            let origin = tokio::net::TcpListener::bind("127.0.0.1:0").await?;
            let url = format!("http://{}/index.json", origin.local_addr()?);
            let mut preferences = super::Preferences::default();
            preferences.downloads.max_concurrent = 3;
            preferences.downloads.max_retries = 0;
            preferences.downloads.proxy = block_launcher::ProxyMode::Http {
                url: format!("http://{}", proxy.local_addr()?),
            };
            preferences.save(root.path())?;
            let (sender, _receiver) = tokio::sync::mpsc::channel(2);
            assert_eq!(
                super::library(root.path().to_owned(), &sender.into())
                    .await?
                    .download_options(),
                &preferences.downloads
            );
            let server = tokio::spawn(async move {
                let (mut stream, _) = proxy.accept().await?;
                let mut bytes = [0; 4096];
                let length = stream.read(&mut bytes).await?;
                let request = String::from_utf8_lossy(&bytes[..length]).into_owned();
                let body = br#"{"latest":{"release":"test","snapshot":"test"},"versions":[]}"#;
                let header = format!(
                    "HTTP/1.1 200 OK\r\nContent-Length: {}\r\nConnection: close\r\n\r\n",
                    body.len()
                );
                stream.write_all(header.as_bytes()).await?;
                stream.write_all(body).await?;
                Ok::<_, anyhow::Error>(request)
            });
            let versions = tokio::time::timeout(
                Duration::from_secs(2),
                super::version_index(root.path().to_owned(), &url),
            )
            .await??;
            assert_eq!(versions.len(), 0);
            assert!(server.await??.starts_with(&format!("GET {url} HTTP/1.1")));
            assert!(
                tokio::time::timeout(Duration::from_millis(30), origin.accept())
                    .await
                    .is_err()
            );
            Ok::<_, anyhow::Error>(())
        })
    }

    pub(super) fn fixture_engine(
        root: &std::path::Path,
    ) -> anyhow::Result<(
        super::Engine,
        std::sync::Arc<tokio::runtime::Runtime>,
        tokio::sync::mpsc::Receiver<super::Message>,
    )> {
        let runtime = std::sync::Arc::new(
            tokio::runtime::Builder::new_multi_thread()
                .worker_threads(1)
                .enable_all()
                .build()?,
        );
        let (sender, receiver) = tokio::sync::mpsc::channel(64);
        let engine = super::Engine {
            runtime: runtime.clone(),
            sender: sender.into(),
            root: root.to_owned(),
            prepared_sign_in: Default::default(),
            pending_authlib: Default::default(),
            prepared_authlib: Default::default(),
        };
        Ok((engine, runtime, receiver))
    }

    fn import_candidate(
        id: &str,
        name: &str,
        version: &str,
        path: &std::path::Path,
    ) -> block_launcher::game_import::GameCandidate {
        block_launcher::game_import::GameCandidate {
            id: id.into(),
            source: block_launcher::game_import::SourceKind::AdjacentMinecraft,
            source_root: path.to_owned(),
            name: name.into(),
            resource_directory: path.to_owned(),
            version_id: Some(version.into()),
            data: block_launcher::game_import::GameDataEvidence::Unknown,
            configured_version: Some(version.into()),
            minecraft_version: Some(version.into()),
            loader: Some(block_launcher::game_import::DetectedLoader {
                kind: block_launcher::game_import::LoaderKind::Vanilla,
                version: None,
            }),
            latest_release: None,
            latest_snapshot: None,
            importable: true,
            unsupported_reason: None,
            metadata_warning: None,
        }
    }

    fn reviewed_import_candidate(
        name: &str,
        path: &std::path::Path,
    ) -> anyhow::Result<block_launcher::game_import::GameCandidate> {
        use block_launcher::game_import::{DiscoveryRoots, LocalVersion, discover};
        let mut report = discover(&DiscoveryRoots {
            adjacent_minecraft: Some(path.to_owned()),
            official_launcher: None,
        });
        let [candidate] = report.candidates.as_mut_slice() else {
            anyhow::bail!("Expected one discovered registration fixture: {report:?}");
        };
        anyhow::ensure!(
            candidate.importable && matches!(candidate.version_id, Some(LocalVersion::Reviewed(_))),
            "Fixture discovery did not produce a reviewed candidate: {candidate:?}"
        );
        candidate.name = name.into();
        report
            .candidates
            .pop()
            .context("Missing discovered candidate")
    }

    fn import_selection(
        candidate: block_launcher::game_import::GameCandidate,
    ) -> block_launcher::game_import::ImportSelection {
        block_launcher::game_import::ImportSelection {
            game_directory: candidate.resource_directory.clone(),
            candidate,
            data_policy: block_launcher::catalog::DataPolicy::Shared,
        }
    }

    fn seed_import_source(
        path: &std::path::Path,
        version: &str,
        marker: &str,
    ) -> anyhow::Result<()> {
        let directory = path.join("versions").join(version);
        std::fs::create_dir_all(&directory)?;
        std::fs::write(
            directory.join(format!("{version}.json")),
            serde_json::to_vec(&serde_json::json!({
                "id": version, "mainClass": "net.minecraft.client.main.Main", "type": "release"
            }))?,
        )?;
        std::fs::create_dir_all(path.join("saves/Synthetic World"))?;
        std::fs::create_dir_all(path.join("config"))?;
        for file in [
            "options.txt",
            "saves/Synthetic World/level.dat",
            "config/settings.toml",
        ] {
            std::fs::write(path.join(file), marker)?;
        }
        Ok(())
    }

    #[test]
    fn game_wizard_imports_commit_independently_without_changing_recent_versions()
    -> anyhow::Result<()> {
        let root = tempfile::tempdir()?;
        let data_root = root.path().join("block");
        let one = root.path().join("source-one");
        let three = root.path().join("source-three");
        seed_import_source(&one, "1.20.1", "one")?;
        seed_import_source(&three, "1.21.1", "three")?;
        let before_one = import_source_tree(&one)?;
        let before_three = import_source_tree(&three)?;
        let first = reviewed_import_candidate("Imported One", &one)?;
        let first_id = first.id.clone();
        let mut failed = first.clone();
        failed.id = "failed".into();
        failed.importable = false;
        failed.unsupported_reason = Some("synthetic unsupported fixture".into());
        let stale = import_candidate("stale", "Stale", "1.20.1", &root.path().join("removed"));
        let third = reviewed_import_candidate("Imported Three", &three)?;
        let third_id = third.id.clone();
        let (engine, runtime, mut receiver) = fixture_engine(&data_root)?;
        super::Preferences::record_created_version(&data_root, "1.21.4")?;
        let request = uuid::Uuid::new_v4();
        engine.import_games(
            request,
            vec![first, failed, stale, third]
                .into_iter()
                .map(import_selection)
                .collect(),
            super::GameDefaults::default(),
            super::CancellationToken::new(),
        );
        let (successes, failures) = runtime.block_on(async {
            tokio::time::timeout(Duration::from_secs(5), async {
                let mut successes = Vec::new();
                let mut failures = Vec::new();
                while let Some(message) = receiver.recv().await {
                    match message {
                        super::Message::GameImported {
                            request: got,
                            candidate,
                            result,
                        } if got == request => match result {
                            Ok(instance) => successes.push((candidate, instance)),
                            Err(error) => failures.push((candidate, error)),
                        },
                        super::Message::GameImportFinished { request: got } if got == request => {
                            return Ok::<_, anyhow::Error>((successes, failures));
                        }
                        _ => {}
                    }
                }
                anyhow::bail!("import did not finish")
            })
            .await
        })??;
        assert_eq!(successes.len(), 2, "{failures:?}");
        assert_eq!(failures.len(), 2);
        assert_eq!(failures[0].0, "failed");
        assert!(failures[0].1.contains("synthetic unsupported fixture"));
        assert_eq!(failures[1].0, "stale");
        assert!(!failures[1].1.is_empty());
        assert_eq!(
            super::Preferences::load(&data_root)?.recent_minecraft_versions,
            ["1.21.4"]
        );
        let state = super::Catalog::open(&data_root)?.snapshot()?;
        assert_eq!(state.instances.len(), 2);
        for (candidate, id) in successes {
            let (source, name, version) = match candidate.as_str() {
                id if id == first_id => (&one, "Imported One", "1.20.1"),
                id if id == third_id => (&three, "Imported Three", "1.21.1"),
                _ => anyhow::bail!("unexpected candidate"),
            };
            let (instance, target) = state.selection(&id)?;
            assert_eq!(instance.name, name);
            assert_eq!(instance.minecraft_version, version);
            assert_eq!(instance.resource_directory, source.canonicalize()?);
            assert_eq!(instance.game_directory, source.canonicalize()?);
            assert_eq!(
                instance.data_policy,
                block_launcher::catalog::DataPolicy::Shared
            );
            assert_eq!(
                instance.ownership,
                block_launcher::catalog::InstanceOwnership::Registered
            );
            assert!(matches!(
                target.source,
                block_launcher::catalog::TargetSource::Existing { .. }
            ));
            assert!(matches!(
                target.status,
                block_launcher::catalog::InstallStatus::Pending
            ));
            assert_eq!(instance.targets.len(), 1);
        }
        assert_eq!(import_source_tree(&one)?, before_one);
        assert_eq!(import_source_tree(&three)?, before_three);
        Ok(())
    }

    #[test]
    fn invalid_or_cancelled_registration_preserves_source_and_catalog() -> anyhow::Result<()> {
        let root = tempfile::tempdir()?;
        let source = root.path().join("source");
        seed_import_source(&source, "1.20.1", "original")?;
        let before = import_source_tree(&source)?;
        let data_root = root.path().join("block");
        let candidate = import_candidate("game", "Game", "1.20.1", &source);
        let cancel = super::CancellationToken::new();
        cancel.cancel();
        let error = super::register_selection(
            &data_root,
            import_selection(candidate.clone()),
            super::GameDefaults::default(),
            &cancel,
        )
        .err()
        .context("cancelled registration accepted")?;
        assert!(error.to_string().contains("cancelled"));
        let mut invalid = candidate.clone();
        invalid.importable = false;
        invalid.unsupported_reason = Some("unsupported fixture".into());
        let error = super::register_selection(
            &data_root,
            import_selection(invalid),
            super::GameDefaults::default(),
            &super::CancellationToken::new(),
        )
        .err()
        .context("unsupported candidate accepted")?;
        assert!(error.to_string().contains("unsupported fixture"));
        let mut missing = candidate.clone();
        missing.minecraft_version = None;
        assert!(
            super::register_selection(
                &data_root,
                import_selection(missing),
                super::GameDefaults::default(),
                &super::CancellationToken::new()
            )
            .is_err()
        );
        let mut selection = import_selection(candidate.clone());
        selection.game_directory = source.join("options.txt");
        assert!(
            super::register_selection(
                &data_root,
                selection,
                super::GameDefaults::default(),
                &super::CancellationToken::new()
            )
            .is_err()
        );
        assert!(
            super::Catalog::open(&data_root)?
                .snapshot()?
                .instances
                .is_empty()
        );
        assert_eq!(import_source_tree(&source)?, before);
        Ok(())
    }

    #[test]
    fn registration_save_failure_preserves_unsupported_catalog_and_source() -> anyhow::Result<()> {
        let temp = tempfile::tempdir()?;
        let source = temp.path().join("source");
        seed_import_source(&source, "1.20.1", "original")?;
        let before = import_source_tree(&source)?;
        let root = temp.path().join("block");
        std::fs::create_dir(&root)?;
        let config = b"[catalog]\nschema_version = 1\n";
        std::fs::write(root.join("block.toml"), config)?;
        assert!(
            super::register_selection(
                &root,
                import_selection(import_candidate("game", "Game", "1.20.1", &source)),
                super::GameDefaults::default(),
                &super::CancellationToken::new()
            )
            .is_err()
        );
        assert_eq!(std::fs::read(root.join("block.toml"))?, config);
        assert_eq!(import_source_tree(&source)?, before);
        Ok(())
    }

    #[test]
    fn registered_instance_edit_preserves_extras_account_and_selected_location()
    -> anyhow::Result<()> {
        let temp = tempfile::tempdir()?;
        let source = temp.path().join("source");
        seed_import_source(&source, "1.20.1", "original")?;
        let root = temp.path().join("block");
        let candidate = reviewed_import_candidate("Game", &source)?;
        let game_directory = candidate.data_directory(super::DataPolicy::Isolated)?;
        let saved = super::register_selection(
            &root,
            block_launcher::game_import::ImportSelection {
                candidate,
                data_policy: super::DataPolicy::Isolated,
                game_directory: game_directory.clone(),
            },
            super::GameDefaults::default(),
            &super::CancellationToken::new(),
        )?;
        let before = import_source_tree(&source)?;
        let (engine, runtime, mut receiver) = fixture_engine(&root)?;
        engine.save_instance(
            saved.id.clone(),
            super::InstanceDraftValues {
                name: "Edited".into(),
                defaults: super::GameDefaults {
                    memory_mib: 4096,
                    width: 1600,
                    height: 900,
                    fullscreen: true,
                    ..super::GameDefaults::default()
                },
                appearance: super::InstanceAppearance::default(),
                target_id: Some(saved.target_id.clone()),
                server: Default::default(),
                data_policy: super::DataPolicy::Isolated,
                game_directory: game_directory.clone(),
                game_args: vec!["--demo".into()],
                default_account: Some("fixture-account".into()),
            },
            None,
        );
        runtime.block_on(async {
            tokio::time::timeout(Duration::from_secs(5), async {
                while let Some(message) = receiver.recv().await {
                    if let super::Message::Finished(result) = message {
                        return result.map_err(anyhow::Error::msg);
                    }
                }
                anyhow::bail!("save did not finish")
            })
            .await?
        })?;
        let state = super::Catalog::open(&root)?.snapshot()?;
        let (instance, target) = state.selection(&saved.id)?;
        assert_eq!(instance.name, "Edited");
        assert_eq!(instance.memory_mib, 4096);
        assert_eq!(instance.game_directory, game_directory);
        assert_eq!(instance.data_policy, super::DataPolicy::Isolated);
        assert_eq!(instance.default_account.as_deref(), Some("fixture-account"));
        assert_eq!(
            instance.launch_game_args(),
            [
                "--demo",
                "--width",
                "1600",
                "--height",
                "900",
                "--fullscreen"
            ]
        );
        assert!(matches!(
            target.status,
            block_launcher::catalog::InstallStatus::Pending
        ));
        assert_eq!(import_source_tree(&source)?, before);
        Ok(())
    }

    #[test]
    fn component_install_observes_cancellation_of_its_captured_operation() -> anyhow::Result<()> {
        let root = tempfile::tempdir()?;
        let catalog = super::Catalog::open(root.path())?;
        let instance = catalog.create_instance("Game".into(), "1.20.6".into(), None, None)?;
        let mut target = instance.targets[0].clone();
        target.optifine = Some(block_launcher::install::optifine::OptiFineJar {
            minecraft: "1.20.6".into(),
            version: "HD_U_I9".into(),
            launchwrapper: "2.3".into(),
            forge: None,
            resource: block_launcher::Resource {
                sha1: "a".repeat(40),
                size: 1,
                url: "https://fixture.invalid/optifine.jar".into(),
                sha512: None,
                alternate_urls: Vec::new(),
            },
        });
        catalog.save_instance_with_optifine(
            &instance.id,
            block_launcher::catalog::InstanceConfiguration::from(&instance),
            target.optifine,
        )?;
        let proxy = std::net::TcpListener::bind("127.0.0.1:0")?;
        proxy.set_nonblocking(true)?;
        let mut preferences = super::Preferences::default();
        preferences.downloads.proxy = block_launcher::ProxyMode::Http {
            url: format!("http://{}", proxy.local_addr()?),
        };
        preferences.downloads.max_retries = 0;
        preferences.save(root.path())?;
        let (mut engine, runtime, mut receiver) = fixture_engine(root.path())?;
        let cancel = super::CancellationToken::new();
        engine.begin_operation(1, cancel.clone());
        engine.save_instance(
            instance.id.clone(),
            super::InstanceDraftValues {
                name: instance.name.clone(),
                defaults: super::GameDefaults::default(),
                appearance: instance.appearance,
                target_id: Some(instance.target_id.clone()),
                server: instance.server.clone(),
                data_policy: instance.data_policy,
                game_directory: instance.game_directory.clone(),
                game_args: Vec::new(),
                default_account: None,
            },
            None,
        );
        runtime.block_on(async {
            let listener = tokio::net::TcpListener::from_std(proxy)?;
            // Accept the real install's metadata request, then leave it pending.
            let (_connection, _) =
                tokio::time::timeout(Duration::from_secs(5), listener.accept()).await??;
            cancel.cancel();
            tokio::time::timeout(Duration::from_secs(3), async {
                while let Some(message) = receiver.recv().await {
                    if let super::Message::ForOperation {
                        operation: 1,
                        message,
                    } = message
                        && let super::Message::Finished(result) = *message
                    {
                        assert!(result.is_err(), "cancelled installation reported success");
                        return Ok::<_, anyhow::Error>(());
                    }
                }
                anyhow::bail!("component installation did not finish")
            })
            .await?
        })?;
        // Cancellation stops installation; its already committed component edit remains saved.
        assert!(
            catalog
                .snapshot()?
                .selection(&instance.id)?
                .1
                .optifine
                .is_none()
        );
        Ok(())
    }

    fn import_source_tree(
        root: &std::path::Path,
    ) -> anyhow::Result<Vec<(PathBuf, Option<Vec<u8>>)>> {
        fn visit(
            root: &std::path::Path,
            directory: &std::path::Path,
            result: &mut Vec<(PathBuf, Option<Vec<u8>>)>,
        ) -> anyhow::Result<()> {
            for entry in std::fs::read_dir(directory)? {
                let path = entry?.path();
                let relative = path.strip_prefix(root)?.to_owned();
                if path.is_dir() {
                    result.push((relative, None));
                    visit(root, &path, result)?;
                } else {
                    result.push((relative, Some(std::fs::read(&path)?)));
                }
            }
            Ok(())
        }

        let mut result = Vec::new();
        visit(root, root, &mut result)?;
        result.sort_unstable_by(|left, right| left.0.cmp(&right.0));
        Ok(result)
    }

    #[test]
    fn game_wizard_reloads_only_the_three_most_recent_successful_setup_versions()
    -> anyhow::Result<()> {
        let root = tempfile::tempdir()?;
        let (engine, runtime, mut receiver) = fixture_engine(root.path())?;
        for (version, expected, cancelled) in [
            ("1.21.1", &["1.21.1"][..], false),
            ("1.21.2", &["1.21.2", "1.21.1"][..], false),
            ("1.21.3", &["1.21.3", "1.21.2", "1.21.1"][..], false),
            ("1.21.4", &["1.21.4", "1.21.3", "1.21.2"][..], false),
            ("1.21.3", &["1.21.3", "1.21.4", "1.21.2"][..], false),
            ("1.21.5", &["1.21.3", "1.21.4", "1.21.2"][..], true),
            ("", &["1.21.3", "1.21.4", "1.21.2"][..], false),
        ] {
            let cancel = super::CancellationToken::new();
            if cancelled {
                cancel.cancel();
            }
            engine.save_setup_game(
                format!("Game {}", uuid::Uuid::new_v4()),
                version.into(),
                None,
                None,
                None,
                super::InstanceDraftValues {
                    name: String::new(),
                    defaults: super::GameDefaults::default(),
                    appearance: super::InstanceAppearance::default(),
                    target_id: None,
                    server: block_launcher::catalog::ServerPreferences::default(),
                    data_policy: super::DataPolicy::Isolated,
                    game_directory: PathBuf::new(),
                    game_args: Vec::new(),
                    default_account: None,
                },
                cancel,
            );
            let result = runtime.block_on(async {
                tokio::time::timeout(Duration::from_secs(5), async {
                    while let Some(message) = receiver.recv().await {
                        if let super::Message::Finished(result) = message {
                            return Some(result);
                        }
                    }
                    None
                })
                .await
            });
            assert_eq!(
                result?.context("Missing operation result")?.is_ok(),
                !cancelled && !version.is_empty()
            );
            assert_eq!(
                super::Preferences::load(root.path())?.recent_minecraft_versions,
                expected
            );
        }
        Ok(())
    }

    #[test]
    fn setup_game_save_persists_pending_instance_without_network_install() -> anyhow::Result<()> {
        let root = tempfile::tempdir()?;
        let (engine, runtime, mut receiver) = fixture_engine(root.path())?;
        engine.save_setup_game(
            "Setup Game".into(),
            "1.21.1".into(),
            None,
            None,
            None,
            super::InstanceDraftValues {
                name: "Draft name is replaced".into(),
                defaults: super::GameDefaults::default(),
                appearance: super::InstanceAppearance::default(),
                target_id: None,
                server: block_launcher::catalog::ServerPreferences::default(),
                data_policy: super::DataPolicy::Isolated,
                game_directory: PathBuf::new(),
                game_args: Vec::new(),
                default_account: None,
            },
            super::CancellationToken::new(),
        );
        let (created, catalog, finished) = runtime.block_on(async {
            tokio::time::timeout(Duration::from_secs(5), async {
                let mut created = false;
                let mut catalog = false;
                let mut finished = false;
                while let Some(message) = receiver.recv().await {
                    match message {
                        super::Message::Created { .. } => created = true,
                        super::Message::Catalog(Ok(_)) => catalog = true,
                        super::Message::Finished(Ok(_)) => {
                            finished = true;
                            break;
                        }
                        super::Message::Finished(Err(error)) => anyhow::bail!("{error}"),
                        _ => {}
                    }
                }
                Ok::<_, anyhow::Error>((created, catalog, finished))
            })
            .await
        })??;
        assert!(created && catalog && finished);
        let state = super::Catalog::open(root.path())?.snapshot()?;
        assert_eq!(state.instances.len(), 1);
        assert_eq!(state.instances[0].name, "Setup Game");
        assert!(state.instances[0].targets.iter().all(|target| matches!(
            &target.status,
            block_launcher::catalog::InstallStatus::Pending
        )));
        assert!(!root.path().join("versions").exists());
        Ok(())
    }
}
