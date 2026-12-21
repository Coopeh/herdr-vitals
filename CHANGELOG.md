# Changelog

## Unreleased

- **A machine that loses herdr-vitals gets it back.** The Herdr app's Vitals
  window used to keep the path it had installed herdr-vitals at for as long
  as the app ran, so a machine that lost the file (a container that resets
  its home folder on restart) showed `not found` until the app restarted. It
  now installs it again and asks once more.

## 0.3.1-win.2

- **GPUs in the Herdr app.** The Vitals window shows each GPU a machine
  has: its use as a meter, coloured by its use and heat, with its memory
  and temperature where the GPU reports them. A Mac's GPU is
  read from the I/O Registry's accelerator statistics, with no root: its use
  and the memory it has in use, as it shares the machine's memory and keeps
  its temperature to root. On Linux, a machine read without the probe now
  asks nvidia-smi too. A machine with no GPU shows no GPU section. The
  reading's GPU keys are lower case (`util`, `memUsed`, `memTotal`, `temp`),
  with a `level` (ok, warn, hot) as each disk has.

## 0.3.1-win.1

- **Windows.** herdr-vitals builds for Windows (amd64, arm64) and the Herdr
  app's Vitals window shows a Windows machine: its cores, memory, page file,
  disks, network and GPU, read from the system's counters with no shell. The
  mod puts the release on the machine with PowerShell the first time, from
  this fork's releases. There's no load on Windows, so that row is left out.
  The sampler is started detached, except inside a job that ends its
  processes when it closes and allows no breakaway (herdr-core runs commands
  in one): there it isn't started, and readings have no history.

## 0.3.1 - 2026-11-04

- The volumes cryptexd mounts on macOS (Metal's toolchain, among others)
  aren't listed as disks: they're always nearly full, and not where your
  files are. Thanks, @LeandroMAcosta!

## 0.3.0 - 2026-11-01

- **In the Herdr app.** A Vitals mod (in `app/`): ⌘⌥V opens a window that
  stays beside your work, on the machine of the agent you're in, any other
  a dropdown away. Its CPU as a graphic equalizer, a band a core (on a Mac,
  the last 40 seconds), with peaks that hold and fall; memory, swap, load
  and network as meters; its disks; a word on how it's doing. Compact for
  the CPU, memory and disk at a glance. A reading every 2 seconds while
  it's open. It fetches the herdr-vitals it needs onto each machine by
  itself. `sh install.sh --app` installs it (`--tui` the plugin; no flag,
  both).
- **`herdr-vitals app JSON`**: what the mod runs, a reading of this machine
  against the last one asked for, from the plugin's own code.
- The sampler starts as a systemd user unit of its own on Linux, so it
  outlives herdr-core's commands; and keeps going while the app's Vitals
  reads a machine with no herdr TUI.
- macOS's recovery volume and Xcode's simulator runtimes aren't listed as
  disks: they're always nearly full, and not where your files are.

## 0.2.0 - 2026-10-20

- **Your agents' AI usage and limits** (`a`): every account your Claude and
  Codex agents run on, as graphs on one clock: its session, week and
  per-model (Fable) limits and when they reset, its agents' tokens a
  minute, and how full each limit has been; then every agent's session on
  the same clock. The last three hours, or with `z` the day. `enter` goes
  to an agent. No clauth needed; with it, its names and its idle accounts.
- **On the machines' screen:** an AI card among the machines, or with one
  machine, the accounts in its details (every limit, or each week, as room
  allows). The header names the account nearest a limit.
- **A toast at 80% of an account's limit**, and at 95%, until it resets.
- **Screens scroll** when they don't fit: the details and the Agents screen
  (↑↓, PgUp/PgDn, Home/End, the wheel), saying what's above and below.
- **Easier to read in a pane:** small graphs, the name on its own line,
  gauges whose fill reads by shape as well as colour.
- **The pane's key closes it** again however it was opened.
- Usage graphs are smoothed over five minutes, and a rare burst (a session
  resumed, its context cached at once) runs off the top rather than
  flattening the rest.
- An account Anthropic turns away is asked again when it says, not later.

## 0.1.0 - 2026-10-20

First release.

- **A card for every machine:** this one, herdr's saved machines and any in
  `config.json`, with CPU, load a core, memory, swap, GPUs, disks, disk and
  network traffic and the busiest process. Details on Enter: graphs framed
  by what reaches their top, each core, every filesystem.
- **Disks before they're full:** when each filesystem will be, at the rate
  it's been filling.
- **Toasts when a machine runs low:** CPU above 90% for two minutes, memory
  above 90%, a disk 90% full or full within a day. Each once, until it eases
  off.
- **A sampler in the background**, started with herdr, one at a time, gone
  when herdr goes, so the monitor opens on full graphs; about 0.1% of a
  core for this machine, read straight from `/proc`.
- **The last day:** `z` in the details, a point a minute.
- **Every process, the whole screen:** `t`, by CPU or memory.
- **A popup or a pane** beside yours (`herdr-vitals.pane`, again to close);
  a pane a line high is one line of every machine's load.
- **With herdr-recap:** its header shows this machine's CPU and memory
  (`herdr-vitals stream`), and a click opens this popup and comes back.
- Linux and macOS, here and over ssh, with nothing to install on servers.
