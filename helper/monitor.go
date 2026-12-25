package helper

import (
	"os/exec"
	"syscall"
)

// systemMonitors are the desktops' own task managers, most common first.
var systemMonitors = []string{
	"gnome-system-monitor", // GNOME
	"plasma-systemmonitor", // KDE Plasma 5.21+
	"ksysguard",            // older KDE
	"xfce4-taskmanager",    // XFCE
	"mate-system-monitor",  // MATE
	"lxtask",               // LXDE
	"qps",                  // LXQt
}

// FindSystemMonitor returns the first installed system monitor, or "".
func FindSystemMonitor() string {
	for _, name := range systemMonitors {
		if path, err := exec.LookPath(name); err == nil {
			return path
		}
	}
	return ""
}

// Launch starts path in its own session, so it outlives traymon.
func Launch(path string) error {
	cmd := exec.Command(path)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait() // reap it when it exits
	return nil
}
