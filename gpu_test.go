package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestGPUsFromNvidiaAndAMac(t *testing.T) {
	agx := `      "PerformanceStatistics" = {"In use system memory (driver)"=0,"Alloc system memory"=18752471040,"Tiler Utilization %"=15,"Renderer Utilization %"=28,"Device Utilization %"=28,"In use system memory"=1271775232}`
	mac := parseSample(map[string][]string{"os": {"darwin"}, "agx": {agx}}, time.Now())
	if len(mac.GPUs) != 1 {
		t.Fatalf("a Mac's GPUs: %+v", mac.GPUs)
	}
	if g := mac.GPUs[0]; g.Util != 28 || int(g.MemUsed) != 1212 || g.MemTotal != 0 || g.Temp != 0 {
		t.Errorf("a Mac's GPU: %+v", g)
	}
	if got := gpuMore(mac.GPUs[0]); got != "1.2G in use" {
		t.Errorf("a Mac's GPU is said as %q", got)
	}

	win := parseSample(map[string][]string{"os": {"windows"}, "gpu": {"50, 21604, 23028, 44"}}, time.Now())
	if len(win.GPUs) != 1 || win.GPUs[0] != (gpu{50, 21604, 23028, 44}) {
		t.Fatalf("nvidia-smi's GPUs: %+v", win.GPUs)
	}
	if got := gpuMore(win.GPUs[0]); got != "21.1G of 22G · 44°C" {
		t.Errorf("nvidia-smi's GPU is said as %q", got)
	}

	none := parseSample(map[string][]string{"os": {"linux"}, "gpu": nil}, time.Now())
	if len(none.GPUs) != 0 {
		t.Errorf("no GPU, yet: %+v", none.GPUs)
	}

	// The mod reads these keys, the reading's beside its level.
	data, _ := json.Marshal(describe(win, nil, nil, nil).GPUs[0])
	for _, k := range []string{`"util"`, `"memUsed"`, `"memTotal"`, `"temp"`, `"level":"ok"`} {
		if !strings.Contains(string(data), k) {
			t.Errorf("%s isn't in %s", k, data)
		}
	}
}
