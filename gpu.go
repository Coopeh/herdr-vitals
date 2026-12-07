package main

import (
	"context"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// A GPU's reading, from one of two places: nvidia-smi on Linux and Windows
// (the probe's @@gpu section, a CSV line a GPU), or a Mac's IOAccelerator
// statistics in the I/O Registry (@@agx, one ioreg line a GPU). A Mac's GPU
// shares the machine's memory and says nothing of its temperature without
// root, so there MemTotal and Temp are 0: not known.
type gpu struct {
	Util     float64 `json:"util"`     // %
	MemUsed  float64 `json:"memUsed"`  // MiB
	MemTotal float64 `json:"memTotal"` // MiB; 0 if not known
	Temp     float64 `json:"temp"`     // °C; 0 if not known
}

// nvidiaQuery is what nvidia-smi is asked, in the order @@gpu's columns are.
var nvidiaQuery = []string{"--query-gpu=utilization.gpu,memory.used,memory.total,temperature.gpu", "--format=csv,noheader,nounits"}

// nvidiaSMI is where nvidia-smi is, found once ("" if it isn't there).
var nvidiaSMI = sync.OnceValue(func() string {
	p, _ := exec.LookPath("nvidia-smi")
	return p
})

// gpuLines is what the probe's @@gpu has, read here: a line a GPU, from
// nvidia-smi if it's there.
func gpuLines() []string {
	exe := nvidiaSMI()
	if exe == "" {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	// nosemgrep: go.lang.security.audit.dangerous-exec-command.dangerous-exec-command -- exe is nvidia-smi, found by its fixed name
	cmd := exec.CommandContext(ctx, exe, nvidiaQuery...)
	noWindow(cmd)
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

var (
	agxUtilRE = regexp.MustCompile(`"Device Utilization %"=(\d+)`)
	// The closing quote keeps "In use system memory (driver)" out.
	agxMemRE = regexp.MustCompile(`"In use system memory"=(\d+)`)
)

// parseGPUs reads a round's GPUs, whichever way they came.
func parseGPUs(s *sample, sec map[string][]string) {
	for _, line := range sec["gpu"] {
		f := strings.Split(line, ",")
		if len(f) < 4 {
			continue
		}
		s.GPUs = append(s.GPUs, gpu{atof(f[0]), atof(f[1]), atof(f[2]), atof(f[3])})
	}
	for _, line := range sec["agx"] {
		m := agxUtilRE.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		g := gpu{Util: atof(m[1])}
		if mm := agxMemRE.FindStringSubmatch(line); mm != nil {
			g.MemUsed = atof(mm[1]) / (1 << 20)
		}
		s.GPUs = append(s.GPUs, g)
	}
}

// gpuTemp is a GPU's temperature, "" when it doesn't say (a Mac's).
func gpuTemp(g gpu) string {
	if g.Temp <= 0 {
		return ""
	}
	return itoa(int(g.Temp)) + "°C"
}

// gpuMore is what's said beside a GPU's use: its memory and temperature, as
// much of them as it says. A Mac's GPU shares the machine's memory: only
// what it has in use.
func gpuMore(g gpu) string {
	var parts []string
	switch {
	case g.MemTotal > 0:
		parts = append(parts, strconv.FormatFloat(g.MemUsed/1024, 'f', 1, 64)+"G of "+strconv.FormatFloat(g.MemTotal/1024, 'f', 0, 64)+"G")
	case g.MemUsed > 0:
		parts = append(parts, strconv.FormatFloat(g.MemUsed/1024, 'f', 1, 64)+"G in use")
	}
	if t := gpuTemp(g); t != "" {
		parts = append(parts, t)
	}
	return strings.Join(parts, " · ")
}
