package cli

import (
	"context"
	"errors"
	"fmt"
	"os"

	"golang.org/x/term"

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
	if err := sarvam.Save(ctx, string(b)); err != nil {
		return err
	}
	fmt.Println("The key works. Devroom saved it in", sarvam.File())
	return nil
}
