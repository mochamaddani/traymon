package helper

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/prop"
)

// GNOME's AppIndicator extension squeezes in-memory icons (IconPixmap, the
// only kind fyne.io/systray can send) into a small square. An icon given as a
// file path that is at least 1.5x wider than tall is shown at its natural
// size instead, so on GNOME we write an SVG and publish its path as IconName.

// Horizontal layout of "CPU 100% | RAM 100%" in Cantarell Bold 15 px, whose
// glyphs measure CPU 29, RAM 33, "100%" 40, "|" 4 and space 3 px. Each value
// is right-aligned against a fixed edge, so the separator never moves.
const (
	gnomeHeight   = 22 // px; the GNOME top bar is about 32 px tall
	gnomeFontSize = 15

	gnomeCPUx   = 1               // "CPU"
	gnomeCPUend = gnomeCPUx + 74  // right edge of the CPU value
	gnomeSepX   = gnomeCPUend + 7 // centre of "|"
	gnomeRAMx   = gnomeSepX + 7   // "RAM"
	gnomeRAMend = gnomeRAMx + 78  // right edge of the RAM value
	gnomeWidth  = gnomeRAMend + 1

	itemPath  = dbus.ObjectPath("/StatusNotifierItem")
	itemIface = "org.kde.StatusNotifierItem"
)

// IsGNOME reports whether XDG_CURRENT_DESKTOP's value names GNOME.
func IsGNOME(currentDesktop string) bool {
	for _, d := range strings.Split(currentDesktop, ":") {
		if strings.EqualFold(d, "GNOME") {
			return true
		}
	}
	return false
}

// renderGnome draws "CPU 28% | RAM 68%" on one line, at a fixed width so the
// top bar doesn't shift as the numbers change.
func renderGnome(cpu, ram float64) []byte {
	value := func(x int, p float64) string {
		c := level(p)
		return fmt.Sprintf(`<text x="%d" y="16.5" text-anchor="end" fill="#%02x%02x%02x">%d%%</text>`,
			x, c.R, c.G, c.B, int(p+0.5))
	}
	return []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d">`+
		`<g font-family="Cantarell, sans-serif" font-size="%d" font-weight="700">`+
		`<text x="%d" y="16.5" fill="#96c8ff">CPU</text>%s`+
		`<text x="%d" y="16.5" text-anchor="middle" fill="#888888">|</text>`+
		`<text x="%d" y="16.5" fill="#96c8ff">RAM</text>%s`+
		`</g></svg>`,
		gnomeWidth, gnomeHeight, gnomeFontSize,
		gnomeCPUx, value(gnomeCPUend, cpu),
		gnomeSepX,
		gnomeRAMx, value(gnomeRAMend, ram)))
}

// GnomeIcon is the one-line tray icon used on GNOME.
type GnomeIcon struct {
	conn  *dbus.Conn
	props *prop.Properties
	dir   string
	n     int
}

// NewGnomeIcon replaces the tray item's D-Bus properties, as exported by
// systray, with ones that use IconName. Afterwards systray.SetIcon, SetTitle
// and SetTooltip must not be called: they would update the replaced set.
func NewGnomeIcon() (*GnomeIcon, error) {
	conn, err := dbus.SessionBus() // shared with systray
	if err != nil {
		return nil, err
	}

	// systray exports its properties concurrently with onReady; wait for them
	// so that ours come last.
	self := conn.Object(conn.Names()[0], itemPath)
	for i := 0; ; i++ {
		if _, err = self.GetProperty(itemIface + ".Id"); err == nil {
			break
		}
		if i == 50 {
			return nil, fmt.Errorf("tray item not exported: %w", err)
		}
		time.Sleep(50 * time.Millisecond)
	}

	dir, err := os.MkdirTemp(os.Getenv("XDG_RUNTIME_DIR"), "traymon-")
	if err != nil {
		return nil, err
	}
	w := &GnomeIcon{conn: conn, dir: dir}
	name, err := w.write(renderGnome(0, 0))
	if err != nil {
		w.Close()
		return nil, err
	}

	type pixmap struct {
		W, H int32
		Pix  []byte
	}
	spec := map[string]*prop.Prop{}
	for k, v := range map[string]interface{}{
		"Id":                 "traymon",
		"Title":              "traymon",
		"Status":             "Active",
		"Category":           "ApplicationStatus",
		"IconName":           name,
		"IconPixmap":         []pixmap{}, // must be empty or it wins over IconName
		"IconThemePath":      "",
		"IconAccessibleDesc": "CPU and RAM usage",
		"ItemIsMenu":         true,
		"Menu":               itemPath + "/menu",
	} {
		spec[k] = &prop.Prop{Value: v, Emit: prop.EmitFalse}
	}
	w.props, err = prop.Export(conn, itemPath, prop.Map{itemIface: spec})
	if err != nil {
		w.Close()
		return nil, err
	}
	return w, w.notify()
}

// write alternates between two files, since the host only reloads the icon
// when its name changes.
func (w *GnomeIcon) write(svg []byte) (string, error) {
	w.n = 1 - w.n
	name := filepath.Join(w.dir, fmt.Sprintf("icon%d.svg", w.n))
	return name, os.WriteFile(name, svg, 0o600)
}

func (w *GnomeIcon) notify() error {
	return w.conn.Emit(itemPath, itemIface+".NewIcon")
}

// Set redraws the icon with new percentages.
func (w *GnomeIcon) Set(cpu, ram float64) error {
	name, err := w.write(renderGnome(cpu, ram))
	if err != nil {
		return err
	}
	w.props.SetMust(itemIface, "IconName", name)
	return w.notify()
}

// Close removes the icon's temporary files.
func (w *GnomeIcon) Close() { os.RemoveAll(w.dir) }
