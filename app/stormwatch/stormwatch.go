// Package stormwatch turns the live space weather into a storm level (Quiet,
// Active, Storm Watch, G1..G5) and says when it changes, with debouncing so a
// single spike does not raise an alarm. The scoring and the state machine are
// ported from toxyl's aurora-junkies stormwatch service.
package stormwatch

import (
	"fmt"
	"strings"
	"time"
)

// Level is a storm level.
type Level int

// The levels, from quiet to extreme.
const (
	Quiet Level = iota
	Active
	Watch
	G1
	G2
	G3
	G4
	G5
)

var names = []string{"Quiet", "Active", "Storm Watch", "G1 Minor Storm", "G2 Moderate Storm",
	"G3 Strong Storm", "G4 Severe Storm", "G5 Extreme Storm"}

func (l Level) String() string {
	if l < Quiet || l > G5 {
		return "Unknown"
	}
	return names[l]
}

// Values are the inputs, in the dashboard's units.
type Values struct {
	Speed, Density, Pressure, Bt, Bz, HPINorth, HPISouth, Dst, Kp float64
}

// Score rates the values: higher is stronger. A score above 14 needs real
// ground effects (Dst below -30 nT and hemispheric power of 30 GW or more).
func Score(v Values) int {
	s := 0
	switch {
	case v.Bz < -20:
		s += 15
	case v.Bz < -15:
		s += 12
	case v.Bz < -10:
		s += 8
	case v.Bz < -5:
		s += 4
	case v.Bz < -2:
		s++
	}
	switch {
	case v.Dst < -300:
		s += 20
	case v.Dst < -200:
		s += 15
	case v.Dst < -100:
		s += 10
	case v.Dst < -50:
		s += 5
	case v.Dst < -30:
		s += 2
	}
	switch {
	case v.Kp >= 9:
		s += 15
	case v.Kp >= 8:
		s += 12
	case v.Kp >= 7:
		s += 10
	case v.Kp >= 5:
		s += 6
	case v.Kp >= 4:
		s += 2
	}
	switch {
	case v.Speed > 800:
		s += 8
	case v.Speed > 650:
		s += 5
	case v.Speed > 500:
		s += 2
	}
	switch {
	case v.Bt > 25:
		s += 8
	case v.Bt > 15:
		s += 5
	case v.Bt > 10:
		s += 2
	}
	switch {
	case v.Pressure > 20:
		s += 6
	case v.Pressure > 10:
		s += 4
	case v.Pressure > 5:
		s += 2
	}
	if v.Density > 20 && v.Speed > 500 {
		s += 3
	} else if v.Density > 10 && v.Speed > 600 {
		s += 2
	}
	if (v.HPINorth < 30 && v.HPISouth < 30) || v.Dst > -30 {
		s = min(s, 14)
	}
	return s
}

// LevelFor maps a score to a level. Entering a level needs a higher score
// than staying in it (hysteresis).
func LevelFor(score int, entering bool) Level {
	up := []int{5, 15, 30, 50, 70, 90, 110}
	down := []int{2, 10, 25, 45, 65, 85, 105}
	th := down
	if entering {
		th = up
	}
	l := Quiet
	for i, t := range th {
		if score >= t {
			l = Level(i + 1)
		}
	}
	return l
}

// Timing of the state machine. Evaluations are expected once a minute.
const (
	DebounceUp       = 10 // evaluations in a row before a level goes up
	DebounceDown     = 20 // ... or down
	Cooldown         = 2 * time.Hour
	MinStormDuration = 15 * time.Minute
)

// State is where the machine is.
type State struct {
	Level Level     `json:"level"`
	Name  string    `json:"name"`
	Score int       `json:"score"`
	Since time.Time `json:"since"`
}

// Machine is the storm state machine. Not safe for concurrent use.
type Machine struct {
	current, pending Level
	pendingCount     int
	lastAlert        time.Time
	stormStart       time.Time
	since            time.Time
	score            int
	init             bool
	now              func() time.Time
}

// New makes a machine.
func New() *Machine { return &Machine{now: time.Now} }

// State returns the current level.
func (m *Machine) State() State {
	return State{Level: m.current, Name: m.current.String(), Score: m.score, Since: m.since.UTC()}
}

// Process evaluates one sample taken at t. It returns an alert text when the
// level changes in a way worth telling someone, otherwise "".
func (m *Machine) Process(t time.Time, v Values) string {
	score := Score(v)
	m.score = score
	lvl := LevelFor(score, true)
	if !m.init {
		m.current, m.pending, m.stormStart, m.since, m.init = lvl, lvl, t, t, true
		return ""
	}
	// staying in the current level only needs the (lower) leaving threshold
	if lvl < m.current && LevelFor(score, false) >= m.current {
		lvl = m.current
	}
	if lvl == m.current {
		m.pending, m.pendingCount = m.current, 0
		return ""
	}
	if lvl == m.pending {
		m.pendingCount++
	} else {
		m.pending, m.pendingCount = lvl, 1
	}
	need := DebounceUp
	if lvl < m.current {
		need = DebounceDown
	}
	if m.pendingCount < need {
		return ""
	}
	old := m.current
	m.current, m.pending, m.pendingCount, m.since = lvl, lvl, 0, t
	now := m.now()
	if lvl < old && now.Sub(m.lastAlert) < Cooldown {
		return ""
	}
	if lvl < old && old >= G1 && t.Sub(m.stormStart) < MinStormDuration {
		return ""
	}
	m.lastAlert = now
	if lvl >= G1 && old < G1 {
		m.stormStart = t
	}
	return Format(old, lvl, t, v, score)
}

// Format writes an alert.
func Format(old, cur Level, t time.Time, v Values, score int) string {
	var b strings.Builder
	ts := t.UTC().Format("15:04") + " UTC"
	switch {
	case cur > old && old <= Active:
		fmt.Fprintf(&b, "[%s] %s: conditions building\n", ts, cur)
	case cur > old:
		fmt.Fprintf(&b, "[%s] %s: up from %s\n", ts, cur, old)
	case cur <= Active:
		fmt.Fprintf(&b, "[%s] Storm subsided, now %s\n", ts, cur)
	default:
		fmt.Fprintf(&b, "[%s] Down to %s (from %s)\n", ts, cur, old)
	}
	fmt.Fprintf(&b, "Score %d | Bz %+.1f nT | Dst %+.0f nT | Kp %.1f | Speed %.0f km/s | Bt %.1f nT | Pdyn %.2f nPa",
		score, v.Bz, v.Dst, v.Kp, v.Speed, v.Bt, v.Pressure)
	if v.Speed > 0 {
		// L1 is about 1.5 million km upstream: what is measured now arrives in this many minutes
		fmt.Fprintf(&b, " | arrives in ~%.0f min", 1.5e6/v.Speed/60)
	}
	return b.String()
}
