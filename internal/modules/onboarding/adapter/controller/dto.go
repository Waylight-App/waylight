package controller

// UpdateDTO is the body of PUT /api/onboarding: true completes the tour;
// false restarts it, from the given wizard step when one is sent and from
// the start of the wizard otherwise.
type UpdateDTO struct {
	Completed bool   `json:"completed"`
	Step      string `json:"step,omitempty"`
	// SampleLanguage, when set, turns the untouched sample data into this
	// language ("en" or "de") before the update (#925).
	SampleLanguage string `json:"sampleLanguage,omitempty"`
}
