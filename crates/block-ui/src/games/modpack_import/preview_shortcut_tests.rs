use super::*;
use crate::{first_run, shell::Drawer};
use gpui::{Entity, VisualTestContext};
use gpui_base::test_support::{ElementSnapshot, find};

fn node(cx: &mut VisualTestContext, id: &str) -> anyhow::Result<ElementSnapshot> {
    cx.update(|window, _| find(window, &[], &gpui::ElementId::Name(id.to_owned().into())))
        .with_context(|| format!("missing mounted control {id}"))
}

fn settle_return(cx: &mut VisualTestContext) {
    for _ in 0..2 {
        cx.update(|window, cx| window.simulate_next_frame(cx));
        cx.run_until_parked();
    }
}

fn press(cx: &mut VisualTestContext, selector: &'static str) -> anyhow::Result<()> {
    let bounds = crate::test_support::control_bounds(cx, selector)
        .with_context(|| format!("missing {selector}"))?;
    cx.simulate_click(bounds.center(), gpui::Modifiers::none());
    cx.run_until_parked();
    Ok(())
}

fn reveal(view: &Entity<Block>, cx: &mut VisualTestContext, id: &str) -> anyhow::Result<()> {
    let rect = node(cx, id)?.bounds();
    view.update(cx, |v, cx| {
        let scroll = &v.shell.pack_import.scroll;
        let y = scroll.offset().y + scroll.bounds().center().y - rect.center().y;
        scroll.set_offset(gpui::point(
            gpui::px(0.),
            y.clamp(-scroll.max_offset().y, gpui::px(0.)),
        ));
        cx.notify();
    });
    cx.run_until_parked();
    let center = node(cx, id)?.bounds().center();
    assert!(view.read_with(cx, |v, _| {
        v.shell.pack_import.scroll.bounds().contains(&center)
    }));
    cx.simulate_click(center, gpui::Modifiers::none());
    cx.run_until_parked();
    Ok(())
}

#[gpui::test]
fn shortcut_step_back_restores_named_opener_unless_focus_moved(cx: &mut gpui::TestAppContext) {
    for setup in [true, false] {
        let result = (|| -> anyhow::Result<()> {
            let temp = tempfile::tempdir()?;
            let archive = temp.path().join("Garden.zip");
            let fixture = include_str!("preview-fixtures.hex")
                .lines()
                .next()
                .context("four-row fixture")?;
            let bytes = fixture
                .as_bytes()
                .as_chunks::<2>()
                .0
                .iter()
                .map(|pair| Ok(u8::from_str_radix(std::str::from_utf8(pair)?, 16)?))
                .collect::<anyhow::Result<Vec<_>>>()?;
            std::fs::write(&archive, bytes)?;
            let (engine, mut receiver) = crate::Engine::with_root(temp.path().join("library"))?;
            let (view, cx) = crate::test_support::window(cx, |window, cx| {
                let mut v = crate::tests::test_view(window, cx);
                v.preferences.reduce_motion = true;
                if setup {
                    v.preferences.onboarding_complete = false;
                    v.saved_preferences.onboarding_complete = false;
                    v.snapshot = crate::test_support::ready_snapshot();
                    v.begin_first_run(cx);
                }
                v.engine = Some(engine);
                v
            });
            cx.simulate_resize(gpui::size(gpui::px(1152.), gpui::px(1000.)));
            if setup {
                view.update_in(cx, |v, w, cx| {
                    v.handle(UiAction::FirstRun(first_run::Action::Game), w, cx)
                });
                press(cx, "setup-import-pack")?;
            } else {
                press(cx, "create-instance")?;
                press(cx, "wizard-copy-games")?;
                assert!(view.read_with(cx, |v, _| v.shell.drawer() == Some(Drawer::ImportGames)));
                view.update_in(cx, |v, w, cx| {
                    v.handle(UiAction::PackImport(Action::Open), w, cx)
                });
            }
            assert!(cx.did_prompt_for_paths());
            cx.simulate_path_prompt_response(move |_| Some(vec![archive]));
            cx.run_until_parked();
            let id = view
                .read_with(cx, |v, _| v.shell.pack_import.request)
                .context("inspection")?;
            receive_inspection(&view, cx, &mut receiver)?;
            cx.simulate_resize(gpui::size(gpui::px(360.), gpui::px(720.)));
            cx.run_until_parked();
            let row = |control, ver| format!("pack-{control}-{id}-versions/{ver}/{ver}.json");
            reveal(&view, cx, &row("check", "1.20.1"))?;
            if !setup {
                for (language, names) in [
                    (
                        Language::SimplifiedChinese,
                        [
                            "查看 versions/b/b.json 的详情",
                            "查看 versions/lost/lost.json 的详情",
                        ],
                    ),
                    (
                        Language::Japanese,
                        [
                            "versions/b/b.json の詳細を表示",
                            "versions/lost/lost.json の詳細を表示",
                        ],
                    ),
                ] {
                    view.update(cx, |v, cx| {
                        v.preferences.language = Some(language);
                        cx.notify();
                    });
                    cx.run_until_parked();
                    for (ver, name) in ["b", "lost"].into_iter().zip(names) {
                        assert_eq!(
                            node(cx, &row("detail", ver))?.label(),
                            Some(name),
                            "{language:?}/{ver}"
                        );
                    }
                }
                view.update(cx, |v, cx| {
                    v.preferences.language = Some(Language::English);
                    cx.notify();
                });
                cx.run_until_parked();
            }
            for ver in ["a", "b", "lost"] {
                assert_eq!(
                    node(cx, &row("detail", ver))?.label(),
                    Some(format!("View details for versions/{ver}/{ver}.json").as_str())
                );
            }
            for (ver, back) in [("b", "wizard-back"), ("lost", "task-back")] {
                let opener = row("detail", ver);
                reveal(&view, cx, &opener)?;
                let (key, offset) = view
                    .read_with(cx, |v, _| {
                        let p = v.shell.pack_import.preview.as_ref()?;
                        Some((p.detail.clone()?, p.list_offset))
                    })
                    .context("clicked detail did not open")?;
                assert_eq!(key.document, format!("versions/{ver}/{ver}.json"));
                if !setup && ver == "lost" {
                    // GPUI's plain note text is not captured by the snapshot helper.
                    // Check the renderer's status projection for the clicked row.
                    view.read_with(cx, |v, _| -> anyhow::Result<()> {
                        let row = v
                            .shell
                            .pack_import
                            .preview
                            .as_ref()
                            .and_then(|p| p.plans.rows().get(&key))
                            .context("blocked detail row")?;
                        for (language, expected) in [
                            (Language::SimplifiedChinese, "缺少版本“absent”。"),
                            (Language::Japanese, "バージョン「absent」が見つかりません。"),
                        ] {
                            assert_eq!(
                                preview_copy::status(row, language),
                                expected,
                                "{language:?}"
                            );
                        }
                        Ok(())
                    })?;
                }
                assert!(offset.y < gpui::px(0.));
                press(cx, back)?;
                settle_return(cx);
                assert_eq!(
                    node(cx, &opener)?.focused(),
                    Some(true),
                    "{ver} after {back}"
                );
                assert_eq!(
                    view.read_with(cx, |v, _| v.shell.pack_import.scroll.offset()),
                    offset
                );
                for (name, selected) in
                    [("1.20.1", false), ("a", true), ("b", true), ("lost", false)]
                {
                    assert_eq!(node(cx, &row("check", name))?.checked(), Some(selected));
                }
            }
            reveal(&view, cx, &row("detail", "lost"))?;
            view.update_in(cx, |v, w, cx| {
                v.handle(UiAction::WizardBack, w, cx);
                v.handle(UiAction::Drawer(Some(Drawer::Language)), w, cx);
            });
            settle_return(cx);
            assert!(
                view.update_in(cx, |v, w, cx| {
                    v.shell.drawer() == Some(Drawer::Language)
                        && v.shell.surfaces.top().is_some_and(|layer| {
                            w.focused(cx)
                                .is_some_and(|f| layer.focus == f || layer.focus.contains(&f, w))
                        })
                }),
                "later language drawer lost focus"
            );
            press(cx, "drawer-close")?;
            press(cx, "wizard-back")?;
            if setup {
                assert!(view.read_with(cx, |v, _| v.page_spec().setup_game_choice()));
            } else {
                assert!(view.read_with(cx, |v, _| v.shell.drawer() == Some(Drawer::ImportGames)));
            }
            Ok(())
        })();
        assert!(result.is_ok(), "setup={setup}: {result:?}");
    }
}
