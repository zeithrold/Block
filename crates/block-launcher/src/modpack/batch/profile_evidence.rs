//! Evidence only. The caller supplies complete members from the admitted root; absence
//! means no such member, never a failed or partial read. No source decision is made here.
use std::{collections::BTreeMap, fmt};

use serde::{
    Deserialize, Deserializer,
    de::{Error as _, MapAccess, Visitor},
};
use serde_json::Value;
use sha2::{Digest as _, Sha256};

const MAX_BYTES: usize = 4 * 1024 * 1024;
const MAX_RECORDS: usize = 256;

#[derive(PartialEq, Eq)]
pub(super) enum Field {
    Missing,
    Unusable,
    Text([u8; 32]),
}

impl Field {
    /// Equality token for an exact decoded spelling, not a normalized path or concrete ID.
    pub(super) fn text(spelling: &str) -> Self {
        Self::Text(Sha256::digest(spelling.as_bytes()).into())
    }
}

impl From<Option<Value>> for Field {
    fn from(value: Option<Value>) -> Self {
        match value {
            None => Self::Missing,
            Some(Value::String(s)) if !s.trim().is_empty() => Self::text(&s),
            Some(_) => Self::Unusable,
        }
    }
}

pub(super) struct Facts {
    pub(super) version: Field,
    pub(super) directory: Field,
}

pub(super) enum Evidence {
    Record(Facts),
    ReusedKeyConflict(Facts, Facts),
}

#[derive(Debug, PartialEq, Eq)]
pub(super) enum DecodeError {
    TooLarge,
    InvalidDocument,
}

/// Slots correspond to `launcher_profiles.json` and `launcher_profiles_microsoft_store.json`.
pub(super) fn decode(
    launcher: Option<&[u8]>,
    microsoft_store: Option<&[u8]>,
) -> Result<Vec<Evidence>, DecodeError> {
    let first = document(launcher)?;
    let mut second = document(microsoft_store)?;
    let mut evidence = Vec::new();
    for (key, record) in first {
        evidence.push(match second.remove(&key) {
            Some(other) if !record.agrees_with(&other) => {
                Evidence::ReusedKeyConflict(record.into(), other.into())
            }
            _ => Evidence::Record(record.into()),
        });
    }
    evidence.extend(second.into_values().map(|r| Evidence::Record(r.into())));
    Ok(evidence)
}

fn document(bytes: Option<&[u8]>) -> Result<BTreeMap<String, Record>, DecodeError> {
    let Some(bytes) = bytes else {
        return Ok(BTreeMap::new());
    };
    if bytes.len() > MAX_BYTES {
        return Err(DecodeError::TooLarge);
    }
    let mut de = serde_json::Deserializer::from_slice(bytes);
    let records = (&mut de)
        .deserialize_map(Document)
        .map_err(|_| DecodeError::InvalidDocument)?;
    de.end().map_err(|_| DecodeError::InvalidDocument)?;
    Ok(records)
}

struct Document;

impl<'de> Visitor<'de> for Document {
    type Value = BTreeMap<String, Record>;
    fn expecting(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str("a launcher profile document")
    }
    fn visit_map<M: MapAccess<'de>>(self, mut map: M) -> Result<Self::Value, M::Error> {
        let mut profiles = None;
        while let Some(key) = map.next_key::<String>()? {
            if key == "profiles" {
                if profiles.is_some() {
                    return Err(M::Error::duplicate_field("profiles"));
                }
                profiles = Some(map.next_value::<Inventory>()?.0);
            } else {
                // Validate the value, including its strings, without retaining it as evidence.
                map.next_value::<Value>()?;
            }
        }
        profiles.ok_or_else(|| M::Error::missing_field("profiles"))
    }
}

#[derive(Deserialize)]
struct Inventory(#[serde(deserialize_with = "records")] BTreeMap<String, Record>);

fn records<'de, D: Deserializer<'de>>(de: D) -> Result<BTreeMap<String, Record>, D::Error> {
    struct Records;
    impl<'de> Visitor<'de> for Records {
        type Value = BTreeMap<String, Record>;
        fn expecting(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
            f.write_str("a profiles object")
        }
        fn visit_map<M: MapAccess<'de>>(self, mut map: M) -> Result<Self::Value, M::Error> {
            let mut records = BTreeMap::new();
            while let Some(key) = map.next_key::<String>()? {
                if records.len() == MAX_RECORDS || records.contains_key(&key) {
                    return Err(M::Error::custom("invalid profile inventory"));
                }
                records.insert(key, map.next_value::<Record>()?);
            }
            Ok(records)
        }
    }
    de.deserialize_map(Records)
}

#[derive(Default)]
struct Record {
    version: Option<Value>,
    directory: Option<Value>,
}

impl Record {
    fn agrees_with(&self, other: &Self) -> bool {
        // Non-strings cannot establish agreement, even if their parsed values compare equal.
        let agree = |left: &Option<Value>, right: &Option<Value>| match (left, right) {
            (None, None) => true,
            (Some(Value::String(a)), Some(Value::String(b))) => a == b,
            _ => false,
        };
        agree(&self.version, &other.version) && agree(&self.directory, &other.directory)
    }
}

impl<'de> Deserialize<'de> for Record {
    fn deserialize<D: Deserializer<'de>>(de: D) -> Result<Self, D::Error> {
        struct Fields;
        impl<'de> Visitor<'de> for Fields {
            type Value = Record;
            fn expecting(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
                f.write_str("a launcher profile record")
            }
            fn visit_map<M: MapAccess<'de>>(self, mut map: M) -> Result<Record, M::Error> {
                let mut record = Record::default();
                while let Some(key) = map.next_key::<String>()? {
                    let value = map.next_value::<Value>()?;
                    let slot = match key.as_str() {
                        "lastVersionId" => &mut record.version,
                        "gameDir" => &mut record.directory,
                        _ => continue,
                    };
                    if slot.replace(value).is_some() {
                        return Err(M::Error::custom("duplicate profile field"));
                    }
                }
                Ok(record)
            }
        }
        de.deserialize_map(Fields)
    }
}

impl From<Record> for Facts {
    fn from(record: Record) -> Self {
        Self {
            version: record.version.into(),
            directory: record.directory.into(),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn limits_apply_to_each_complete_document_including_empty_records() {
        let mut doc = br#"{"profiles":{}}"#.to_vec();
        doc.resize(4_194_304, b' ');
        assert!(decode(Some(&doc), Some(&doc)).unwrap().is_empty());
        doc.push(b' ');
        assert_eq!(decode(None, Some(&doc)).err(), Some(DecodeError::TooLarge));

        let inventory = |start, end| {
            let rows = (start..end)
                .map(|i| format!(r#""{i}":{{}}"#))
                .collect::<Vec<_>>();
            format!(r#"{{"profiles":{{{}}}}}"#, rows.join(","))
        };
        let a = inventory(0, 256);
        let b = inventory(256, 512);
        assert_eq!(
            decode(Some(a.as_bytes()), Some(b.as_bytes()))
                .unwrap()
                .len(),
            512
        );
        assert!(decode(Some(inventory(0, 257).as_bytes()), None).is_err());
    }

    #[test]
    fn invalid_member_discards_the_pair() {
        let good = br#"{"profiles":{"garden":{"lastVersionId":"A"}}}"#;
        for bad in [
            r#"{"profiles":{},"profiles":{}}"#,
            r#"{"profiles":{"a":{},"\u0061":{}}}"#,
            r#"{"profiles":{"a":{"gameDir":null,"gameDir":"."}}}"#,
            r#"{"profiles":{"a":{"lastVersionId":"A","lastVersionId":"A"}}}"#,
            "{}",
            "[{}]",
            r#"{"profiles":[]}"#,
            r#"{"profiles":{"a":[]}}"#,
            r#"{"profiles":{"a":null}}"#,
            r#"{"profiles":{}"#,
            r#"{"profiles":{}} {}"#,
            r#"{"profiles":{},"settings":[1,]}"#,
        ] {
            assert_eq!(
                decode(Some(good), Some(bad.as_bytes())).err(),
                Some(DecodeError::InvalidDocument)
            );
        }
    }

    #[test]
    fn reused_key_compares_only_relevant_facts_and_keeps_both_sides() {
        let first =
            br#"{"profiles":{"garden":{"lastVersionId":"A","gameDir":".","name":"Spring"}}}"#;
        let agreeing = br#"{"settings":{"zoom":1},"profiles":{"garden":{"lastVersionId":"\u0041","gameDir":".","name":"Summer","zoom":[2]}}}"#;
        let conflicting =
            br#"{"profiles":{"garden":{"lastVersionId":"B","gameDir":"versions/A"}}}"#;
        let same = decode(Some(first), Some(agreeing)).unwrap();
        assert!(
            matches!(&same[..], [Evidence::Record(f)] if f.version == Field::text("A") && f.directory == Field::text("."))
        );
        let different = decode(Some(first), Some(conflicting)).unwrap();
        assert!(matches!(&different[..], [Evidence::ReusedKeyConflict(a,b)]
            if a.version == Field::text("A") && a.directory == Field::text(".")
            && b.version == Field::text("B") && b.directory == Field::text("versions/A")));

        let left = br#"{"profiles":{"garden":{"lastVersionId":1.0,"gameDir":"."}}}"#;
        let right =
            br#"{"profiles":{"garden":{"lastVersionId":1.00000000000000001,"gameDir":"."}}}"#;
        let decimals = decode(Some(left), Some(right)).unwrap();
        assert!(matches!(&decimals[..], [Evidence::ReusedKeyConflict(a,b)]
            if [a,b].iter().all(|f| f.version == Field::Unusable && f.directory == Field::text("."))));
    }

    #[test]
    fn unusable_field_does_not_erase_the_other_association_fact() {
        for (json, version, directory) in [
            (r#"{"lastVersionId":"A"}"#, Field::text("A"), Field::Missing),
            (
                r#"{"lastVersionId":"A","gameDir":null}"#,
                Field::text("A"),
                Field::Unusable,
            ),
            (
                r#"{"lastVersionId":"A","gameDir":" "}"#,
                Field::text("A"),
                Field::Unusable,
            ),
            (
                r#"{"lastVersionId":7,"gameDir":"versions/A"}"#,
                Field::Unusable,
                Field::text("versions/A"),
            ),
            (
                r#"{"gameDir":" versions/A"}"#,
                Field::Missing,
                Field::text(" versions/A"),
            ),
        ] {
            let doc = format!(r#"{{"profiles":{{"garden":{json}}}}}"#);
            let rows = decode(None, Some(doc.as_bytes())).unwrap();
            assert!(
                matches!(&rows[..], [Evidence::Record(f)] if f.version == version && f.directory == directory)
            );
        }
    }
}
