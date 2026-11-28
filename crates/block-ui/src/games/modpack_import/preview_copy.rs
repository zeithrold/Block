use block_launcher::{
    game_import::{ChainError, ChainReason},
    modpack::{
        CandidateTarget,
        batch::{BatchBudgetError, Block, OverBudget, Plan, ProjectedOutput, SelectionError},
    },
};

use super::{Language, loader_name};

fn chain(error: &ChainError, language: Language) -> String {
    tr!(
        language,
        match error.reason {
            ChainReason::Missing => "modpack.preview.missing",
            ChainReason::Unreadable => "modpack.preview.unreadable",
            ChainReason::Alias => "modpack.preview.alias",
            ChainReason::NotFile => "modpack.preview.not_file",
            ChainReason::InvalidId => "modpack.preview.invalid_id",
            ChainReason::MismatchedId => "modpack.preview.mismatched_id",
            ChainReason::InvalidDocument => "modpack.preview.invalid_document",
            ChainReason::InvalidParent => "modpack.preview.invalid_parent",
            ChainReason::UnsupportedFormat => "modpack.preview.unsupported_format",
            ChainReason::Cycle => "modpack.preview.cycle",
            ChainReason::Depth => "modpack.preview.depth",
            ChainReason::DocumentSize => "modpack.preview.document_size",
            ChainReason::ChainSize => "modpack.preview.chain_size",
            ChainReason::Changed => "modpack.preview.changed",
            ChainReason::MissingReview => "modpack.preview.missing_review",
        },
        version = &error.version
    )
}

pub(super) fn status(row: &Result<Plan, Block>, language: Language) -> String {
    match row {
        Err(reason) => tr!(
            language,
            match reason {
                Block::ReusedKey => "modpack.preview.reused_key",
                Block::PrivateClaim => "modpack.preview.private_claim",
                Block::Disagreement => "modpack.preview.disagreement",
                Block::UnsupportedDirectory => "modpack.preview.unsupported_directory",
                Block::DirectoryAbsent => "modpack.preview.directory_absent",
                Block::CompetingLocalData => "modpack.preview.competing",
                Block::CandidateBlocked(error) => return chain(error, language),
            }
        ),
        Ok(plan) => match &plan.target {
            CandidateTarget::Blocked(error) => chain(error, language),
            CandidateTarget::NeedsTarget { minecraft } => {
                tr!(
                    language,
                    "modpack.preview.unresolved",
                    minecraft = minecraft
                )
            }
            CandidateTarget::Ready { minecraft, loader } => {
                let pin = loader.as_ref().map_or_else(
                    || loader_name(&block_launcher::catalog::LoaderKind::Vanilla, language),
                    |(kind, build)| {
                        tr!(
                            language,
                            "modpack.review.loader",
                            loader = loader_name(kind, language),
                            version = build
                        )
                    },
                );
                tr!(
                    language,
                    "modpack.preview.target",
                    minecraft = minecraft,
                    loader = pin
                )
            }
        },
    }
}

fn estimate(output: ProjectedOutput, language: Language) -> String {
    tr!(
        language,
        "modpack.preview.estimate",
        bytes = output.bytes.0,
        entries = output.entries.0
    )
}

fn limit(excess: OverBudget, language: Language) -> String {
    tr!(
        language,
        "modpack.preview.limit",
        bytes = excess.measured.bytes.0,
        entries = excess.measured.entries.0,
        max_bytes = excess.allowed.bytes.0,
        max_entries = excess.allowed.entries.0
    )
}

pub(super) fn item_output(plan: &Plan, language: Language) -> String {
    match plan.output {
        Ok(item) => estimate(item.totals(), language),
        Err(excess) => limit(excess, language),
    }
}

pub(super) fn selection_output(
    result: Result<ProjectedOutput, SelectionError>,
    language: Language,
) -> String {
    match result {
        Ok(output) => estimate(output, language),
        Err(SelectionError::Empty) => tr!(language, "modpack.preview.empty"),
        Err(SelectionError::Unavailable) => tr!(language, "modpack.preview.unavailable"),
        Err(
            SelectionError::Item(excess) | SelectionError::Batch(BatchBudgetError::Limit(excess)),
        ) => limit(excess, language),
        Err(SelectionError::Batch(BatchBudgetError::Overflow)) => {
            tr!(language, "modpack.preview.overflow")
        }
    }
}
