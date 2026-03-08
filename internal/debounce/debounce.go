package debounce

import (
	"time"
)

type Debouncer struct {
	delay  time.Duration
	timer  *time.Timer
	trigger chan struct{}
	output  chan struct{}
}

func New(delay time.Duration) *Debouncer {

	d := &Debouncer{
		delay:   delay,
		trigger: make(chan struct{}, 1),
		output:  make(chan struct{}, 1),
	}

	go d.loop()

	return d
}

func (d *Debouncer) loop() {

	for range d.trigger {

		if d.timer != nil {
			d.timer.Stop()
		}

		d.timer = time.AfterFunc(d.delay, func() {
			select {
			case d.output <- struct{}{}:
			default:
			}
		})
	}
}

func (d *Debouncer) Trigger() {
	select {
	case d.trigger <- struct{}{}:
	default:
	}
}

func (d *Debouncer) Events() <-chan struct{} {
	return d.output
}