package agents

import (
	"context"
	"os"
	"os/exec"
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
		"legend":  {Task: `Write below "Jul Aug Sep Oct Nov Dec" which color indicates money in and which indicates money out.`, Element: `<section> with the text "Jul Aug Sep Oct Nov Dec", near the heading "Cash flow", on the page /, CSS path main > section`},
		"button":  {Task: `Make the "Send invoice" button a bit bigger and brighter so it is visible.`, Element: `<a> with the text "Send invoice", near the heading "Cash flow", on the page /, CSS path a.send`},
		"overdue": {Task: `Make the text "Overdue" appear in red.`, Element: `<b> with the text "Overdue", near the heading "Invoices", on the page /, CSS path tr:nth-of-type(3) b`},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			j.Dir = t.TempDir()
			if out, err := exec.Command("cp", "-r", "../../examples/html/.", j.Dir).CombinedOutput(); err != nil {
				t.Fatal(string(out))
			}
			j.Report = func(string, string) {}
			trace = func(tool, in, out string) { t.Logf("%s %s\n   -> %s", tool, cut(in, 400), cut(out, 300)) }
			s, err := (&Sarvam{API: api}).Run(context.Background(), j)
			t.Log(s, err)
			d, _ := exec.Command("diff", "-r", "../../examples/html", j.Dir).Output()
			t.Log(string(d))
			if err != nil {
				t.Fail()
			}
		})
	}
}
