package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"d-switcher/internal/layout"
)

// runConvert converts the text given as arguments or on stdin and prints it.
func runConvert(args []string) error {
	fs := flag.NewFlagSet("convert", flag.ExitOnError)
	fs.Usage = func() { fmt.Fprint(fs.Output(), usage) }
	if err := fs.Parse(args); err != nil {
		return err
	}

	if words := fs.Args(); len(words) > 0 {
		fmt.Println(layout.Convert(strings.Join(words, " ")))
		return nil
	}

	info, err := os.Stdin.Stat()
	if err == nil && info.Mode()&os.ModeCharDevice != 0 {
		return errors.New("nothing to convert: pass the text as an argument or pipe it through stdin")
	}
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		return fmt.Errorf("read stdin: %w", err)
	}
	// Piped text is printed back exactly as it was read, without an extra
	// trailing newline.
	fmt.Print(layout.Convert(string(data)))
	return nil
}
