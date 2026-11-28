use super::super::{Phase, tests::receive_inspection};
use super::*;
use anyhow::Context as _;

#[path = "preview_shortcut_tests.rs"]
mod shortcuts;

#[gpui::test]
fn abandoned_inspection_cannot_settle_the_replacement(cx: &mut gpui::TestAppContext) {
    use super::super::PackReview;
    use block_launcher::modpack::{PackSelection, inspect};

    let result = (|| -> anyhow::Result<()> {
        let root = tempfile::tempdir()?;
        let path = root.path().join("ordinary.mrpack");
        crate::test_support::write_modpack(&path)?;
        let pack = inspect(&path)?;
        let (view, cx) = crate::test_support::window(cx, |window, cx| {
            let mut view = crate::tests::test_view(window, cx);
            view.start_pack_wizard(cx);
            view
        });
        view.update(cx, |v, cx| {
            for exit in [UiAction::WizardBack, UiAction::PackImport(Action::Stop)] {
                let old = uuid::Uuid::new_v4();
                let s = &mut v.shell.pack_import;
                s.begin_inspection();
                s.request = Some(old);
                let token = s.cancel.clone();
                match exit {
                    UiAction::WizardBack => assert!(v.suspend_pack_import()),
                    _ => v.stop_pack_import(),
                }
                assert!(token.is_cancelled());
                let new = uuid::Uuid::new_v4();
                v.shell.pack_import.begin_inspection();
                v.shell.pack_import.request = Some(new);
                let current = v.shell.pack_import.cancel.clone();
                v.receive_pack_inspected(
                    old,
                    path.clone(),
                    Ok(PackReview::Ordinary(
                        Box::new(pack.clone()),
                        PackSelection::default(),
                    )),
                    cx,
                );
                v.receive_pack_inspected(old, path.clone(), Err("late".into()), cx);
                let s = &v.shell.pack_import;
                assert_eq!(s.request, Some(new));
                assert_eq!(s.phase, Phase::Inspecting);
                assert!(s.name.is_none() && s.inspection.is_none() && s.error.is_none());
                assert!(!current.is_cancelled());
                v.pack_import_closed();
                assert!(current.is_cancelled());
                assert!(v.shell.pack_import.request.is_none());
            }
        });
        Ok(())
    })();
    assert!(result.is_ok(), "{result:?}");
}

#[gpui::test]
fn picker_versions_preserve_exact_detail_and_never_install(cx: &mut gpui::TestAppContext) {
    let result = (|| -> anyhow::Result<()> {
        let root = tempfile::tempdir()?;
        let archive = root.path().join("Garden.zip");
        let fixtures = include_str!("preview-fixtures.hex");
        let app = root.path().join("library");
        let (engine, mut receiver) = crate::Engine::with_root(app.clone())?;
        // Opening the engine already creates its application root.
        assert_eq!(std::fs::read_dir(&app)?.count(), 0);
        let sentinel = app.join("existing.txt");
        std::fs::write(&sentinel, b"keep")?;
        let (view, cx) = crate::test_support::window(cx, |window, cx| {
            let mut view = crate::tests::test_view(window, cx);
            view.preferences.reduce_motion = true;
            view.start_pack_wizard(cx);
            view.engine = Some(engine);
            view
        });
        cx.simulate_resize(gpui::size(gpui::px(360.), gpui::px(720.)));
        let mut previous = None;
        for (index, fixture) in fixtures.lines().enumerate() {
            let bytes = fixture
                .as_bytes()
                .as_chunks::<2>()
                .0
                .iter()
                .map(|pair| Ok(u8::from_str_radix(std::str::from_utf8(pair)?, 16)?))
                .collect::<anyhow::Result<Vec<_>>>()?;
            std::fs::write(&archive, &bytes)?;
            view.update(cx, |view, cx| {
                view.shell.pack_import.operation_id = Some("prior-ordinary-attempt".into());
                view.choose_pack_source(cx);
            });
            let chosen = archive.clone();
            cx.simulate_path_prompt_response(move |_| Some(vec![chosen]));
            cx.run_until_parked();
            let id = view
                .read_with(cx, |v, _| v.shell.pack_import.request)
                .context("picker did not start an inspection")?;
            if let Some(old) = previous {
                view.update(cx, |v, cx| {
                    v.receive_pack_inspected(old, archive.clone(), Err("late failure".into()), cx);
                    assert_eq!(v.shell.pack_import.request, Some(id));
                });
            }
            previous = Some(id);
            receive_inspection(&view, cx, &mut receiver)?;
            assert!(cx.debug_bounds("modpack-confirm").is_none());
            let blocked = view.read_with(cx, |v, _| -> anyhow::Result<_> {
                let s = &v.shell.pack_import;
                let p = s
                    .preview
                    .as_ref()
                    .context("worker did not produce a preview")?;
                let docs: Vec<_> = p.plans.rows().keys().map(|k| k.document.as_str()).collect();
                let bad = p
                    .plans
                    .rows()
                    .keys()
                    .last()
                    .context("missing blocked row")?;
                if index == 0 {
                    assert_eq!(
                        docs,
                        [
                            "versions/1.20.1/1.20.1.json",
                            "versions/a/a.json",
                            "versions/b/b.json",
                            "versions/lost/lost.json"
                        ]
                    );
                    assert_eq!(p.selected.len(), 3);
                    assert!(p.detail.is_none());
                } else if index == 1 {
                    assert_eq!(docs, ["versions/lost/lost.json"]);
                    assert_eq!(p.detail.as_ref(), Some(bad));
                    assert!(p.selected.is_empty());
                } else if index == 2 || index == 3 {
                    assert_eq!(docs, ["versions/1.20.1/1.20.1.json"]);
                    assert_eq!(p.detail.as_ref(), Some(bad));
                    assert_eq!(p.selected.len(), usize::from(index == 2));
                    let text = preview_copy::status(&p.plans.rows()[bad], Language::English);
                    if index == 2 {
                        assert_eq!(text, "Minecraft 1.20.1 · Vanilla (no mod loader)");
                    } else {
                        assert!(text.contains("the mod loader could not be determined"));
                    }
                } else {
                    assert_eq!(docs.len(), 2);
                    assert!(p.detail.is_none());
                    assert_eq!(p.selected.len(), usize::from(index == 4));
                }
                if index != 2 && index != 3 {
                    for lang in Language::ALL {
                        assert!(
                            preview_copy::status(&p.plans.rows()[bad], lang).contains("absent")
                        );
                    }
                }
                assert!(s.inspection.is_none() && s.name.is_none() && s.operation_id.is_none());
                Ok(bad.clone())
            })?;
            if index == 0 {
                view.update_in(cx, |v, window, cx| -> anyhow::Result<()> {
                    let mut base = blocked.clone();
                    base.document = "versions/1.20.1/1.20.1.json".into();
                    v.handle_pack_import(Action::TogglePreview(id, base), window, cx);
                    let mut b = blocked.clone();
                    b.document = "versions/b/b.json".into();
                    let mut foreign = b.clone();
                    foreign.archive_sha256 = [0; 32];
                    v.handle_pack_import(Action::PreviewDetail(id, foreign), window, cx);
                    assert!(
                        v.shell
                            .pack_import
                            .preview
                            .as_ref()
                            .is_some_and(|p| p.detail.is_none())
                    );
                    for key in [b, blocked.clone()] {
                        v.handle_pack_import(Action::PreviewDetail(id, key.clone()), window, cx);
                        assert_eq!(
                            v.page_spec().wizard,
                            Some(WizardKey::PackPreview(id, Some(key)))
                        );
                        v.handle(UiAction::WizardBack, window, cx);
                        let p = v
                            .shell
                            .pack_import
                            .preview
                            .as_ref()
                            .context("Back discarded the preview")?;
                        assert!(p.detail.is_none());
                        assert_eq!(p.selected.len(), 2);
                    }
                    Ok(())
                })?;
            }
            view.update_in(cx, |v, window, cx| {
                v.handle_pack_import(Action::Confirm, window, cx);
                v.handle_pack_import(Action::Retry, window, cx);
                assert_eq!(v.shell.pack_import.phase, Phase::Preview);
                assert!(v.shell.pack_import.request.is_none());
                assert!(v.shell.pack_import.operation_id.is_none());
                assert!(v.shell.pack_import.tracker.is_none());
            });
            assert_eq!(std::fs::read(&archive)?, bytes);
            assert_eq!(std::fs::read_dir(&app)?.count(), 1);
            assert_eq!(std::fs::read(&sentinel)?, b"keep");
        }
        assert_eq!(std::fs::read_dir(root.path())?.count(), 2);
        Ok(())
    })();
    assert!(result.is_ok(), "{result:?}");
}
