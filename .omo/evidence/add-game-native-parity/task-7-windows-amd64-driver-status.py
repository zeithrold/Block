"""One read-only desktop-driver route preflight; never starts a driver or desktop."""
import base64
from pathlib import Path
import re
import shlex
import subprocess
import sys

keys = re.findall(r"^(?:export\s+)?WINDOWS_AMD64_SSH\s*=\s*(.*)$", Path(".env").read_text(), re.M)
if len(keys) != 1:
    sys.exit("ENDPOINT_DEFINITION_NOT_UNIQUE")
fields = shlex.split(keys[0], comments=True)
if len(fields) != 1 or not re.fullmatch(r"[A-Za-z0-9_.-]+@[A-Za-z0-9_.-]+", fields[0]):
    sys.exit("ENDPOINT_FORMAT_NOT_APPROVED")

probe = r"""
if ($env:PROCESSOR_ARCHITECTURE -cne 'AMD64') {
  Write-Output 'WINDOWS_AMD64_NOT_CONFIRMED'
  exit 21
}
Write-Output 'WINDOWS_AMD64_CONFIRMED'
$driver = Get-Command cua-driver.exe -CommandType Application -ErrorAction SilentlyContinue | Select-Object -First 1
if (-not $driver) {
  Write-Output 'CUA_DRIVER_EXE_NOT_RESOLVED_ON_SSH_PATH'
  exit 22
}
Write-Output 'CUA_DRIVER_EXE_RESOLVED_ON_SSH_PATH'
& $driver.Source autostart status
exit $LASTEXITCODE
"""
encoded = base64.b64encode(probe.encode("utf-16le")).decode("ascii")
args = ["/usr/bin/ssh", "-T", "-o", "BatchMode=yes", "-o", "StrictHostKeyChecking=yes",
        "-o", "UpdateHostKeys=no", "-o", "ClearAllForwardings=yes", "-o", "ForwardAgent=no",
        "-o", "ForwardX11=no", "-o", "ConnectTimeout=5", "-o", "ConnectionAttempts=1",
        fields[0], "powershell.exe", "-NoLogo", "-NoProfile", "-NonInteractive", "-EncodedCommand", encoded]
print("surface=Windows AMD64 documented SSH / existing Cua Driver autostart status only")
print("endpoint_selector=WINDOWS_AMD64_SSH (endpoint not retained)")
print("deadline_seconds=18")
try:
    r = subprocess.run(args, stdin=subprocess.DEVNULL, capture_output=True, timeout=18)
except subprocess.TimeoutExpired:
    sys.exit("LOCAL_DEADLINE_EXPIRED")
markers = {"WINDOWS_AMD64_NOT_CONFIRMED", "WINDOWS_AMD64_CONFIRMED",
           "CUA_DRIVER_EXE_NOT_RESOLVED_ON_SSH_PATH", "CUA_DRIVER_EXE_RESOLVED_ON_SSH_PATH"}
for line in r.stdout.decode("ascii", "ignore").splitlines():
    if line.strip() in markers:
        print(line.strip())
    elif line.strip():
        print("STATUS_LINE_REDACTED (not an attestation of authorization, connectivity or lock state)")
err = r.stderr.lower()
if b"denied" in err or b"not authorized" in err or b"host key verification failed" in err:
    print("SSH_OR_COMMAND_ACCESS_DENIED")
elif b"timed out" in err:
    print("SSH_OR_COMMAND_TIMED_OUT")
print(f"stderr_present={bool(err)}")
print(f"ssh_exit={r.returncode}")
sys.exit(r.returncode)
