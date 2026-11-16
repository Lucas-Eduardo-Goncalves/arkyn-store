package outgoingPathUseCases_test

import "time"

// fakeDateGenerator and fakeUuidGenerator are shared across every
// *_test.go file in this package that needs a deterministic date or id.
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
