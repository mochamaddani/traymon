// Package helper reads system usage and draws traymon's tray icons.
package helper

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// CPUTimes is a snapshot of the CPU counters in /proc/stat.
type CPUTimes struct{ idle, total uint64 }

// ReadCPU reads the current CPU counters.
func ReadCPU() (CPUTimes, error) {
	b, err := os.ReadFile("/proc/stat")
	if err != nil {
		return CPUTimes{}, err
	}
	line, _, _ := strings.Cut(string(b), "\n") // first line: aggregate "cpu ..."
	f := strings.Fields(line)
	if len(f) < 5 || f[0] != "cpu" {
		return CPUTimes{}, fmt.Errorf("unexpected /proc/stat format")
	}
	var t CPUTimes
	for i, s := range f[1:] {
		v, err := strconv.ParseUint(s, 10, 64)
		if err != nil {
			return CPUTimes{}, err
		}
		if i >= 8 { // guest/guest_nice are already counted in user/nice
			break
		}
		t.total += v
		if i == 3 || i == 4 { // idle + iowait
			t.idle += v
		}
	}
	return t, nil
}

// CPUPercent returns the CPU usage between two snapshots.
func CPUPercent(prev, cur CPUTimes) float64 {
	dt := cur.total - prev.total
	if dt == 0 {
		return 0
	}
	return 100 * float64(dt-(cur.idle-prev.idle)) / float64(dt)
}

// MemInfo is the RAM usage from /proc/meminfo.
type MemInfo struct {
	RAMTotal, RAMUsed uint64 // bytes
}

// ReadMem reads the current RAM usage.
func ReadMem() (MemInfo, error) {
	b, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return MemInfo{}, err
	}
	kb := map[string]uint64{}
	for _, line := range strings.Split(string(b), "\n") {
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		f := strings.Fields(v)
		if len(f) == 0 {
			continue
		}
		n, _ := strconv.ParseUint(f[0], 10, 64)
		kb[k] = n
	}
	return MemInfo{
		RAMTotal: kb["MemTotal"] * 1024,
		RAMUsed:  (kb["MemTotal"] - kb["MemAvailable"]) * 1024,
	}, nil
}

// Pct returns used as a percentage of total.
func Pct(used, total uint64) float64 {
	if total == 0 {
		return 0
	}
	return 100 * float64(used) / float64(total)
}

// GiB formats a byte count, e.g. "7.4 GiB".
func GiB(b uint64) string { return fmt.Sprintf("%.1f GiB", float64(b)/(1<<30)) }
