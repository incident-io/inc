package cmd

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/incident-io/inc/internal/config"
	"github.com/incident-io/inc/internal/output"
)

// `echo $KEY | inc auth login` in a terminal: stdout is a TTY, stdin isn't.
func TestAuthLogin_ReadsPipedKeyWhenStdoutIsTTY(t *testing.T) {
	for _, tt := range []struct {
		name  string
		paste bool
	}{
		{"default", false},
		{"with --paste", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("XDG_CONFIG_HOME", t.TempDir())
			t.Setenv("PATH", "") // a regression must not open a real browser

			tty, err := os.OpenFile("/dev/ptmx", os.O_RDWR, 0)
			if err != nil {
				t.Skipf("no pseudo-terminal available: %v", err)
			}
			defer func() { _ = tty.Close() }()
			stdin, w, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = stdin.Close() }()
			_, _ = w.WriteString("piped-key\n")
			_ = w.Close()

			oldIn, oldOut := os.Stdin, os.Stdout
			defer func() { os.Stdin, os.Stdout = oldIn, oldOut }()
			os.Stdin, os.Stdout = stdin, tty
			if !output.IsTTY() {
				t.Skip("/dev/ptmx is not reported as a terminal here")
			}

			// Browser login waits for minutes, so bound it.
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			cmd := &cobra.Command{}
			cmd.SetContext(ctx)
			cmd.Flags().Bool("paste", tt.paste, "")

			if err := runAuthLogin(cmd, nil); err != nil {
				t.Fatalf("auth login failed: %v", err)
			}
			saved, err := config.LoadFile()
			if err != nil {
				t.Fatal(err)
			}
			if saved.APIKey != "piped-key" {
				t.Errorf("expected the piped key to be saved, got %+v", saved)
			}
		})
	}
}
