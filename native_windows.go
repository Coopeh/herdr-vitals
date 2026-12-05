package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// On Windows, as on Linux, this machine is read by the sampler itself, with
// no shell: the sections are /proc's, in the same shape, made from the
// system's counters, so parseSample reads them as Linux's. There's no load
// average on Windows: it's left out, and reads zero.

// nativeLite is whether this machine can be read without the probe.
func nativeLite() bool { return true }

// watchNative is watch for this machine, lite, without the probe.
func watchNative(ctx context.Context, i int, interval time.Duration, out chan<- frameMsg) {
	wait := interval / 4 // the second round soon, as the probe has it
	for {
		if !send(ctx, out, frameMsg{host: i, status: "live", sample: parseSample(nativeSections(), time.Now())}) {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		wait = interval
	}
}

// nativeSections is a round of the lite probe, read here.
func nativeSections() map[string][]string {
	host, _ := os.Hostname()
	build, release := windowsVersion()
	sec := map[string][]string{
		"os":        {"windows"},
		"host":      {host, build, unameArch()},
		"stat":      statLines(),
		"meminfo":   meminfoLines(),
		"uptime":    {fmt.Sprintf("%.2f 0.00", float64(sinceBoot())/1000)},
		"netdev":    netdevLines(),
		"diskstats": diskstatsLines(),
		"df":        dfLines(),
		"gpu":       gpuLines(),
	}
	if release != "" {
		sec["release"] = []string{release}
	}
	return sec
}

// unameArch is the machine as uname -m says it.
func unameArch() string {
	switch runtime.GOARCH {
	case "amd64":
		return "x86_64"
	case "arm64":
		return "aarch64"
	}
	return runtime.GOARCH
}

// windowsVersion is the OS build ("10.0.26300") and what the registry calls
// the release ("Windows 11 Pro 25H2").
func windowsVersion() (build, release string) {
	v := windows.RtlGetVersion()
	build = fmt.Sprintf("%d.%d.%d", v.MajorVersion, v.MinorVersion, v.BuildNumber)
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Windows NT\CurrentVersion`, registry.QUERY_VALUE)
	if err != nil {
		return build, ""
	}
	defer k.Close()
	name, _, _ := k.GetStringValue("ProductName")
	// Windows 11 still says "Windows 10" here: its builds start at 22000.
	if v.BuildNumber >= 22000 {
		name = strings.Replace(name, "Windows 10", "Windows 11", 1)
	}
	ver, _, _ := k.GetStringValue("DisplayVersion")
	return build, strings.TrimSpace(name + " " + ver)
}

// statLines is /proc/stat's cpu lines: all the processors, then each. The
// times are 100ns, not ticks: only their shares are read. Kernel time takes
// in the idle time, so the system's is what's left.
func statLines() []string {
	var out []string
	if idle, kernel, user, ok := systemTimes(); ok {
		out = append(out, cpuLine("cpu", user, kernel-min(idle, kernel), idle, 0, 0))
	}
	for i, p := range processorTimes() {
		busy := max(0, p.Kernel-p.Idle-p.DPC-p.Interrupt)
		out = append(out, cpuLine("cpu"+strconv.Itoa(i), uint64(p.User), uint64(busy), uint64(p.Idle), uint64(p.Interrupt), uint64(p.DPC)))
	}
	return out
}

// cpuLine is a line of /proc/stat: user, nice, system, idle, iowait, irq,
// softirq, steal.
func cpuLine(name string, user, system, idle, irq, softirq uint64) string {
	return fmt.Sprintf("%s %d 0 %d %d 0 %d %d 0", name, user, system, idle, irq, softirq)
}

// meminfoLines is /proc/meminfo's lines, in kB. Swap is the page file: the
// memory GlobalMemoryStatusEx's page file figure takes in, taken out; how much
// of it is in use, from the page files themselves (none, if they can't be
// asked).
func meminfoLines() []string {
	m, ok := memoryNow()
	if !ok {
		return nil
	}
	swapTotal := m.TotalPageFile - min(m.TotalPageFile, m.TotalPhys)
	_, swapUsed, _ := pageFileUse()
	swapUsed = min(swapUsed, swapTotal)
	kb := func(name string, bytes uint64) string { return fmt.Sprintf("%s: %d kB", name, bytes/1024) }
	return []string{kb("MemTotal", m.TotalPhys), kb("MemAvailable", m.AvailPhys), kb("SwapTotal", swapTotal), kb("SwapFree", swapTotal-swapUsed)}
}

// nvidiaSMI is where nvidia-smi is, found once ("" if it isn't there).
var nvidiaSMI = sync.OnceValue(func() string {
	p, _ := exec.LookPath("nvidia-smi")
	return p
})

// gpuLines is what the probe's @@gpu has: a line a GPU, from nvidia-smi if
// it's there.
func gpuLines() []string {
	exe := nvidiaSMI()
	if exe == "" {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	// nosemgrep: go.lang.security.audit.dangerous-exec-command.dangerous-exec-command -- exe is nvidia-smi, found by its fixed name
	cmd := exec.CommandContext(ctx, exe, "--query-gpu=utilization.gpu,memory.used,memory.total,temperature.gpu", "--format=csv,noheader,nounits")
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW, HideWindow: true}
	data, err := cmd.Output()
	if err != nil {
		return nil
	}
	var out []string
	for _, l := range strings.Split(string(data), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}
