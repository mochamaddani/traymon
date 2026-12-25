// traymon: a tiny system-tray monitor for CPU and RAM usage on Linux.
//
// On GNOME the icon is a single line, "CPU 42% | RAM 63%" (see helper/gnome.go).
// Other desktops get a square icon with two rows:
//
//	C42   CPU usage %
//	R63   RAM used %
//
// Hover for a tooltip with details, or open the menu for exact numbers and a
// shortcut to the desktop's system monitor.
package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"fyne.io/systray"

	"traymon/helper"
)

const interval = 2 * time.Second

func main() {
	systray.Run(onReady, func() {
		if gnome != nil {
			gnome.Close()
		}
	})
}

// gnome is the one-line icon used on GNOME; nil on other desktops.
var gnome *helper.GnomeIcon

func onReady() {
	if helper.IsGNOME(os.Getenv("XDG_CURRENT_DESKTOP")) {
		w, err := helper.NewGnomeIcon()
		if err != nil {
			log.Printf("GNOME icon unavailable, using the square one: %v", err)
		} else {
			gnome = w
		}
	}
	if gnome == nil {
		systray.SetTitle("traymon")
		systray.SetIcon(helper.RenderIcon(0, 0))
	}

	miCPU := systray.AddMenuItem("CPU: …", "")
	miRAM := systray.AddMenuItem("RAM: …", "")
	miCPU.Disable()
	miRAM.Disable()
	systray.AddSeparator()
	if mon := helper.FindSystemMonitor(); mon != "" {
		mi := systray.AddMenuItem("Open System Monitor", "Launch "+mon)
		go func() {
			for range mi.ClickedCh {
				if err := helper.Launch(mon); err != nil {
					log.Printf("opening system monitor: %v", err)
				}
			}
		}()
	}
	miQuit := systray.AddMenuItem("Quit", "Quit traymon")

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	go func() {
		select {
		case <-miQuit.ClickedCh:
		case <-stop:
		}
		systray.Quit()
	}()

	prev, _ := helper.ReadCPU()
	tick := time.NewTicker(interval)
	go func() {
		for range tick.C {
			cur, err := helper.ReadCPU()
			if err != nil {
				continue
			}
			cpu := helper.CPUPercent(prev, cur)
			prev = cur

			m, err := helper.ReadMem()
			if err != nil {
				continue
			}
			ram := helper.Pct(m.RAMUsed, m.RAMTotal)

			if gnome == nil {
				systray.SetIcon(helper.RenderIcon(cpu, ram))
			} else if err := gnome.Set(cpu, ram); err != nil {
				log.Printf("updating icon: %v", err)
			}

			cpuS := fmt.Sprintf("CPU: %.0f%%", cpu)
			ramS := fmt.Sprintf("RAM: %.0f%% (%s / %s)", ram, helper.GiB(m.RAMUsed), helper.GiB(m.RAMTotal))
			miCPU.SetTitle(cpuS)
			miRAM.SetTitle(ramS)
			if gnome == nil { // GNOME doesn't show tray tooltips
				systray.SetTooltip(cpuS + "\n" + ramS)
			}
		}
	}()
}
