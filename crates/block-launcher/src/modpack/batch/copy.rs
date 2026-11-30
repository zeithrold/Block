//! Land one regular file in a private stage, not an instance or a game directory.

use std::{
    io::{self, Read, Write as _},
    path::Path,
};

use anyhow::{Context as _, Result};
use sha2::{Digest as _, Sha256};

use super::budget::ProjectedBytes;
use crate::{
    CancellationToken,
    modpack::{Sha256Digest, archive::check_cancel},
};

/// Facts from one accepted projection. The caller has already charged this
/// destination once, validated its path and created its stable private parent.
pub(in crate::modpack) struct ProjectedFile<'a> {
    pub(in crate::modpack) destination: &'a Path,
    pub(in crate::modpack) length: ProjectedBytes,
    pub(in crate::modpack) expected_sha256: Option<Sha256Digest>,
}

impl ProjectedFile<'_> {
    /// The reader must expose the entire member from immutable admitted bytes,
    /// including any terminal read error, not an already size-limited prefix.
    /// Return the actual digest only after file sync and no-clobber publication.
    pub(in crate::modpack) fn write(
        self,
        source: impl Read,
        cancel: &CancellationToken,
    ) -> Result<Sha256Digest> {
        check_cancel(cancel)?;
        let parent = self.destination.parent().context("missing stage parent")?;
        let mut temp = tempfile::Builder::new()
            .prefix(".block-copy-")
            .tempfile_in(parent)?;
        let mut digest = Sha256::new();
        let mut payload = source.take(self.length.0);
        let mut buffer = [0; 64 * 1024];
        while payload.limit() != 0 {
            check_cancel(cancel)?;
            let count = payload.read(&mut buffer)?;
            if count == 0 {
                return Err(io::Error::from(io::ErrorKind::UnexpectedEof).into());
            }
            temp.as_file_mut().write_all(&buffer[..count])?;
            digest.update(&buffer[..count]);
        }

        // Take's EOF is synthetic. Only the original reader can establish
        // that this member really ended cleanly, including a zero-byte member.
        check_cancel(cancel)?;
        if payload.into_inner().read(&mut [0])? != 0 {
            return Err(
                io::Error::new(io::ErrorKind::InvalidData, "excess projected bytes").into(),
            );
        }
        let actual = Sha256Digest(digest.finalize().into());
        if self
            .expected_sha256
            .is_some_and(|expected| expected != actual)
        {
            return Err(
                io::Error::new(io::ErrorKind::InvalidData, "projected digest mismatch").into(),
            );
        }
        temp.as_file().sync_all()?;
        check_cancel(cancel)?;
        temp.persist_noclobber(self.destination)
            .map_err(|failure| failure.error)?;
        Ok(actual)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::fs;

    const ABC: Sha256Digest = Sha256Digest([
        0xba, 0x78, 0x16, 0xbf, 0x8f, 0x01, 0xcf, 0xea, 0x41, 0x41, 0x40, 0xde, 0x5d, 0xae, 0x22,
        0x23, 0xb0, 0x03, 0x61, 0xa3, 0x96, 0x17, 0x7a, 0x9c, 0xb4, 0x10, 0xff, 0x61, 0xf2, 0x00,
        0x15, 0xad,
    ]);

    fn projected(destination: &Path, length: u64) -> ProjectedFile<'_> {
        ProjectedFile {
            destination,
            length: ProjectedBytes(length),
            expected_sha256: None,
        }
    }

    #[test]
    fn publishes_exact_content_and_returns_actual_digest_with_or_without_preview() -> Result<()> {
        let stage = tempfile::tempdir()?;
        for (name, expected) in [("known", Some(ABC)), ("unknown", None)] {
            let path = stage.path().join(name);
            let file = ProjectedFile {
                expected_sha256: expected,
                ..projected(&path, 3)
            };
            assert_eq!(file.write(&b"abc"[..], &CancellationToken::new())?, ABC);
            assert_eq!(fs::read(path)?, b"abc");
        }
        Ok(())
    }

    #[test]
    fn rejects_short_excess_and_wrong_digest_without_landing() -> Result<()> {
        let stage = tempfile::tempdir()?;
        let path = stage.path().join("output");
        for (bytes, expected, kind) in [
            (&b"ab"[..], None, io::ErrorKind::UnexpectedEof),
            (&b"abcd"[..], None, io::ErrorKind::InvalidData),
            (&b"xyz"[..], Some(ABC), io::ErrorKind::InvalidData),
        ] {
            let file = ProjectedFile {
                expected_sha256: expected,
                ..projected(&path, 3)
            };
            let err = file.write(bytes, &CancellationToken::new()).unwrap_err();
            assert_eq!(err.downcast::<io::Error>()?.kind(), kind);
            assert!(fs::read_dir(stage.path())?.next().is_none());
        }
        Ok(())
    }

    struct End<F>(F);

    impl<F: FnMut() -> io::Result<usize>> Read for End<F> {
        fn read(&mut self, _: &mut [u8]) -> io::Result<usize> {
            self.0()
        }
    }

    #[test]
    fn preserves_terminal_reader_error_even_at_exact_or_zero_length() -> Result<()> {
        let stage = tempfile::tempdir()?;
        let path = stage.path().join("output");
        for size in [0, 90_000] {
            let input = io::repeat(0x43).take(size).chain(End(|| {
                Err(io::Error::new(io::ErrorKind::InvalidData, "reader trailer"))
            }));
            let err = projected(&path, size)
                .write(input, &CancellationToken::new())
                .unwrap_err();
            assert_eq!(err.downcast::<io::Error>()?.to_string(), "reader trailer");
            assert!(fs::read_dir(stage.path())?.next().is_none());
        }
        Ok(())
    }

    #[test]
    fn cancellation_at_real_eof_discards_only_the_private_copy() -> Result<()> {
        let stage = tempfile::tempdir()?;
        let path = stage.path().join("output");
        let sibling = stage.path().join("prior");
        fs::write(&sibling, b"retained")?;
        let cancel = CancellationToken::new();
        let input = (&b"abc"[..]).chain(End(|| {
            assert!(!path.try_exists()?);
            let private = fs::read_dir(stage.path())?
                .collect::<io::Result<Vec<_>>>()?
                .into_iter()
                .find(|entry| entry.path() != sibling)
                .expect("complete bytes staged beside the destination");
            assert_eq!(fs::read(private.path())?, b"abc");
            cancel.cancel();
            Ok(0)
        }));
        let err = projected(&path, 3).write(input, &cancel).unwrap_err();
        assert_eq!(err.to_string(), "pack import cancelled");
        assert_eq!(fs::read(sibling)?, b"retained");
        assert_eq!(fs::read_dir(stage.path())?.count(), 1);
        Ok(())
    }

    #[test]
    fn conflicting_destination_is_not_replaced_or_removed() -> Result<()> {
        let stage = tempfile::tempdir()?;
        let path = stage.path().join("prior");
        fs::write(&path, b"retained")?;
        let err = projected(&path, 3)
            .write(&b"abc"[..], &CancellationToken::new())
            .unwrap_err();
        assert_eq!(
            err.downcast::<io::Error>()?.kind(),
            io::ErrorKind::AlreadyExists
        );
        assert_eq!(fs::read(path)?, b"retained");
        assert_eq!(fs::read_dir(stage.path())?.count(), 1);
        Ok(())
    }
}
