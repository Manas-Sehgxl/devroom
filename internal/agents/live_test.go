package agents

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/Manas-Sehgxl/devroom/internal/sarvam"
)

// Run with DEVROOM_LIVE=1. It uses the Sarvam key of this computer.
func TestSarvamLive(t *testing.T) {
	api := sarvam.Load()
	if os.Getenv("DEVROOM_LIVE") == "" || api == nil {
		t.Skip("set DEVROOM_LIVE=1 to call Sarvam")
	}
	for name, j := range map[string]Job{
		"legend":       {Task: `Write below "Jul Aug Sep Oct Nov Dec" which color indicates money in and which indicates money out.`, Element: `<section> with the text "Jul Aug Sep Oct Nov Dec", near the heading "Cash flow", on the page /, CSS path main > section`},
		"button":       {Task: `Make the "Send invoice" button a bit bigger and brighter so it is visible.`, Element: `<a> with the text "Send invoice", near the heading "Cash flow", on the page /, CSS path a.send`},
		"overdue":      {Task: `Make the text "Overdue" red.`, Element: `<b> with the text "Overdue", near the heading "Invoices", on the page /, CSS path tr:nth-of-type(3) b`},
		"react-search": {Task: `Add a search field above the mood buttons that filters the albums by title or artist while the user types.`, Element: `<div> with the text "All Calm", near the heading "Listening Room", on the page /, CSS path #root > main > div:nth-of-type(1)`},
		"react-count":  {Task: `Show how many albums are in each mood, inside the mood button.`, Element: `<button> with the text "All", near the heading "Listening Room", on the page /, CSS path #root > main > div:nth-of-type(1) > button`},
		"react-empty":  {Task: `Add a "Play all" button to the right of the heading "Listening Room", in the same row.`, Element: `<h1> with the text "Listening Room", on the page /, CSS path #root > main > h1`},
	} {
		t.Run(name, func(t *testing.T) {
			j.Dir = t.TempDir()
			from := "../../examples/html"
			if strings.HasPrefix(name, "react") {
				from = "../../examples/react-vite"
			}
			if out, err := exec.Command("rsync", "-a", "--exclude=node_modules", from+"/", j.Dir).CombinedOutput(); err != nil {
				t.Fatal(string(out))
			}
			j.Report = func(string, string) {}
			trace = func(tool, in, out string) { t.Logf("%s %s\n   -> %s", tool, cut(in, 900), cut(out, 700)) }
			s, err := (&Sarvam{API: api}).Run(context.Background(), j)
			t.Log(s, err)
			d, _ := exec.Command("diff", "-r", "--exclude=node_modules", from, j.Dir).Output()
			t.Log(string(d))
			if err != nil {
				t.Fail()
			}
			if from != "../../examples/html" {
				if out, err := exec.Command("../../web/node_modules/.bin/esbuild", j.Dir+"/src/main.jsx", "--bundle", "--external:react*", "--jsx=automatic", "--outfile="+t.TempDir()+"/a.js").CombinedOutput(); err != nil {
					t.Error(string(out))
				}
			}
		})
	}
}
