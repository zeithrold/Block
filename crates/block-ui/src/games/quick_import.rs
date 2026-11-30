//! Read-only first-run pages within the existing Import Games Drawer.
use super::{
    Action, Block, Drawer, DrawerPages, GameCandidate, GameDataEvidence, MotionTime, Page, Surface,
    UiAction, source_label,
};
use crate::{
    Language,
    action_list::{ActionAppearance, ActionCopy, ActionDestination, ActionMenuList, ActionRow},
    design::Icon,
    note,
};
use gpui::{
    AnyElement, Context, InteractiveElement as _, IntoElement as _, ParentElement as _,
    ScrollHandle, Styled as _, Window, div,
};

impl Block {
    pub(crate) fn import_drawer_in_quick_detail(&self, revision: usize) -> bool {
        self.shell.surfaces.top().is_some_and(|layer| {
            layer.revision == revision && matches!(layer.kind, Surface::Drawer(Drawer::ImportGames))
        }) && matches!(
            self.shell.import_games.pages.active(),
            Page::QuickDetails(_)
        )
    }

    pub(crate) fn open_quick_import(&mut self, window: &mut Window, cx: &mut Context<'_, Self>) {
        let state = &mut self.shell.import_games;
        state.pages = DrawerPages::new(Page::Quick);
        state.quick_scroll = ScrollHandle::new();
        state.quick_focus.get_mut().clear();
        state.quick_opener = None;
        self.shell
            .surfaces
            .trigger_focus("setup-game", cx)
            .focus(window, cx);
        self.shell
            .surfaces
            .open(Surface::Drawer(Drawer::ImportGames), window, cx);
    }

    pub(super) fn open_quick_details(
        &mut self,
        id: String,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if !self
            .shell
            .surfaces
            .top()
            .is_some_and(|layer| matches!(layer.kind, Surface::Drawer(Drawer::ImportGames)))
        {
            return;
        }
        let time = MotionTime {
            now: cx.background_executor().now(),
            reduced: self.motion_preferences().reduced(),
        };
        let state = &mut self.shell.import_games;
        if state.pages.active() != &Page::Quick
            || !state.report.as_ref().is_some_and(|report| {
                report
                    .candidates
                    .iter()
                    .any(|candidate| candidate.id == id && state.can_import(candidate))
            })
        {
            return;
        }
        state.quick_opener = state.quick_focus.borrow().get(&id).cloned();
        state.scroll = ScrollHandle::new();
        state.pages.push(Page::QuickDetails(id), time);
        self.shell
            .surfaces
            .trigger_focus("quick-detail-content", cx)
            .focus(window, cx);
    }

    pub(super) fn render_quick_discovery(
        &self,
        active: bool,
        cx: &Context<'_, Self>,
    ) -> AnyElement {
        let state = &self.shell.import_games;
        let language = self.language();
        let candidates = state
            .report
            .iter()
            .flat_map(|report| &report.candidates)
            .filter(|candidate| state.can_import(candidate));
        if state.remaining_imports() == 0 {
            return note(tr!(language, "import.source.none")).into_any_element();
        }
        ActionMenuList::render(
            self.palette,
            candidates.map(|candidate| {
                let id = candidate.id.clone();
                let focus = state
                    .quick_focus
                    .borrow_mut()
                    .entry(id.clone())
                    .or_insert_with(|| cx.focus_handle())
                    .clone();
                ActionRow::new(
                    format!("quick-details-{id}"),
                    ActionCopy {
                        title: candidate.name.clone().into(),
                        description: source_label(candidate.source, language).into(),
                    },
                    ActionAppearance {
                        palette: self.palette,
                        icon: Icon::Games,
                        destination: ActionDestination::Forward,
                        state: super::ControlState {
                            disabled: !active,
                            ..Default::default()
                        },
                    },
                    cx.listener(move |view, (), window, cx| {
                        view.handle(
                            UiAction::ImportGames(Action::OpenQuickDetails(id.clone())),
                            window,
                            cx,
                        );
                    }),
                )
                .track_focus(&focus)
            }),
        )
        .into_any_element()
    }

    pub(super) fn render_quick_details(
        &self,
        id: &str,
        active: bool,
        cx: &Context<'_, Self>,
    ) -> AnyElement {
        let language = self.language();
        let candidate = self.shell.import_games.report.as_ref().and_then(|report| {
            report
                .candidates
                .iter()
                .find(|candidate| candidate.id == id)
        });
        let content = div().id("quick-detail-content").flex().flex_col().gap_3();
        let content = if active {
            content.track_focus(
                &self
                    .shell
                    .surfaces
                    .trigger_focus("quick-detail-content", cx),
            )
        } else {
            content
        };
        let Some(candidate) = candidate else {
            return content
                .child(note(tr!(language, "import.source.none")))
                .into_any_element();
        };
        content
            .child(div().text_lg().child(candidate.name.clone()))
            .children(
                candidate_facts(candidate, language)
                    .into_iter()
                    .map(|(id, value)| {
                        div()
                            .id(id)
                            .debug_selector(move || id.into())
                            .whitespace_normal()
                            .child(value)
                    }),
            )
            .into_any_element()
    }
}

fn candidate_facts(candidate: &GameCandidate, language: Language) -> Vec<(&'static str, String)> {
    let (evidence, data_path) = match &candidate.data {
        GameDataEvidence::Shared { directory } => {
            (tr!(language, "import.policy.shared"), Some(directory))
        }
        GameDataEvidence::Isolated { directory } => {
            (tr!(language, "import.policy.isolated"), Some(directory))
        }
        GameDataEvidence::Unknown => (tr!(language, "import.quick.unknown"), None),
    };
    let mut facts = vec![
        ("quick-source", source_label(candidate.source, language)),
        (
            "quick-resource-path",
            tr!(
                language,
                "import.quick.resources",
                path = candidate.resource_directory.display()
            ),
        ),
        (
            "quick-data-evidence",
            tr!(language, "import.quick.evidence", evidence = evidence),
        ),
    ];
    if let Some(path) = data_path {
        facts.push(("quick-data-path", path.display().to_string()));
    }
    if let Some(version) = &candidate.configured_version {
        facts.push((
            "quick-configured-version",
            tr!(
                language,
                "import.quick.configured_version",
                version = version
            ),
        ));
    }
    if let Some(version) = candidate.version_id.as_deref() {
        facts.push((
            "quick-local-version",
            tr!(language, "import.quick.local_version", version = version),
        ));
    }
    if let Some(version) = &candidate.minecraft_version {
        facts.push((
            "quick-minecraft-version",
            tr!(
                language,
                "import.quick.minecraft_version",
                version = version
            ),
        ));
    }
    facts.push((
        "quick-java-runtime",
        tr!(language, "import.quick.java_runtime"),
    ));
    let loader = candidate.loader.as_ref().map_or_else(
        || tr!(language, "import.unknownLoader"),
        |loader| match &loader.version {
            Some(version) => format!("{:?} {version}", loader.kind),
            None => format!("{:?}", loader.kind),
        },
    );
    facts.push(("quick-loader", loader));
    for (id, diagnostic) in [
        ("quick-unsupported-reason", &candidate.unsupported_reason),
        ("quick-metadata-warning", &candidate.metadata_warning),
    ] {
        if let Some(diagnostic) = diagnostic {
            facts.push((id, diagnostic.clone()));
        }
    }
    facts
}
