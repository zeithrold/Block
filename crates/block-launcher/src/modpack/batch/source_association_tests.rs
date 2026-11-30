use super::super::profile_evidence::decode;
use super::*;

fn child(id: &str) -> PlainCandidate {
    PlainCandidate {
        key: CandidateKey {
            root: "Game".into(),
            archive_sha256: [1; 32],
            document: format!("versions/{id}/{id}.json"),
        },
        version_id: id.into(),
        target: CandidateTarget::NeedsTarget {
            minecraft: "1.20.1".into(),
        },
    }
}

#[test]
fn shared_default_requires_absence_of_competing_local_data() {
    use Block::{
        CompetingLocalData, DirectoryAbsent, Disagreement, PrivateClaim, UnsupportedDirectory,
    };
    use Tree::{Absent, Mutable, Present};
    let candidate = child("a");
    let shared = r#""x":{"lastVersionId":"a","gameDir":"."}"#;
    let nested = r#""x":{"lastVersionId":"a","gameDir":"versions/a/.minecraft"}"#;
    let wrong_case = r#""x":{"lastVersionId":"a","gameDir":"versions/A"}"#;
    let malformed = r#""x":{"lastVersionId":"a","gameDir":false}"#;
    let conflict = format!(r#"{shared},"y":{{"lastVersionId":"a","gameDir":"versions/a"}}"#);
    let foreign = r#""x":{"gameDir":"versions/a/.minecraft"}"#;
    for (records, version, minecraft, expected) in [
        ("", Present, Absent, Ok(GameSource::SharedRoot)),
        ("", Mutable, Absent, Err(CompetingLocalData)),
        (
            r#""x":{"lastVersionId":"a"}"#,
            Present,
            Mutable,
            Err(CompetingLocalData),
        ),
        (shared, Mutable, Mutable, Ok(GameSource::SharedRoot)),
        (nested, Present, Absent, Err(DirectoryAbsent)),
        (wrong_case, Present, Absent, Err(UnsupportedDirectory)),
        (malformed, Present, Absent, Err(UnsupportedDirectory)),
        (conflict.as_str(), Present, Absent, Err(Disagreement)),
        (foreign, Present, Present, Err(PrivateClaim)),
    ] {
        let row = Observed {
            candidate: &candidate,
            version,
            minecraft,
        };
        let doc = format!(r#"{{"profiles":{{{records}}}}}"#);
        let decisions = associate(&[row], decode(Some(doc.as_bytes()), None)).unwrap();
        assert_eq!(decisions[&candidate.key], expected);
    }
}

#[test]
fn reused_key_blocks_only_attributable_rows_in_either_slot_order() {
    let children = [child("a"), child("b")];
    let rows = children.each_ref().map(|candidate| Observed {
        candidate,
        version: Tree::Mutable,
        minecraft: Tree::Absent,
    });
    let known = br#"{"profiles":{"garden":{"lastVersionId":"a","gameDir":"versions/a"},"other":{"lastVersionId":"b","gameDir":"versions/b"}}}"#;
    for (unnamed, b) in [
        (r#"{"gameDir":"."}"#, Ok(GameSource::VersionDirectory)),
        (r#"{"gameDir":"versions/b"}"#, Err(Block::ReusedKey)),
    ] {
        let doc = format!(r#"{{"profiles":{{"garden":{unnamed}}}}}"#);
        for (left, right) in [
            (known.as_slice(), doc.as_bytes()),
            (doc.as_bytes(), known.as_slice()),
        ] {
            let decisions = associate(&rows, decode(Some(left), Some(right))).unwrap();
            assert_eq!(decisions[&children[0].key], Err(Block::ReusedKey));
            assert_eq!(decisions[&children[1].key], b);
        }
    }
    for unattributed in [
        r#"{"gameDir":"./"}"#,
        r#"{"lastVersionId":null,"gameDir":"."}"#,
        "{}",
    ] {
        let doc = format!(r#"{{"profiles":{{"garden":{unattributed}}}}}"#);
        assert_eq!(
            associate(&rows, decode(Some(known), Some(doc.as_bytes()))),
            Err(InventoryError::UnattributedConflict)
        );
    }
}

#[test]
fn reused_key_outranks_private_claim_in_both_slot_orders() {
    let named = br#"{"profiles":{"pair":{"lastVersionId":"a","gameDir":"versions/a"},"independent":{"lastVersionId":"b","gameDir":"versions/b"}}}"#;
    let competing = br#"{"profiles":{"first":{"gameDir":"versions/a"},"pair":{"gameDir":"."}}}"#;
    assert_conflict_in_both_slot_orders(named, competing, Block::ReusedKey);
}

#[test]
fn private_claim_outranks_disagreement_in_both_slot_orders() {
    let named = br#"{"profiles":{"shared":{"lastVersionId":"a","gameDir":"."},"local":{"lastVersionId":"a","gameDir":"versions/a"},"independent":{"lastVersionId":"b","gameDir":"versions/b"}}}"#;
    let competing = br#"{"profiles":{"first":{"gameDir":"versions/a"}}}"#;
    assert_conflict_in_both_slot_orders(named, competing, Block::PrivateClaim);
}

fn assert_conflict_in_both_slot_orders(named: &[u8], competing: &[u8], reason: Block) {
    let children = [child("a"), child("b")];
    let rows = children.each_ref().map(|candidate| Observed {
        candidate,
        version: Tree::Mutable,
        minecraft: Tree::Absent,
    });
    let decisions = [(named, competing), (competing, named)]
        .map(|(left, right)| associate(&rows, decode(Some(left), Some(right))).unwrap());
    for inventory in &decisions {
        assert_eq!(
            inventory[&children[1].key],
            Ok(GameSource::VersionDirectory)
        );
    }
    let blocked = Err(reason);
    assert_eq!(
        decisions
            .each_ref()
            .map(|inventory| &inventory[&children[0].key]),
        [&blocked, &blocked],
        "a must report the same preferred conflict in either document slot order",
    );
}
