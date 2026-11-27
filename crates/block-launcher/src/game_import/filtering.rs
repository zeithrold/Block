use icu_normalizer::DecomposingNormalizer;

/// Portable comparison only, never used as a native or archive filename.
#[derive(Clone, Debug, Eq, Ord, PartialEq, PartialOrd)]
pub(crate) struct ComponentKey(String);

impl ComponentKey {
    pub(crate) fn new(part: &str) -> Self {
        if part.is_ascii() {
            return Self(part.to_ascii_lowercase());
        }
        let nfd = DecomposingNormalizer::new_nfd();
        let mut key = String::new();
        for ch in nfd
            .normalize_iter(part.chars())
            .flat_map(char::to_lowercase)
        {
            if ch == 'ı' {
                key.push(ch);
            } else {
                key.extend(ch.to_uppercase());
            }
        }
        Self(
            nfd.normalize_iter(key.chars())
                .map(|ch| ch.to_ascii_lowercase())
                .collect(),
        )
    }

    pub(crate) fn as_str(&self) -> &str {
        &self.0
    }

    pub(crate) fn category(&self) -> Option<GameCategory> {
        GameCategory::ALL
            .into_iter()
            .find(|category| category.name() == self.as_str())
    }
}

#[derive(Clone, Copy, Eq, PartialEq)]
pub(crate) enum GameCategory {
    Mods,
    Configs,
    ResourcePacks,
    ShaderPacks,
    Saves,
}

impl GameCategory {
    const ALL: [Self; 5] = [
        Self::Mods,
        Self::Configs,
        Self::ResourcePacks,
        Self::ShaderPacks,
        Self::Saves,
    ];

    pub(crate) const fn name(self) -> &'static str {
        match self {
            Self::Mods => "mods",
            Self::Configs => "config",
            Self::ResourcePacks => "resourcepacks",
            Self::ShaderPacks => "shaderpacks",
            Self::Saves => "saves",
        }
    }
}

pub(crate) enum Exclusion {
    #[cfg(unix)]
    Inventory,
    Archive {
        directory: bool,
        root: bool,
    },
}

impl Exclusion {
    pub(crate) fn excludes(self, key: &ComponentKey) -> bool {
        let (file, directory, root_sensitive) = match self {
            #[cfg(unix)]
            Self::Inventory => (true, true, true),
            Self::Archive { directory, root } => (!directory, directory, root),
        };
        let normalized = key.as_str();
        let launcher_profile = normalized.starts_with("launcher_profiles")
            || normalized.starts_with("launcher_accounts");
        let credential_file = file
            && matches!(
                normalized,
                "account.json"
                    | "accounts.json"
                    | "accounts.dat"
                    | "usercache.json"
                    | "launcher_msa_credentials.bin"
                    | "launcher_authlib_injector.json"
                    | "credentials.json"
                    | "credential.json"
                    | "auth.json"
                    | "secret.json"
                    | "secrets.json"
                    | "token.json"
                    | "tokens.json"
                    | "token"
                    | "tokens"
                    | "session.json"
                    | "session.lock"
                    | "session"
                    | ".block-game.lock"
            );
        let environment_file = normalized == ".env" || normalized.starts_with(".env.");
        let sensitive_directory = directory
            && matches!(
                normalized,
                ".git"
                    | ".ssh"
                    | ".aws"
                    | ".gnupg"
                    | ".kube"
                    | ".azure"
                    | ".docker"
                    | ".config"
                    | ".cache"
                    | ".local"
            );
        let plain_sensitive_directory = root_sensitive
            && directory
            && matches!(
                normalized,
                "credentials" | "accounts" | "auth" | "sessions" | "tokens" | "secrets"
            );
        launcher_profile
            || credential_file
            || environment_file
            || sensitive_directory
            || plain_sensitive_directory
    }
}
