package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/term"

	"github.com/Manas-Sehgxl/devroom/internal/config"
	"github.com/Manas-Sehgxl/devroom/internal/sarvam"
)

// key asks for the Sarvam key, tries it, and saves it only if it works.
func key(ctx context.Context) error {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return errors.New("run this command in a terminal, so that the key stays hidden")
	}
	fmt.Print("Paste your Sarvam API key and press Enter. The key stays hidden.\n> ")
	b, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		return err
	}
	k := strings.TrimPrefix(strings.TrimSpace(string(b)), "SARVAM_API_KEY=")
	if !strings.HasPrefix(k, "sk_") || strings.ContainsAny(k, " \t'\"") {
		return errors.New("this is not a Sarvam key. A key starts with sk_. Nothing was changed")
	}
	ctx, stop := context.WithTimeout(ctx, 20*time.Second)
	defer stop()
	if err := sarvam.New(k).Check(ctx); err != nil {
		return fmt.Errorf("the key did not work, so nothing was changed: %w", err)
	}
	path := filepath.Join(config.Dir(), "env")
	if err := config.Write(path, []byte("SARVAM_API_KEY="+k+"\n")); err != nil {
		return err
	}
	fmt.Println("The key works. Devroom saved it in", path)
	return nil
}
