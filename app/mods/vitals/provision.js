// Getting herdr-vitals onto a machine, and asking it: the machine's own shell
// does it, `sh` on macOS and Linux, PowerShell on Windows (which has no sh).
// Which one a machine is, is found out the first time and kept.

import { exec } from "herdr";

// Where the releases are, for every OS.
const RELEASES = "https://github.com/Coopeh/herdr-vitals/releases/download";

// Puts a release on a Unix machine, once: into a folder of its own version,
// so it never touches a herdr-vitals installed for the TUI (it shares its
// sampler and history). Checked against the release's checksums before it's
// used. Prints the binary's path.
const PROVISION = String.raw`
v=$1
dest="$HOME/.local/share/herdr-vitals/app/$v"
bin="$dest/herdr-vitals"
[ -x "$bin" ] && { printf '%s' "$bin"; exit 0; }
case "$(uname -s)" in Darwin) os=darwin ;; Linux) os=linux ;; *) echo "no herdr-vitals for $(uname -s)" >&2; exit 1 ;; esac
case "$(uname -m)" in x86_64|amd64) arch=amd64 ;; arm64|aarch64) arch=arm64 ;; *) echo "no herdr-vitals for $(uname -m)" >&2; exit 1 ;; esac
name="herdr-vitals_$v""_$os""_$arch.tar.gz"
url="${RELEASES}/v$v"
tmp=$(mktemp -d) || exit 1
trap 'rm -rf "$tmp"' EXIT
curl -fsSL "$url/$name" -o "$tmp/$name" && curl -fsSL "$url/checksums.txt" -o "$tmp/sums" || { echo "couldn't download herdr-vitals $v" >&2; exit 1; }
want=$(grep " $name\$" "$tmp/sums" | cut -d' ' -f1)
if command -v sha256sum >/dev/null 2>&1; then have=$(sha256sum "$tmp/$name" | cut -d' ' -f1); else have=$(shasum -a 256 "$tmp/$name" | cut -d' ' -f1); fi
[ -n "$want" ] && [ "$want" = "$have" ] || { echo "herdr-vitals $v didn't match its checksum" >&2; exit 1; }
tar -xzf "$tmp/$name" -C "$tmp" herdr-vitals || exit 1
mkdir -p "$dest" && mv "$tmp/herdr-vitals" "$bin.new" && chmod 755 "$bin.new" && mv "$bin.new" "$bin" || exit 1
printf '%s' "$bin"
`;

// The same for Windows, in PowerShell 5.1 (what every Windows 10 and 11 has:
// no newer syntax). curl.exe and tar.exe come with Windows. Into
// %LOCALAPPDATA%, with the same messages as above.
const provisionWindows = (v) => String.raw`
$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
$code = 0
$v = '${v}'
$dest = Join-Path $env:LOCALAPPDATA "herdr-vitals\app\$v"
$bin = Join-Path $dest 'herdr-vitals.exe'
if (Test-Path -LiteralPath $bin) { [Console]::Out.Write($bin); exit 0 }
$tmp = Join-Path ([IO.Path]::GetTempPath()) ([IO.Path]::GetRandomFileName())
try {
  $cpu = $env:PROCESSOR_ARCHITEW6432
  if (-not $cpu) { $cpu = $env:PROCESSOR_ARCHITECTURE }
  switch ($cpu) { 'AMD64' { $arch = 'amd64' } 'ARM64' { $arch = 'arm64' } default { throw "no herdr-vitals for $cpu" } }
  $name = "herdr-vitals_$($v)_windows_$arch.tar.gz"
  $url = '${RELEASES}/v' + $v
  New-Item -ItemType Directory -Path $tmp | Out-Null
  $archive = Join-Path $tmp $name
  $sums = Join-Path $tmp 'sums'
  & curl.exe -fsSL "$url/$name" -o $archive
  if ($LASTEXITCODE -ne 0) { throw "couldn't download herdr-vitals $v" }
  & curl.exe -fsSL "$url/checksums.txt" -o $sums
  if ($LASTEXITCODE -ne 0) { throw "couldn't download herdr-vitals $v" }
  $want = Get-Content -LiteralPath $sums | Where-Object { $_ -match ('\s' + [regex]::Escape($name) + '$') } | Select-Object -First 1
  if ($want) { $want = ($want -split '\s+')[0].ToLower() }
  $have = (Get-FileHash -Algorithm SHA256 -LiteralPath $archive).Hash.ToLower()
  if (-not $want -or $want -ne $have) { throw "herdr-vitals $v didn't match its checksum" }
  & tar.exe -xzf $archive -C $tmp herdr-vitals.exe
  if ($LASTEXITCODE -ne 0) { throw "couldn't unpack herdr-vitals $v" }
  New-Item -ItemType Directory -Force -Path $dest | Out-Null
  Move-Item -LiteralPath (Join-Path $tmp 'herdr-vitals.exe') -Destination "$bin.new" -Force
  Move-Item -LiteralPath "$bin.new" -Destination $bin -Force
  [Console]::Out.Write($bin)
} catch {
  [Console]::Error.WriteLine($_.Exception.Message)
  $code = 1
} finally {
  Remove-Item -LiteralPath $tmp -Recurse -Force -ErrorAction SilentlyContinue
}
exit $code
`;

// A script as powershell.exe's -EncodedCommand has it: its text in UTF-16LE,
// in base64, so no quoting of it can go wrong on the way. (The text is ASCII,
// which is a byte and a zero a character.)
export function encodeCommand(script) {
  let bytes = "";
  for (const ch of script) {
    const c = ch.charCodeAt(0);
    bytes += String.fromCharCode(c & 0xff, c >> 8);
  }
  return btoa(bytes);
}

// Whether a machine is Windows: it has no `sh` to start (the exec rejects,
// or a shell in between says the command isn't recognized), or its `uname`
// says it's a Unix layer on Windows (Git Bash, MSYS, Cygwin). This computer
// is asked too: the app may run on Windows.
const WINDOWS_UNAME = /MINGW|MSYS|CYGWIN|Windows/i;
const NOT_RECOGNIZED = /is not recognized as|CommandNotFoundException/i;

const lastLine = (r, what) => r.stderr.trim().split("\n").pop() || `${what}: exit ${r.code}`;

// An ask(req, machine) for the herdr-vitals release `version`: one request to
// herdr-vitals on a machine (null: this one), its answer.
export function createAsk(version) {
  const systems = new Map(); // machine ("": this one) → whether it's Windows
  const binaries = new Map(); // machine → the herdr-vitals on it

  const isWindows = (machine) => {
    const k = machine ?? "";
    if (!systems.has(k)) {
      const p = exec("sh", ["-c", "uname -s"], { on: machine }).then(
        (r) => (r.code === 0 ? WINDOWS_UNAME.test(r.stdout) : NOT_RECOGNIZED.test(r.stderr)),
        () => true,
      );
      systems.set(k, p);
    }
    return systems.get(k);
  };

  // The machine's answer, not a verdict on it: a machine that was down when
  // it was asked is asked again, whatever it was taken for.
  const forget = (machine) => {
    binaries.delete(machine ?? "");
    systems.delete(machine ?? "");
  };

  const provision = async (machine) => {
    const r = (await isWindows(machine))
      ? await exec("powershell.exe", ["-NoProfile", "-NonInteractive", "-EncodedCommand", encodeCommand(provisionWindows(version))],
        { on: machine, timeout: 120000 })
      : await exec("sh", ["-c", PROVISION, "sh", version], { on: machine, timeout: 120000 });
    if (r.code !== 0 || !r.stdout.trim()) throw new Error(lastLine(r, "herdr-vitals"));
    return r.stdout.trim();
  };

  const binary = (machine) => {
    const k = machine ?? "";
    if (!binaries.has(k)) {
      const p = provision(machine);
      p.catch(() => forget(machine));
      binaries.set(k, p);
    }
    return binaries.get(k);
  };

  // One run of the machine's herdr-vitals: its result, or { failed } when it
  // couldn't be started at all (Windows starts the binary itself, and a
  // missing one rejects).
  const run = async (json, machine) => {
    const bin = await binary(machine);
    const windows = await isWindows(machine);
    try {
      return await (windows
        ? exec(bin, ["app", json], { on: machine })
        : exec("sh", ["-c", 'exec "$0" app "$1"', bin, json], { on: machine }));
    } catch (failed) {
      return { failed };
    }
  };

  // A binary that was there can go: a container that resets its home folder
  // on restart takes it with it. The remembered path would then fail every
  // request, so a binary that can't be started (sh: 127) makes the machine be
  // forgotten and provisioned again, once per request.
  const gone = (r) => r.failed !== undefined || r.code === 127;

  return async function ask(req, machine) {
    const json = JSON.stringify(req);
    let r = await run(json, machine);
    if (gone(r)) {
      forget(machine);
      r = await run(json, machine);
      if (r.failed !== undefined) throw r.failed;
    }
    let res;
    try {
      res = JSON.parse(r.stdout);
    } catch {
      throw new Error(lastLine(r, "herdr-vitals"));
    }
    if (res?.error) throw new Error(res.error);
    return res;
  };
}
