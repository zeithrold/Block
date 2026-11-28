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
