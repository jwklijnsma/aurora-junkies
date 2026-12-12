package config

import (
	"testing"
	"time"
)

func TestDefaults(t *testing.T) {
	c, err := Load("test")
	if err != nil {
		t.Fatal(err)
	}
	if c.Addr != ":8080" || c.Refresh != time.Minute || c.KeepDays != 90 || c.Demo {
		t.Fatalf("unexpected defaults: %+v", c)
	}
	if c.SWPCBase != "https://services.swpc.noaa.gov" {
		t.Fatal(c.SWPCBase)
	}
}

func TestInvalidValues(t *testing.T) {
	cases := map[string]string{
		"AURORA_REFRESH":        "5s",
		"AURORA_KEEP_DAYS":      "zero",
		"AURORA_DEMO":           "maybe",
		"AURORA_SWPC_URL":       "ftp://example",
		"AURORA_WEATHER_SOURCE": "darksky",
		"AURORA_TELEGRAM_TOKEN": "only-the-token",
	}
	for k, v := range cases {
		t.Run(k, func(t *testing.T) {
			t.Setenv(k, v)
			if _, err := Load("test"); err == nil {
				t.Fatalf("%s=%s accepted", k, v)
			}
		})
	}
}

func TestOverrides(t *testing.T) {
	t.Setenv("AURORA_REFRESH", "2m")
	t.Setenv("AURORA_SWPC_URL", "http://127.0.0.1:9999/")
	t.Setenv("AURORA_DEMO", "true")
	c, err := Load("test")
	if err != nil {
		t.Fatal(err)
	}
	if c.Refresh != 2*time.Minute || c.SWPCBase != "http://127.0.0.1:9999" || !c.Demo {
		t.Fatalf("%+v", c)
	}
}
