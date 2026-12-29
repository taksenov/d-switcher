package main

import (
	"errors"
	"flag"
	"fmt"

	"d-switcher/internal/clipboard"
	"d-switcher/internal/config"
	"d-switcher/internal/hotkey"
	"d-switcher/internal/instance"
	"d-switcher/internal/keycombo"
)

// runCheck prints the effective configuration and verifies the macOS
// permissions d-switcher needs.
func runCheck(args []string) error {
	fs := flag.NewFlagSet("check", flag.ExitOnError)
	configPath := fs.String("config", "", "path to the config file")
	fs.Usage = func() { fmt.Fprint(fs.Output(), usage) }
	if err := fs.Parse(args); err != nil {
		return err
	}

	cfg, configFile, err := config.Load(*configPath)
	if err != nil {
		return err
	}
	if configFile == "" {
		configFile = "not found, built-in defaults are used (" + config.DefaultPath() + ")"
	}

	var problems []string
	fmt.Printf("config:         %s\n", configFile)
	fmt.Printf("hotkey:         %s\n", cfg.Hotkey)

	combo, err := keycombo.Parse(cfg.Hotkey)
	if err != nil {
		problems = append(problems, fmt.Sprintf("hotkey %q: %v", cfg.Hotkey, err))
	} else {
		fmt.Printf("parsed hotkey:  %s (key code %d)\n", combo, combo.Key)
	}
	fmt.Printf("restore:        %t\n", cfg.RestoreClipboard)

	// The lock is not an error, it only tells whether a daemon is already up:
	// a second process would never see the hotkey.
	if release, err := instance.Lock(); err != nil {
		if errors.Is(err, instance.ErrAlreadyRunning) {
			fmt.Println("instance:       another d-switcher process is running")
		} else {
			problems = append(problems, fmt.Sprintf("instance lock: %v", err))
		}
	} else {
		release()
		fmt.Println("instance:       no other d-switcher process is running")
	}

	if hotkey.AccessibilityTrusted() {
		fmt.Println("accessibility:  granted")
	} else {
		fmt.Println("accessibility:  missing")
		problems = append(problems, "accessibility permission is missing: allow this binary in "+
			"System Settings > Privacy & Security > Accessibility, and enable Input Monitoring if asked")
	}

	previous, _ := clipboard.ReadAll()
	probe := "d-switcher clipboard probe"
	switch err := clipboard.WriteAll(probe); {
	case err != nil:
		problems = append(problems, fmt.Sprintf("clipboard: %v", err))
	default:
		got, err := clipboard.ReadAll()
		if err != nil {
			problems = append(problems, fmt.Sprintf("clipboard: %v", err))
		} else if got != probe {
			problems = append(problems, "clipboard: the written text could not be read back")
		} else {
			fmt.Println("clipboard:      ok")
		}
		if previous != "" {
			if err := clipboard.WriteAll(previous); err != nil {
				problems = append(problems, fmt.Sprintf("clipboard restore: %v", err))
			}
		}
	}

	if len(problems) == 0 {
		fmt.Println("all checks passed")
		return nil
	}
	for _, problem := range problems {
		fmt.Println("problem:", problem)
	}
	return errors.New("some checks failed")
}
