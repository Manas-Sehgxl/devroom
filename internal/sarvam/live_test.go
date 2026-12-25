package sarvam

import (
	"os"
	"testing"
	"time"
)

// Run with DEVROOM_LIVE=1 and DOC=<file>.
func TestBriefLive(t *testing.T) {
	c := Load()
	if os.Getenv("DEVROOM_LIVE") == "" || c == nil || os.Getenv("DOC") == "" {
		t.Skip("set DEVROOM_LIVE=1 and DOC")
	}
	b, err := os.ReadFile(os.Getenv("DOC"))
	if err != nil {
		t.Fatal(err)
	}
	mime := "image/png"
	if string(b[:4]) == "%PDF" {
		mime = "application/pdf"
	}
	start := time.Now()
	text, err := c.Read(t.Context(), "notes", mime, b)
	t.Log(time.Since(start), err, "\n"+text)
	if err != nil {
		t.Fatal(err)
	}
	places := []string{`heading "Cash flow"`, `link "Invoices"`, `button "Send invoice" near "Cash flow"`, `chart "Money in and money out by month"`, `heading "Invoices"`, `label "Paid"`, `label "Due soon"`, `label "Overdue"`}
	all, err := c.Points(t.Context(), text, places)
	t.Log(time.Since(start), err)
	for _, p := range all {
		on := "-"
		if p.Place >= 0 {
			on = places[p.Place]
		}
		t.Logf("%s  =>  %s", p.Text, on)
	}
}
