// Command d-switcher-menubar runs d-switcher as a menu bar application.
//
// It does the same job as "d-switcher run", but instead of a terminal window it
// lives in the menu bar: the icon shows that the daemon is running, and the menu
// offers the conversion of the selection, the clipboard setting, the config file
// and a way to quit.
package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"sync/atomic"
	"syscall"
	"time"

	"d-switcher/internal/app"
	"d-switcher/internal/config"
	"d-switcher/internal/hotkey"
	"d-switcher/internal/instance"
	"d-switcher/internal/keycombo"
	"d-switcher/internal/menubar"
)

const version = "0.1.0"

const usage = `d-switcher-menubar runs d-switcher as a menu bar application.

The icon in the menu bar has a menu with:

  Convert selection   convert the selected text (same as the hotkey)
  Restore clipboard   put the previous clipboard text back (checkbox)
  Reload config       re-read the config file, switch the hotkey if it changed
  Open config file    open the config file in the default text editor
  Quit d-switcher     stop the daemon

Flags:
`

func main() {
	// AppKit wants its event loop on the process main thread, and the Go
	// scheduler is free to move the main goroutine elsewhere. Locking it before
	// anything else keeps it on the main thread for the whole run.
	runtime.LockOSThread()

	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "d-switcher-menubar:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("d-switcher-menubar", flag.ExitOnError)
	configPath := fs.String("config", "", "path to the config file")
	hotkeySpec := fs.String("hotkey", "", "key combination, e.g. ctrl+alt+backslash")
	noRestore := fs.Bool("no-restore-clipboard", false, "keep the converted text in the clipboard")
	logPath := fs.String("log", "", "append log messages to this file")
	selftest := fs.Bool("selftest", false, "check the menu bar item and the menu callbacks, then quit")
	fs.Usage = func() {
		fmt.Fprint(fs.Output(), usage)
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return err
	}

	// Two instances would install two event taps, and only the first one would
	// ever see the hotkey.
	release, err := instance.Lock()
	if err != nil {
		return err
	}
	defer release()

	logger, closeLog, err := app.NewLogger(*logPath)
	if err != nil {
		return err
	}
	defer closeLog()

	settings := app.Settings{ConfigPath: *configPath, Hotkey: *hotkeySpec, NoRestore: *noRestore}
	cfg, configFile, combo, err := app.Load(settings)
	if err != nil {
		return err
	}

	switcher := app.NewSwitcher(cfg, logger)
	daemon := app.NewDaemon(switcher, logger)
	defer daemon.Stop()

	// The conversion itself is logged by the daemon, the menu bar only shows a
	// short summary in the tooltip and highlights the icon.
	daemon.OnResult = func(summary string) {
		menubar.SetTooltip(summary)
		menubar.Flash()
	}

	restore := cfg.RestoreClipboard
	var reloaded atomic.Bool

	tap := app.StartHotkey(combo, app.HotkeyOptions{
		OnFire: daemon.Convert,
		OnError: func(err error) {
			logger.Printf("hotkey is not available: %v", err)
			menubar.SetHotkey("Hotkey is not available")
			menubar.SetTooltip("hotkey is not available: " + err.Error())
		},
		Logger: logger,
	})
	defer tap.Stop()

	actions := menubar.Actions{
		Convert: daemon.Convert,
		Reload: func() {
			reloaded.Store(true)
			newCfg, newFile, newCombo, err := app.Load(settings)
			if err != nil {
				logger.Printf("cannot reload the config: %v", err)
				menubar.SetTooltip("cannot reload the config: " + err.Error())
				return
			}
			tap.Restart(newCombo)
			restore = newCfg.RestoreClipboard
			daemon.SetRestoreClipboard(restore)
			menubar.SetHotkey(hotkeyLabel(tap.Combo()))
			menubar.SetRestore(restore)
			menubar.SetConfigPath(configFileOr(newFile))
			menubar.SetTooltip("config reloaded, hotkey " + tap.Combo().String())
			logger.Printf("config reloaded: hotkey %s, restore clipboard: %t", tap.Combo(), restore)
		},
		OpenConfig: func() {
			path := configFileOr(configFile)
			if err := openConfigFile(path, tap.Combo(), restore); err != nil {
				logger.Printf("cannot open the config file: %v", err)
				menubar.SetTooltip("cannot open the config file: " + err.Error())
				return
			}
			menubar.SetTooltip("opened " + path)
		},
		RestoreChanged: func(enabled bool) {
			restore = enabled
			daemon.SetRestoreClipboard(enabled)
			logger.Printf("restore clipboard: %t", enabled)
			menubar.SetTooltip(fmt.Sprintf("restore clipboard: %t", enabled))
		},
		Quit: func() {
			logger.Print("quitting")
			tap.Stop()
			daemon.Stop()
		},
	}

	tooltip := "d-switcher is running"
	if !hotkey.AccessibilityTrusted() {
		tooltip = "Accessibility permission is missing, run \"d-switcher check\""
		logger.Print("warning: Accessibility permission is missing, run \"d-switcher check\"")
	}
	if configFile != "" {
		logger.Printf("config: %s", configFile)
	} else {
		logger.Print("config: built-in defaults")
	}
	logger.Printf("hotkey: %s, restore clipboard: %t", combo, restore)

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)
	go func() {
		sig := <-signals
		logger.Printf("received %s, stopping", sig)
		menubar.Stop()
	}()

	var selftestFailed atomic.Bool
	if *selftest {
		go func() {
			// Give the event loop and the event tap a moment to come up.
			time.Sleep(1200 * time.Millisecond)
			visible := menubar.Visible()
			menubar.SelfTest()
			time.Sleep(700 * time.Millisecond)
			delivered := reloaded.Load()
			fmt.Printf("menu bar item visible: %t\n", visible)
			fmt.Printf("menu callback delivered: %t\n", delivered)
			selftestFailed.Store(!visible || !delivered)
			menubar.Stop()
		}()
	}

	err = menubar.Run(menubar.Options{
		Title:      "d-switcher " + version,
		Hotkey:     hotkeyLabel(combo),
		Restore:    restore,
		ConfigPath: configFileOr(configFile),
		Tooltip:    tooltip,
	}, actions)
	if err != nil {
		return err
	}
	if selftestFailed.Load() {
		return fmt.Errorf("selftest failed")
	}
	return nil
}

// hotkeyLabel is the text of the "Hotkey: ..." line of the menu.
func hotkeyLabel(combo keycombo.Combo) string {
	return "Hotkey: " + combo.String()
}

// configFileOr returns the path of the config file that was used, or the
// default location when there is no file yet: the menu item creates it.
func configFileOr(configFile string) string {
	if configFile != "" {
		return configFile
	}
	return config.DefaultPath()
}
