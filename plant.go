package main

import "time"

type Plant struct {
	Name            string    `json:"name"`
	TimeLastWatered time.Time `json:"time_last_watered"`
}

func (p Plant) DaysSinceLastWatered() (days int64, ok bool) {
	if p.TimeLastWatered.IsZero() {
		return 0, false
	}

	day := 24 * time.Hour
	today := time.Now().Truncate(day)

	lastWatered := p.TimeLastWatered.Truncate(day)

	return int64(today.Sub(lastWatered) / day), true
}

func (p *Plant) Water() {
	p.TimeLastWatered = time.Now()
}
