package world

import (
	"strconv"
	"strings"
)

// This file implements the clock of the original game.
//
// The original game does not advance the world day by day. It counts the
// time in minutes from the start of the session, and the session starts at
// 08:00 on 17 May 1522, that is at minute 480 of the day. A day lasts
// 1440 minutes.
//
// The rules that follow from that:
//
//   - a step of the world costs 20 minutes;
//   - an action inside a port costs 40, 60 or 80 minutes, drawn at random;
//   - waiting in a port costs the difference to the next 08:00;
//   - the wind and the current are read again every 240 minutes;
//   - the day rolls over at midnight.
//
// The clock matters for the play, not only for the display: the shops of a
// port keep a secret item on the shelf between 02:00 and 03:00, the people
// of a port appear at dawn and vanish at dusk, and the price of the
// exchange moves with the hour.

// The defaults of the clock.
//
// They are the values of the original game and they are only used when the
// table of the parameters does not carry its own.
const (
	// defaultMinutesPerDay is the length of a day.
	defaultMinutesPerDay = 1440
	// defaultStartMinute is the minute of the day the session starts at:
	// 08:00 is 8 * 60.
	defaultStartMinute = 8 * 60
	// defaultWorldStepMinutes is what a step of the world costs.
	defaultWorldStepMinutes = 20
	// defaultWindRefreshMinutes is how often the wind is read again.
	defaultWindRefreshMinutes = 240
	// defaultDaylightStartMinute and defaultDaylightEndMinute bound the
	// daylight: 04:00 to 20:00.
	defaultDaylightStartMinute = 4 * 60
	defaultDaylightEndMinute   = 20 * 60
)

// MinutesPerDay returns the number of minutes of an in-game day.
func (w *World) MinutesPerDay() int { return w.minutesPerDay() }

// minutesPerDay returns the number of minutes of an in-game day.
func (w *World) minutesPerDay() int {
	if n := w.cfg.Params.MinutesPerDay; n > 0 {
		return n
	}
	return defaultMinutesPerDay
}

// worldStepMinutes returns what a step of the world costs.
func (w *World) worldStepMinutes() int {
	if n := w.cfg.Params.WorldStepMinutes; n > 0 {
		return n
	}
	return defaultWorldStepMinutes
}

// windRefreshMinutes returns how often the wind is read again.
func (w *World) windRefreshMinutes() int {
	if n := w.cfg.Params.WindRefreshMinutes; n > 0 {
		return n
	}
	return defaultWindRefreshMinutes
}

// actionMinutes returns the minutes an action inside a port costs.
//
// The original game draws one of three values at random: 40, 60 and 80
// minutes.
func (w *World) actionMinutes() []int {
	raw := w.cfg.Params.ActionMinutes
	if raw == "" {
		return []int{40, 60, 80}
	}
	var out []int
	for _, part := range strings.Split(raw, ";") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		n, err := strconv.Atoi(part)
		if err != nil || n <= 0 {
			continue
		}
		out = append(out, n)
	}
	if len(out) == 0 {
		return []int{40, 60, 80}
	}
	return out
}

// drawActionMinutes draws the cost of an action inside a port.
func (w *World) drawActionMinutes() int {
	choices := w.actionMinutes()
	return choices[w.rng.IntN(len(choices))]
}

// MinuteOfDay returns the number of minutes that have passed since the
// midnight of the current day.
func (w *World) MinuteOfDay() int { return w.minuteOfDay }

// Hour returns the hour of the day, in the 24 hour clock.
func (w *World) Hour() int { return w.minuteOfDay / 60 }

// ClockString returns the time of the day as the original game writes it,
// "HH:MM".
func (w *World) ClockString() string {
	h := w.minuteOfDay / 60
	m := w.minuteOfDay % 60
	return pad2(h) + ":" + pad2(m)
}

// pad2 formats a number with two digits.
func pad2(v int) string {
	if v < 10 {
		return "0" + strconv.Itoa(v)
	}
	return strconv.Itoa(v)
}

// IsDaylight reports whether the sun is up.
//
// The original game has daylight from 04:00 to 20:00.
func (w *World) IsDaylight() bool {
	start := w.cfg.Params.DaylightStartMinute
	end := w.cfg.Params.DaylightEndMinute
	if start == 0 && end == 0 {
		start, end = defaultDaylightStartMinute, defaultDaylightEndMinute
	}
	if start <= end {
		return w.minuteOfDay >= start && w.minuteOfDay < end
	}
	// The daylight wraps around the midnight.
	return w.minuteOfDay >= start || w.minuteOfDay < end
}

// advanceClock moves the clock forward by a number of minutes.
//
// The day counter rolls over at midnight, and the wind is read again when
// the refresh interval has passed.
func (w *World) advanceClock(minutes int) {
	if minutes <= 0 {
		return
	}
	perDay := w.minutesPerDay()
	w.minuteOfDay += minutes
	for w.minuteOfDay >= perDay {
		w.minuteOfDay -= perDay
		// The day counter and the year counter belong to the calendar, so
		// they are advanced by the same rule and not by a second one.
		w.advanceDay()
	}
	w.dayFraction = float64(w.minuteOfDay) / float64(perDay)
	if w.windIsDue() {
		w.readWindAgain()
	}
}

// windIsDue reports whether the wind and the current have to be read again.
//
// The original game reads them every four hours.
func (w *World) windIsDue() bool {
	refresh := w.windRefreshMinutes()
	if refresh <= 0 {
		return false
	}
	return w.minuteOfDay-w.lastWindMinute >= refresh
}

// readWindAgain marks the wind as read at the current minute.
//
// The wind of the original game is a table of the sea areas, so there is
// nothing to redraw: the call records that the interval has passed, which
// is what the port screens and the log of the original show.
func (w *World) readWindAgain() {
	w.lastWindMinute = w.minuteOfDay
}

// waitUntilMorning returns the number of minutes that have to pass until
// the next 08:00.
//
// The original game waits in a port until the morning, and the wait is
// charged to the player.
func (w *World) waitUntilMorning() int {
	const morning = 8 * 60
	perDay := w.minutesPerDay()
	wait := morning - w.minuteOfDay
	if wait <= 0 {
		wait += perDay
	}
	return wait
}
