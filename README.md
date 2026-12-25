# traymon

Tiny system-tray monitor: CPU % and RAM % as a live tray icon
(turns amber at 70%, red at 90%).
On GNOME it is one line, `CPU 42% | RAM 63%`; other desktops get a stacked
square icon (`C` = CPU, `R` = RAM).
Hover for a tooltip (not on GNOME), click for exact GiB numbers and an
"Open System Monitor" item (GNOME System Monitor, Plasma System Monitor,
KSysGuard, xfce4-taskmanager, MATE System Monitor, LXTask or qps, whichever
is installed).

## Screenshots

On GNOME:

| Tray | Menu |
|---|---|
| ![Tray icon showing CPU and RAM usage](docs/tray.png) | ![Menu with CPU and RAM details, Open System Monitor and Quit](docs/menu.png) |

## Build (Debian 13)

    sudo apt install golang-go
    go mod tidy
    go build -o traymon .

## Install + autostart

    make install    # build, then install the binary and autostart entry
    make restart    # the same, then restart the running traymon

## Code layout

    main.go              starts the app, builds the menu, refreshes every 2 s
    helper/stats.go      reads CPU and RAM usage from /proc
    helper/icon.go       draws the square icon (non-GNOME desktops)
    helper/gnome.go      draws the one-line icon (GNOME)
    helper/monitor.go    finds and opens the desktop's system monitor

Run the checks with `make test`.

## Desktop notes

- KDE Plasma, XFCE, MATE, Cinnamon, LXQt: works out of the box.
- GNOME (Debian's default): has no tray, so install the extension once:

      sudo apt install gnome-shell-extension-appindicator

  then enable it (Extensions app, or log out and in).
