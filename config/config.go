// Package config reads the settings from the environment (AURORA_*), Laravel-style:
// one place, typed values, sane defaults. Nothing else reads os.Getenv.
package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config is the whole application configuration.
type Config struct {
	Addr           string        // listen address, e.g. :8080
	DataDir        string        // history file and image cache
	Refresh        time.Duration // how often space weather is fetched
	WeatherRefresh time.Duration // how often cloud cover is fetched
	KeepDays       int           // history kept on disk
	SWPCBase       string        // NOAA SWPC, without a trailing slash
	WeatherBase    string        // Open-Meteo forecast API base
	MetNoBase      string        // MET Norway API base (yr.no); empty with WeatherSource openmeteo
	WeatherSource  string        // metno (MET Norway, Open-Meteo as fallback) or openmeteo
	TelegramToken  string        // storm alerts: bot token (optional)
	TelegramChat   string        // storm alerts: chat id
	LocationsFile  string        // optional JSON list replacing the built-in locations
	WebcamsFile    string        // optional JSON list replacing the built-in webcams
	Demo           bool          // synthetic data, no network (screenshots, tests)
	Offline        bool          // never fetch (tests); serve what is on disk
	Version        string
}

// Load reads the environment. A value that is set but invalid is an error, so a
// typo fails at start-up rather than at the first refresh.
func Load(version string) (*Config, error) {
	c := &Config{
		Addr:          env("AURORA_ADDR", ":8080"),
		DataDir:       env("AURORA_DATA_DIR", "./storage"),
		SWPCBase:      strings.TrimRight(env("AURORA_SWPC_URL", "https://services.swpc.noaa.gov"), "/"),
		WeatherBase:   strings.TrimRight(env("AURORA_WEATHER_URL", "https://api.open-meteo.com"), "/"),
		MetNoBase:     strings.TrimRight(env("AURORA_METNO_URL", "https://api.met.no"), "/"),
		WeatherSource: strings.ToLower(env("AURORA_WEATHER_SOURCE", "metno")),
		TelegramToken: os.Getenv("AURORA_TELEGRAM_TOKEN"),
		TelegramChat:  os.Getenv("AURORA_TELEGRAM_CHAT_ID"),
		LocationsFile: os.Getenv("AURORA_LOCATIONS_FILE"),
		WebcamsFile:   os.Getenv("AURORA_WEBCAMS_FILE"),
		Version:       version,
	}
	var err error
	if c.Refresh, err = duration("AURORA_REFRESH", time.Minute, 15*time.Second); err != nil {
		return nil, err
	}
	if c.WeatherRefresh, err = duration("AURORA_WEATHER_REFRESH", 15*time.Minute, time.Minute); err != nil {
		return nil, err
	}
	if c.KeepDays, err = integer("AURORA_KEEP_DAYS", 90, 1, 3650); err != nil {
		return nil, err
	}
	if c.Demo, err = boolean("AURORA_DEMO"); err != nil {
		return nil, err
	}
	if c.Offline, err = boolean("AURORA_OFFLINE"); err != nil {
		return nil, err
	}
	if c.WeatherSource != "metno" && c.WeatherSource != "openmeteo" {
		return nil, fmt.Errorf("AURORA_WEATHER_SOURCE: %q must be metno or openmeteo", c.WeatherSource)
	}
	if (c.TelegramToken == "") != (c.TelegramChat == "") {
		return nil, fmt.Errorf("AURORA_TELEGRAM_TOKEN and AURORA_TELEGRAM_CHAT_ID go together: set both or neither")
	}
	for name, u := range map[string]string{"AURORA_SWPC_URL": c.SWPCBase, "AURORA_WEATHER_URL": c.WeatherBase, "AURORA_METNO_URL": c.MetNoBase} {
		p, perr := url.Parse(u)
		if perr != nil || (p.Scheme != "http" && p.Scheme != "https") || p.Host == "" {
			return nil, fmt.Errorf("%s: %q is not an http(s) URL", name, u)
		}
	}
	return c, nil
}

func env(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
}

func duration(k string, def, min time.Duration) (time.Duration, error) {
	v := strings.TrimSpace(os.Getenv(k))
	if v == "" {
		return def, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return 0, fmt.Errorf("%s: %q is not a duration like 60s or 5m", k, v)
	}
	if d < min {
		return 0, fmt.Errorf("%s: %s is shorter than the minimum %s", k, d, min)
	}
	return d, nil
}

func integer(k string, def, min, max int) (int, error) {
	v := strings.TrimSpace(os.Getenv(k))
	if v == "" {
		return def, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < min || n > max {
		return 0, fmt.Errorf("%s: %q must be a number from %d to %d", k, v, min, max)
	}
	return n, nil
}

func boolean(k string) (bool, error) {
	v := strings.TrimSpace(os.Getenv(k))
	if v == "" {
		return false, nil
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return false, fmt.Errorf("%s: %q is not true or false", k, v)
	}
	return b, nil
}
