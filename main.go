// Command d-switcher converts the selected text between the Russian and the
// English keyboard layouts, the way Punto Switcher does it.
//
// It runs as a background process, waits for a global shortcut and converts
// whatever text is selected in the frontmost application.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"d-switcher/internal/app"
	"d-switcher/internal/hotkey"
	"d-switcher/internal/instance"
)

const version = "0.1.0"

const usage = `d-switcher converts the selected text between the Russian and the English
keyboard layouts.

Usage:
  d-switcher [command] [flags]

Commands:
  run       listen for the hotkey in the background and convert the selection
            (this is the default command)
  convert   convert the given text or stdin and print the result
  check     print the effective configuration and verify permissions
  version   print the version
  help      print this help

The menu bar application is a separate binary: d-switcher-menubar. It runs the
same daemon and adds an icon with a menu to the macOS menu bar.

Run flags:
  -config path           config file ($D_SWITCHER_CONFIG, default
                         ~/.config/d-switcher/config)
  -hotkey combo          key combination, e.g. ctrl+alt+backslash
  -no-restore-clipboard  keep the converted text in the clipboard
  -log path              append log messages to a file instead of stderr
  -quiet                 log errors only

The check command accepts -config path as well. Convert takes no flags: the
text comes from the arguments or from stdin.

Environment:
  D_SWITCHER_HOTKEY               key combination
  D_SWITCHER_RESTORE_CLIPBOARD    true/false
  D_SWITCHER_CONFIG               config file path
`

func main() {
	if err := run(os.Args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, "d-switcher:", err)
		os.Exit(1)
	}
}

// run dispatches the command. Arguments that start with '-' belong to the
// default "run" command.
func run(args []string) error {
	command := "run"
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		command, args = args[0], args[1:]
	}

	switch command {
	case "run":
		return runDaemon(args)
	case "convert":
		return runConvert(args)
	case "check":
		return runCheck(args)
	case "version":
		fmt.Printf("d-switcher %s\n", version)
		return nil
	case "help":
		fmt.Print(usage)
		return nil
	default:
		return fmt.Errorf("unknown command %q\n\n%s", command, usage)
	}
}

// runDaemon starts the background loop that converts the selection whenever
// the configured hotkey is pressed.
func runDaemon(args []string) error {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	configPath := fs.String("config", "", "path to the config file")
	hotkeySpec := fs.String("hotkey", "", "key combination, e.g. ctrl+alt+backslash")
	noRestore := fs.Bool("no-restore-clipboard", false, "keep the converted text in the clipboard")
	logPath := fs.String("log", "", "append log messages to this file instead of stderr")
	quiet := fs.Bool("quiet", false, "log errors only")
	fs.Usage = func() { fmt.Fprint(fs.Output(), usage) }
	if err := fs.Parse(args); err != nil {
		return err
	}

	logger, closeLog, err := app.NewLogger(*logPath)
	if err != nil {
		return err
	}
	defer closeLog()

	// Only one process may listen to the keyboard: the first event tap swallows
	// the hotkey, so a second instance would never receive it.
	release, err := instance.Lock()
	if err != nil {
		return err
	}
	defer release()

	settings := app.Settings{
		ConfigPath: *configPath,
		Hotkey:     *hotkeySpec,
		NoRestore:  *noRestore,
	}
	cfg, configFile, combo, err := app.Load(settings)
	if err != nil {
		return err
	}

	sw := app.NewSwitcher(cfg, logger)
	daemon := app.NewDaemon(sw, logger)
	defer daemon.Stop()

	tap := app.StartHotkey(combo, app.HotkeyOptions{OnFire: daemon.Convert, Logger: logger})

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)
	go func() {
		sig := <-signals
		logger.Printf("received %s, stopping", sig)
		tap.Stop()
	}()

	if !*quiet {
		if configFile != "" {
			logger.Printf("config: %s", configFile)
		} else {
			logger.Print("config: built-in defaults")
		}
		logger.Printf("hotkey: %s, restore clipboard: %t", combo, cfg.RestoreClipboard)
		if !hotkey.AccessibilityTrusted() {
			logger.Print("warning: Accessibility permission is missing, run \"d-switcher check\"")
		}
		logger.Print("listening for the hotkey, press Ctrl+C to stop")
	}

	if err := tap.Wait(); err != nil {
		return err
	}
	if !*quiet {
		logger.Print("stopped")
	}
	return nil
}
