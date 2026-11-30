//! Hash exactly the bytes consumed for an archive snapshot or overlay.
use std::io::{Read, Write};

use sha2::{Digest as _, Sha256};
use tokio_util::sync::CancellationToken;

pub(super) fn hash_copy(
    mut input: impl Read,
    mut output: impl Write,
    cancel: &CancellationToken,
) -> anyhow::Result<(u64, [u8; 32])> {
    let mut digest = Sha256::new();
    let mut size = 0;
    let mut buffer = [0; 64 * 1024];
    loop {
        super::check_cancel(cancel)?;
        let count = input.read(&mut buffer)?;
        super::check_cancel(cancel)?;
        if count == 0 {
            return Ok((size, digest.finalize().into()));
        }
        output.write_all(&buffer[..count])?;
        digest.update(&buffer[..count]);
        size += u64::try_from(count)?;
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use anyhow::Context as _;
    use std::io;

    /// The first delivered bytes are the acknowledgement, not a timer.
    struct StopAfterDelivery<'a> {
        cancel: &'a CancellationToken,
        received: Vec<u8>,
    }

    impl Write for StopAfterDelivery<'_> {
        fn write(&mut self, bytes: &[u8]) -> io::Result<usize> {
            self.received.extend_from_slice(bytes);
            self.cancel.cancel();
            Ok(bytes.len())
        }
        fn flush(&mut self) -> io::Result<()> {
            Ok(())
        }
    }

    #[test]
    fn cancellation_after_delivery_stops_intake_without_returning_a_digest() -> anyhow::Result<()> {
        let content = vec![b'x'; 256 * 1024];
        let mut input = content.as_slice();
        let cancel = CancellationToken::new();
        let mut sink = StopAfterDelivery {
            cancel: &cancel,
            received: Vec::new(),
        };
        let error = hash_copy(&mut input, &mut sink, &cancel)
            .err()
            .context("completed a cancelled digest")?;
        assert_eq!(error.to_string(), "pack import cancelled");
        assert!(!sink.received.is_empty());
        assert!(!input.is_empty(), "continued to EOF after cancellation");
        assert_eq!(
            sink.received.as_slice(),
            &content[..content.len() - input.len()]
        );
        Ok(())
    }
}
