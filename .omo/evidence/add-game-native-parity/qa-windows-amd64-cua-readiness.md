# Windows AMD64 Cua Driver readiness — November 28, 2026

**Interactive desktop readiness: blocked.** The documented authenticated SSH route confirmed AMD64 and ran Cua Driver 0.65.0 from the recorded per-user path (exit 0). The read-only status check of the documented named pipe reported `Cua Driver daemon is not running` (exit 1); it did not establish a reachable interactive driver. This does not establish whether the intended desktop is connected, locked, or absent.

**Missing prerequisite:** an already-authorized, nonprompting route to the intended Windows AMD64 test desktop that can attest it is connected and unlocked for this run. Stop at this gate. No other host, scheduled task, session setup, permission change, unlock, daemon start/autostart, listener exposure, capture, input, Block launch, source transfer, Git or checkout operation. No native product verdict.

## manualQa

### surfaceEvidence

| Scenario id | Criterion reference | Surface | Exact invocation | Verdict | artifactRefs |
|---|---|---|---|---|---|
| WCR-1 | Task 7 desktop gate: resolve and execute the documented CLI without a PATH dependency | Windows AMD64 authenticated noninteractive SSH → per-user CLI | SSH options and literal PowerShell below; `& $exe --version` | passed — 0.65.0, exit 0 | WCR-T |
| WCR-2 | Task 7 desktop gate: establish an authorized, connected, unlocked route without prompting or altering the host | Same SSH context → existing Cua Driver named-pipe status | Same invocation below; `& $exe status --socket '\\.\pipe\cua-driver'` | blocked — daemon not reachable on that route; no desktop attestation | WCR-T |

### adversarialCases

| Scenario id | Criterion reference | Adversarial class | Expected behavior | Verdict | artifactRefs |
|---|---|---|---|---|---|
| WCR-A1 | WCR-2 | False readiness from a working CLI with no reachable interactive daemon | CLI success must not offset a negative status or justify a fallback that alters state. | passed — the negative gate was enforced; no further host probe. This is not a desktop-readiness pass. | WCR-T |

### artifactRefs

| Id | Kind | Description | Path |
|---|---|---|---|
| WCR-T | Reduced CLI transcript | Exact remote commands, approved transport options, retained output, and exit codes from the one live probe | `qa-windows-amd64-cua-readiness.md#transcript` |

## Transcript

From the Block workspace, a Python 3 here-document parsed the single `.env` entry `WINDOWS_AMD64_SSH` (validated as one `user@host` selector; value not retained in evidence). It invoked the following with stdin closed, UTF-16LE/Base64 PowerShell, and a 20-second subprocess deadline:

```sh
/usr/bin/ssh -T -o BatchMode=yes -o StrictHostKeyChecking=yes \
  -o UpdateHostKeys=no -o ClearAllForwardings=yes -o ForwardAgent=no \
  -o ForwardX11=no -o ConnectTimeout=5 -o ConnectionAttempts=1 \
  -o NumberOfPasswordPrompts=0 "$WINDOWS_AMD64_SSH" \
  powershell.exe -NoLogo -NoProfile -NonInteractive -EncodedCommand "$encoded"
```

```powershell
if ($env:PROCESSOR_ARCHITECTURE -cne 'AMD64') { Write-Output 'AMD64_NOT_CONFIRMED'; exit 21 }
Write-Output 'AMD64_CONFIRMED'
$env:DO_NOT_TRACK = '1'
$env:CUA_DRIVER_RS_UPDATE_CHECK = 'false'
$exe = Join-Path $env:LOCALAPPDATA 'Programs\Cua\cua-driver\bin\cua-driver.exe'
& $exe --version
$v = $LASTEXITCODE
Write-Output "version_exit=$v"
if ($v -ne 0 -or $null -eq $v) { exit 22 }
& $exe status --socket '\\.\pipe\cua-driver'
$s = $LASTEXITCODE
Write-Output "status_exit=$s"
exit $s
```

```text
stdout: AMD64_CONFIRMED
stdout: cua-driver 0.65.0
stdout: version_exit=0
stdout: status_exit=1
stdout_other_lines_omitted=0
stderr: Cua Driver daemon is not running
stderr_other_lines_omitted=2
ssh_exit=1
local_exit=1
```
