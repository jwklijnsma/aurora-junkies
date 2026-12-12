package collector

import (
	"testing"
	"time"
)

func TestPickEnlilFrame(t *testing.T) {
	urls := []string{
		"/images/animations/enlil/enlil_com2_58663_20261210T000000.jpg",
		"/images/animations/enlil/enlil_com2_58663_20261212T160000.jpg",
		"/images/animations/enlil/enlil_com2_58663_20261212T180000.jpg",
		"not-a-frame.jpg",
	}
	now := time.Date(2026, 12, 12, 17, 0, 0, 0, time.UTC)
	got, err := PickEnlilFrame(urls, now, "https://swpc")
	if err != nil || got != "https://swpc/images/animations/enlil/enlil_com2_58663_20261212T160000.jpg" {
		t.Fatal(got, err)
	}
	if _, err := PickEnlilFrame(urls[2:], now, ""); err == nil {
		t.Fatal("future frame picked")
	}
}
