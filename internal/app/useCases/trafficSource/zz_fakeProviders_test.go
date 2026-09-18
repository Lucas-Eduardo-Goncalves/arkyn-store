package trafficSourceUseCases_test

import "time"

type fakeDateGenerator struct {
	now time.Time
}

func (f fakeDateGenerator) Now() time.Time {
	return f.now
}

type fakeUuidGenerator struct {
	id string
}

func (f fakeUuidGenerator) Generate() string {
	return f.id
}
