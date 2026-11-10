package entities_test

import "time"

type fakeDateGenerator struct {
	now time.Time
}

func (f *fakeDateGenerator) Now() time.Time {
	return f.now
}
