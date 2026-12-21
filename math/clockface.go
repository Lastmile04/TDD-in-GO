package clockface

import (
	"math"
	"time"
)

const (
	secondsInHalfClock = 30
	secondsInClock     = 2 * secondsInHalfClock
	minutesInHalfClock = 30
	minutesInClock     = 2 * minutesInHalfClock
	hoursInHalfClock   = 6
	hoursInClock       = 2 * hoursInHalfClock
)

// Point represents a two-dimensional Cartesian coordinate on a unit circle
// centered at (0, 0), with angles measured clockwise from 12 o'clock.
type Point struct {
	X float64
	Y float64
}

func angleToPoint(angle float64) Point {
	// Swapping sin and cos measures 0 rad at 12 o'clock and increases clockwise.
	return Point{
		X: math.Sin(angle),
		Y: math.Cos(angle),
	}
}

// SecondsInRadians returns the second hand's angle in radians clockwise from 12 o'clock.
func SecondsInRadians(t time.Time) float64 {
	return float64(t.Second()) * (math.Pi / secondsInHalfClock)
}

// SecondHandPoint returns the unit-circle position of the second hand at time t.
func SecondHandPoint(t time.Time) Point {
	return angleToPoint(SecondsInRadians(t))
}

// MinutesInRadians returns the minute hand's angle in radians clockwise from 12 o'clock,
// including continuous movement across seconds within the current minute.
func MinutesInRadians(t time.Time) float64 {
	fractionalMinute := SecondsInRadians(t) / minutesInClock
	wholeMinutes := float64(t.Minute()) * (math.Pi / minutesInHalfClock)

	return fractionalMinute + wholeMinutes
}

// MinuteHandPoint returns the unit-circle position of the minute hand at time t.
func MinuteHandPoint(t time.Time) Point {
	return angleToPoint(MinutesInRadians(t))
}

// HoursInRadians returns the hour hand's angle in radians clockwise from 12 o'clock,
// scaling the minute hand's sweep by 1/12th of a full turn.
func HoursInRadians(t time.Time) float64 {
	fractionalHour := MinutesInRadians(t) / hoursInClock
	wholeHours := float64(t.Hour()%hoursInClock) * (math.Pi / hoursInHalfClock)

	return fractionalHour + wholeHours
}

// HourHandPoint returns the unit-circle position of the hour hand at time t.
func HourHandPoint(t time.Time) Point {
	return angleToPoint(HoursInRadians(t))
}
