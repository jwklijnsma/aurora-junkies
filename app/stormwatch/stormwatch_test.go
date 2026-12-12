package stormwatch

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

var quiet = Values{Speed: 380, Density: 4, Pressure: 1, Bt: 5, Bz: 1, HPINorth: 15, HPISouth: 12, Dst: -10, Kp: 1}
var storm = Values{Speed: 700, Density: 25, Pressure: 12, Bt: 22, Bz: -18, HPINorth: 90, HPISouth: 80, Dst: -120, Kp: 7.3}

func TestScore(t *testing.T) {
	if s := Score(quiet); s != 0 {
		t.Fatal(s)
	}
	if s := Score(storm); s != 12+10+10+5+5+4+3 {
		t.Fatal(s)
	}
	// strong solar wind without ground effects stays below Storm Watch's 15
	v := storm
	v.Dst = -10
	if s := Score(v); s != 14 {
		t.Fatal(s)
	}
	if LevelFor(49, true) != G1 || LevelFor(50, true) != G2 || LevelFor(46, false) != G2 || LevelFor(0, true) != Quiet {
		t.Fatal("levels")
	}
}

func TestMachine(t *testing.T) {
	m := New()
	clock := time.Date(2026, 12, 12, 18, 0, 0, 0, time.UTC)
	m.now = func() time.Time { return clock }
	tick := func(v Values) string {
		clock = clock.Add(time.Minute)
		return m.Process(clock, v)
	}
	tick(quiet)
	// a short spike does not alert
	for i := 0; i < DebounceUp-1; i++ {
		if a := tick(storm); a != "" {
			t.Fatalf("alert after %d minutes: %s", i+1, a)
		}
	}
	tick(quiet)
	if m.State().Level != Quiet {
		t.Fatal(m.State())
	}
	// a sustained storm does
	var alert string
	for i := 0; i < DebounceUp; i++ {
		alert = tick(storm)
	}
	if !strings.Contains(alert, "G1 Minor Storm: conditions building") || !strings.Contains(alert, "Bz -18.0") {
		t.Fatalf("%q", alert)
	}
	if m.State().Level != G1 || m.State().Score != 49 {
		t.Fatal(m.State())
	}
	// going quiet within the 2 h cooldown is not reported
	for i := 0; i < DebounceDown; i++ {
		if a := tick(quiet); a != "" {
			t.Fatalf("downgrade inside the cooldown: %q", a)
		}
	}
	if m.State().Level != Quiet {
		t.Fatal(m.State())
	}
	// a storm that lasts, then subsides after the cooldown, is reported both ways
	for i := 0; i < DebounceUp; i++ {
		tick(storm)
	}
	clock = clock.Add(3 * time.Hour)
	for i := 0; i < DebounceDown; i++ {
		alert = tick(quiet)
	}
	if !strings.Contains(alert, "Storm subsided") {
		t.Fatalf("%q", alert)
	}
}

func TestTelegram(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		if r.URL.Path != "/botTOKEN/sendMessage" {
			http.Error(w, "bad path", 404)
			return
		}
		got = r.Form.Get("chat_id") + ":" + r.Form.Get("text")
	}))
	defer srv.Close()
	tg := &Telegram{Token: "TOKEN", Chat: "42", Base: srv.URL}
	if err := tg.Send(context.Background(), "hello"); err != nil || got != "42:hello" {
		t.Fatal(err, got)
	}
	tg.Token = "WRONG"
	if err := tg.Send(context.Background(), "x"); err == nil || strings.Contains(err.Error(), "WRONG") {
		t.Fatal("error missing or leaks the token:", err)
	}
}
