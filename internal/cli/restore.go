package cli

import (
	"errors"
	"flag"
	"fmt"
	"path/filepath"
	"strconv"
	"time"

	"github.com/Manas-Sehgxl/devroom/internal/detect"
	"github.com/Manas-Sehgxl/devroom/internal/syncer"
)

func restore(args []string) error {
	f := flag.NewFlagSet("devroom restore", flag.ExitOnError)
	dir := f.String("dir", ".", "the project folder")
	n := f.Int("n", 20, "how many versions to show")
	f.Usage = func() {
		fmt.Fprint(f.Output(), "devroom restore            show the saved versions\ndevroom restore <number>   put one back\n\n")
		f.PrintDefaults()
	}
	f.Parse(args)
	full, err := filepath.Abs(*dir)
	if err == nil {
		full, err = filepath.EvalSymlinks(full)
	}
	if err != nil {
		return errors.New("cannot find the folder " + *dir)
	}
	pr, ok := detect.Find(full)
	if !ok {
		return errors.New("this folder has no web project. Go to your project folder, or use -dir")
	}
	all, err := syncer.Backups(pr.Dir)
	if err != nil {
		return err
	}
	if f.NArg() == 0 {
		if len(all) == 0 {
			fmt.Println("There are no saved versions. Devroom saves a file each time before it replaces it.")
			return nil
		}
		for i, b := range all[:min(len(all), *n)] {
			what := ""
			if b.Text == nil {
				what = " (the file did not exist)"
			}
			fmt.Printf("%3d  %s  %s, %s%s\n", i+1, time.UnixMilli(b.At).Format("2 Jan 15:04:05"), b.Path, b.Why, what)
		}
		fmt.Println("\nPut one back with: devroom restore <number>")
		return nil
	}
	i, err := strconv.Atoi(f.Arg(0))
	if err != nil || i < 1 || i > len(all) {
		return errors.New("use a number from the list of \"devroom restore\"")
	}
	if err := syncer.Restore(pr.Dir, all[i-1]); err != nil {
		return err
	}
	fmt.Println("Restored", all[i-1].Path)
	return nil
}
