package acc

import "sync"

type AccData struct {
	Counters sync.Map
	Gauges   sync.Map
	Timers   sync.Map
}

type TimerData struct {
	Min   int     `json:"min"`
	Max   int     `json:"max"`
	Avg   float64 `json:"avg"`
	Sum   int     `json:"sum"`
	Count int     `json:"count"`
}

func NewAccData() *AccData {
	return &AccData{
		Counters: sync.Map{},
		Gauges:   sync.Map{},
		Timers:   sync.Map{},
	}
}

func (a *AccData) GetCounter(name string) (int, bool) {
	value, ok := a.Counters.Load(name)
	if !ok {
		return 0, false
	}

	return value.(int), true
}

func (a *AccData) AddCounter(name string, value int) {
	current, _ := a.GetCounter(name)
	a.Counters.Store(name, current+value)
}

func (a *AccData) GetGauge(name string) (float64, bool) {
	value, ok := a.Gauges.Load(name)
	if !ok {
		return 0, false
	}

	return value.(float64), true
}

func (a *AccData) SetGauge(name string, value float64) {
	a.Gauges.Store(name, value)
}

func (a *AccData) GetTimer(name string) (TimerData, bool) {
	value, ok := a.Timers.Load(name)
	if !ok {
		return TimerData{}, false
	}

	return value.(TimerData), true
}

func (a *AccData) AddTimer(name string, value int) {
	timer, ok := a.GetTimer(name)

	if !ok {
		timer = TimerData{
			Min:   value,
			Max:   value,
			Sum:   value,
			Avg:   float64(value),
			Count: 1,
		}

		a.Timers.Store(name, timer)
		return
	}

	if value < timer.Min {
		timer.Min = value
	}

	if value > timer.Max {
		timer.Max = value
	}

	timer.Sum += value
	timer.Count++
	timer.Avg = float64(timer.Sum) / float64(timer.Count)

	a.Timers.Store(name, timer)
}
