package hap

import (
	"bytes"
	"strings"
	"testing"

	"github.com/brutella/hap/accessory"
	"github.com/brutella/hap/log"
)

// prepareWithPin runs prepare() with the given pin and returns
// what was written to the info log while it ran.
func prepareWithPin(t *testing.T, pin string) (*Server, string) {
	t.Helper()
	a := accessory.NewSwitch(accessory.Info{Name: "Test"})
	s, err := NewServer(NewMemStore(), a.A)
	if err != nil {
		t.Fatal(err)
	}
	s.Pin = pin

	var buf bytes.Buffer
	log.Info.SetOutput(&buf)
	defer log.Info.Enable()

	if err := s.prepare(); err != nil {
		t.Fatal(err)
	}
	return s, buf.String()
}

func TestPrepareEmptyPinWarns(t *testing.T) {
	s, out := prepareWithPin(t, "")
	if s.Pin != "00102003" {
		t.Fatalf("pin = %q, want 00102003", s.Pin)
	}
	if !strings.Contains(out, "default pin") {
		t.Fatalf("expected a warning about the default pin, got %q", out)
	}
}

func TestPrepareCustomPinIsQuiet(t *testing.T) {
	s, out := prepareWithPin(t, "19584562")
	if s.Pin != "19584562" {
		t.Fatalf("pin = %q, want 19584562", s.Pin)
	}
	if out != "" {
		t.Fatalf("expected no log output, got %q", out)
	}
}
