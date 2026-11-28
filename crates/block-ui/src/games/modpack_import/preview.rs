use std::sync::Arc;

use block_launcher::modpack::{
    CandidateTarget,
    batch::{self, Plans},
};

use super::{
    Action, Block, ButtonVariant, CandidateKey, Context, ControlState, Language, ScrollHandle,
    State, UiAction, Window, components, note, preview_copy,
};
use crate::navigation::WizardKey;
use gpui::{ParentElement as _, StatefulInteractiveElement as _, Styled as _, div};
use std::collections::BTreeSet;

#[cfg(test)]
#[path = "preview_tests.rs"]
mod tests;

#[derive(Debug)]
pub(super) struct Preview {
    request: uuid::Uuid,
    plans: Arc<Plans>,
    selected: BTreeSet<CandidateKey>,
    pub(super) detail: Option<CandidateKey>,
    list_offset: gpui::Point<gpui::Pixels>,
    opener: Option<(CandidateKey, gpui::FocusHandle)>,
}

fn eligible(row: &Result<batch::Plan, batch::Block>) -> bool {
    row.as_ref().is_ok_and(|plan| {
        matches!(plan.target, CandidateTarget::Ready { .. }) && plan.output.is_ok()
    })
}

impl Preview {
    pub(super) fn new(request: uuid::Uuid, plans: Plans) -> Self {
        let rows = plans.rows();
        Self {
            request,
            detail: (rows.len() == 1)
                .then(|| rows.keys().next().cloned())
                .flatten(),
            selected: rows
                .iter()
                .filter(|(_, row)| eligible(row))
                .map(|(key, _)| key.clone())
                .collect(),
            plans: Arc::new(plans),
            list_offset: gpui::point(gpui::px(0.), gpui::px(0.)),
            opener: None,
        }
    }

    pub(super) fn snapshot(&self) -> Self {
        Self {
            request: self.request,
            plans: self.plans.clone(),
            selected: self.selected.clone(),
            detail: self.detail.clone(),
            list_offset: self.list_offset,
            opener: None,
        }
    }
}

impl State {
    pub(crate) fn has_preview_list_parent(&self) -> bool {
        self.preview
            .as_ref()
            .is_some_and(|p| p.detail.is_some() && p.opener.is_some())
    }

    pub(crate) fn wizard_key(&self) -> WizardKey {
        self.preview
            .as_ref()
            .map_or(WizardKey::Pack(self.phase), |p| {
                WizardKey::PackPreview(p.request, p.detail.clone())
            })
    }

    fn preview_list(&mut self, request: uuid::Uuid) -> Option<&mut Preview> {
        self.preview
            .as_mut()
            .filter(|p| self.request.is_none() && p.request == request && p.detail.is_none())
    }
}

impl Block {
    pub(super) fn toggle_pack_preview(&mut self, id: uuid::Uuid, key: &CandidateKey) {
        if let Some(p) = self.shell.pack_import.preview_list(id)
            && p.plans.rows().get(key).is_some_and(eligible)
            && !p.selected.remove(key)
        {
            p.selected.insert(key.clone());
        }
    }

    pub(super) fn open_pack_preview_detail(
        &mut self,
        id: uuid::Uuid,
        key: CandidateKey,
        cx: &Context<'_, Self>,
    ) {
        let state = &mut self.shell.pack_import;
        let offset = state.scroll.offset();
        if let Some(p) = state.preview_list(id)
            && p.plans.rows().contains_key(&key)
        {
            p.list_offset = offset;
            p.opener = Some((key.clone(), cx.focus_handle()));
            p.detail = Some(key);
            state.scroll = ScrollHandle::new();
            self.motion_dirty = true;
        }
    }

    pub(crate) fn back_pack_preview_detail(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> bool {
        let state = &mut self.shell.pack_import;
        let Some(p) = state.preview.as_mut() else {
            return false;
        };
        let Some((key, focus)) = p.opener.clone() else {
            return false;
        };
        if p.detail.as_ref() != Some(&key) {
            return false;
        }
        p.detail = None;
        state.request = None;
        state.scroll = ScrollHandle::new();
        state.scroll.set_offset(p.list_offset);
        let request = p.request;
        let generation = self.shell.focus_generation;
        self.focus.focus(window, cx);
        let owner = cx.weak_entity();
        // Next-frame callbacks run before paint. Let the list mount the opener first.
        window.on_next_frame(move |window, _| {
            window.on_next_frame(move |window, cx| {
                let _ = owner.update(cx, |view, cx| {
                    if view.shell.focus_generation == generation
                        && !view.shell.surfaces.is_open()
                        && view.focus.is_focused(window)
                        && view.focus.contains(&focus, window)
                        && view.pack_wizard_active()
                        && view
                            .shell
                            .pack_import
                            .preview_list(request)
                            .is_some_and(|p| {
                                p.opener
                                    .as_ref()
                                    .is_some_and(|(k, bound)| k == &key && bound == &focus)
                            })
                    {
                        focus.focus(window, cx);
                    }
                });
            });
        });
        self.motion_dirty = true;
        cx.notify();
        true
    }

    pub(super) fn pack_preview_body(
        &self,
        state: &State,
        language: Language,
        cx: &Context<'_, Self>,
    ) -> gpui::Div {
        let mut body = div().flex().flex_col().w_full().min_w_0().gap_3();
        let Some(p) = &state.preview else { return body };
        if let Some(path) = &state.source {
            body = body.child(note(path.display().to_string()));
        }
        body = body.children(self.modpack_error(state, language));
        if let Some(key) = &p.detail {
            if let Some(row) = p.plans.rows().get(key) {
                body = body.child(note(key.document.clone()));
                if !key.root.is_empty() {
                    body = body.child(note(tr!(
                        language,
                        "modpack.preview.root",
                        root = &key.root
                    )));
                }
                body = body.child(note(preview_copy::status(row, language)));
                if let Ok(plan) = row {
                    body = body
                        .child(note(tr!(
                            language,
                            match plan.source {
                                batch::GameSource::SharedRoot => "modpack.preview.shared",
                                batch::GameSource::VersionDirectory => "modpack.preview.private",
                                batch::GameSource::VersionMinecraftDirectory =>
                                    "modpack.preview.private_minecraft",
                            }
                        )))
                        .child(note(preview_copy::item_output(plan, language)));
                }
                if !eligible(row) {
                    body = body.child(note(tr!(language, "modpack.preview.unavailable")));
                }
            }
            return body;
        }
        let available = p.plans.rows().values().filter(|row| eligible(row)).count();
        body = body
            .child(note(tr!(
                language,
                "modpack.preview.count",
                available = available,
                selected = p.selected.len()
            )))
            .child(note(preview_copy::selection_output(
                p.plans.selected_output(&p.selected.iter().collect()),
                language,
            )));
        for (key, row) in p.plans.rows() {
            let id = p.request;
            let toggle = key.clone();
            let mut detail = self
                .modpack_action_button(
                    format!("pack-detail-{id}-{}", key.document),
                    tr!(language, "modpack.preview.detail"),
                    Action::PreviewDetail(id, key.clone()),
                    ButtonVariant::Outline,
                    false,
                    cx,
                )
                .aria_label(tr!(
                    language,
                    "modpack.preview.open_detail",
                    document = &key.document
                ));
            if let Some((opener, focus)) = &p.opener
                && opener == key
            {
                detail = detail.track_focus(focus);
            }
            body = body.child(
                div()
                    .min_w_0()
                    .flex()
                    .flex_col()
                    .gap_1()
                    .child(components::checkbox(
                        format!("pack-check-{id}-{}", key.document),
                        key.document.clone(),
                        p.selected.contains(key),
                        self.palette,
                        ControlState {
                            disabled: !eligible(row),
                            ..ControlState::default()
                        },
                        cx.listener(move |view, (): &(), window, cx| {
                            view.handle(
                                UiAction::PackImport(Action::TogglePreview(id, toggle.clone())),
                                window,
                                cx,
                            );
                        }),
                    ))
                    .child(note(preview_copy::status(row, language)))
                    .children(
                        row.as_ref()
                            .ok()
                            .filter(|plan| plan.output.is_err())
                            .map(|plan| note(preview_copy::item_output(plan, language))),
                    )
                    .child(detail),
            );
        }
        body
    }
}
