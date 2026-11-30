package domain

import (
	"math"
	"testing"
	"time"
)

func TestNewLocation(t *testing.T) {
	tests := []struct {
		lat, lon float64
		wantErr  bool
		wantKey  string
	}{
		{53.1435, 8.2146, false, "53.14,8.21"},
		{-91, 0, true, ""},
		{0, 181, true, ""},
		{math.NaN(), 0, true, ""},
	}
	for _, tt := range tests {
		loc, err := NewLocation(tt.lat, tt.lon)
		if (err != nil) != tt.wantErr || (err == nil && loc.Key() != tt.wantKey) {
			t.Errorf("NewLocation(%v,%v) = %v, %v", tt.lat, tt.lon, loc.Key(), err)
		}
	}
}

func TestNormalizeDegrees(t *testing.T) {
	for in, want := range map[float64]float64{0: 0, 90: 90, 359.5: 359.5, 360: 0, 450: 90, -45: 315, -360: 0, 720.5: 0.5} {
		if got := NormalizeDegrees(in); got != want {
			t.Errorf("NormalizeDegrees(%v) = %v, want %v", in, got, want)
		}
	}
}

func TestIsDayAt(t *testing.T) {
	at := func(day, h, m int) time.Time { return time.Date(2026, 11, day, h, m, 0, 0, time.UTC) }
	f := Forecast{
		// The service said "day" at the fetch; the sun times decide later.
		Current: Current{IsDay: true},
		Days: []Day{
			{Sunrise: at(28, 7, 0), Sunset: at(28, 16, 0)},
			{Sunrise: at(29, 7, 2), Sunset: at(29, 15, 59)},
		},
	}
	for name, c := range map[string]struct {
		now  time.Time
		want bool
	}{
		"before the first sunrise": {at(28, 5, 0), false},
		"at sunrise":               {at(28, 7, 0), true},
		"afternoon":                {at(28, 15, 59), true},
		"at sunset":                {at(28, 16, 0), false},
		"night between two days":   {at(29, 2, 0), false},
		"second day":               {at(29, 12, 0), true},
		"past the forecast":        {at(30, 20, 0), true},
	} {
		if got := f.IsDayAt(c.now); got != c.want {
			t.Errorf("%s: IsDayAt = %v, want %v", name, got, c.want)
		}
	}
	if !(Forecast{Current: Current{IsDay: true}, Days: []Day{{}}}).IsDayAt(at(28, 23, 0)) {
		t.Error("without sun times the service's flag must be used")
	}
}

func TestNextRain(t *testing.T) {
	at := func(h, m int) time.Time { return time.Date(2026, 11, 10, h, m, 0, 0, time.UTC) }
	hours := func(wet map[int]Hour) []Hour {
		var out []Hour
		for h := 8; h < 24; h++ {
			hr := Hour{Time: at(h, 0), WeatherCode: 3}
			if w, ok := wet[h]; ok {
				w.Time = hr.Time
				hr = w
			}
			out = append(out, hr)
		}
		return out
	}
	tests := []struct {
		name     string
		hours    []Hour
		now      time.Time
		want     RainNotice
		wantRain bool
	}{
		{"dry", hours(nil), at(9, 10), RainNotice{}, false},
		{"likely rain later", hours(map[int]Hour{15: {PrecipitationProbability: 60, WeatherCode: 61}}), at(9, 10), RainNotice{From: at(15, 0)}, true},
		{"amount counts without probability", hours(map[int]Hour{11: {Precipitation: 0.3, WeatherCode: 61}}), at(9, 10), RainNotice{From: at(11, 0)}, true},
		{"snow", hours(map[int]Hour{12: {PrecipitationProbability: 80, WeatherCode: 73}}), at(9, 10), RainNotice{From: at(12, 0), Snow: true}, true},
		{"already wet", hours(map[int]Hour{9: {PrecipitationProbability: 90, WeatherCode: 63}}), at(9, 40), RainNotice{From: at(9, 0), Ongoing: true}, true},
		{"past hours are ignored", hours(map[int]Hour{8: {PrecipitationProbability: 90}}), at(10, 5), RainNotice{}, false},
		{"beyond the lookahead", hours(map[int]Hour{23: {PrecipitationProbability: 90}}), at(9, 0), RainNotice{}, false},
		{"weak chance", hours(map[int]Hour{12: {PrecipitationProbability: 40, Precipitation: 0.1}}), at(9, 0), RainNotice{}, false},
	}
	for _, tt := range tests {
		got, ok := Forecast{Hours: tt.hours}.NextRain(tt.now)
		if ok != tt.wantRain || got != tt.want {
			t.Errorf("%s: got %+v, %v; want %+v, %v", tt.name, got, ok, tt.want, tt.wantRain)
		}
	}
}
