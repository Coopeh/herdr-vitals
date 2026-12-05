package main

import (
	"testing"
	"time"
	"unsafe"
)

// Read without a probe, this machine comes out as a Linux one would: its
// cores, memory and disks.
func TestNativeReadsThisMachine(t *testing.T) {
	sec := nativeSections()
	for _, name := range []string{"host", "release", "stat", "meminfo", "uptime", "df"} {
		if len(sec[name]) == 0 {
			t.Errorf("no %s section", name)
		}
	}
	s := parseSample(sec, time.Now())
	if s.OS != "windows" || s.Hostname == "" || s.Kernel == "" || s.Arch == "" {
		t.Errorf("host: %q %q %q %q", s.OS, s.Hostname, s.Kernel, s.Arch)
	}
	if s.Cores == 0 || len(s.PerCore) != s.Cores || s.CPU.total() == 0 {
		t.Errorf("cpu: %d cores, %d counted, %d ticks", s.Cores, len(s.PerCore), s.CPU.total())
	}
	if s.MemTotal == 0 || s.MemAvail == 0 || s.MemAvail > s.MemTotal || s.Uptime <= 0 {
		t.Errorf("memory %d of %d, up %v", s.MemAvail, s.MemTotal, s.Uptime)
	}
	if len(s.Disks) == 0 {
		t.Error("no disks")
	}
}

// Two readings a moment apart give a CPU share to draw.
func TestNativeCPUShare(t *testing.T) {
	a := parseSample(nativeSections(), time.Now())
	time.Sleep(300 * time.Millisecond)
	b := parseSample(nativeSections(), time.Now())
	if busy, _ := cpuShare(a.CPU, b.CPU); busy < 0 || busy > 100 {
		t.Errorf("cpu share %v", busy)
	}
}

// The network table's rows are read at the size Windows lays them out.
func TestMibIfRow2Size(t *testing.T) {
	if n := unsafe.Sizeof(mibIfRow2{}); n != 1352 {
		t.Errorf("MIB_IF_ROW2 is %d bytes, want 1352", n)
	}
}
