package weather

import (
	"testing"
)

func TestParseCityInput(t *testing.T) {
	tests := []struct {
		input         string
		expectedCity  string
		expectedState string
		expectedCountry string
	}{
		{"Portland", "Portland", "", ""},
		{"Portland,OR", "Portland", "OR", ""},
		{"Portland,Maine", "Portland", "Maine", ""},
		{"Portland,OR,US", "Portland", "OR", "US"},
		{"Portland, OR", "Portland", "OR", ""}, // With space
		{"Portland , OR , US", "Portland", "OR", "US"}, // With spaces
		{"New York,NY", "New York", "NY", ""},
		{"São Paulo,Brazil", "São Paulo", "Brazil", ""},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			city, state, country := parseCityInput(tt.input)
			if city != tt.expectedCity {
				t.Errorf("parseCityInput(%q) city = %q, want %q", tt.input, city, tt.expectedCity)
			}
			if state != tt.expectedState {
				t.Errorf("parseCityInput(%q) state = %q, want %q", tt.input, state, tt.expectedState)
			}
			if country != tt.expectedCountry {
				t.Errorf("parseCityInput(%q) country = %q, want %q", tt.input, country, tt.expectedCountry)
			}
		})
	}
}

func TestMatchesFilter(t *testing.T) {
	tests := []struct {
		name     string
		result   GeoResult
		state    string
		country  string
		expected bool
	}{
		{
			name: "Portland, OR matches OR filter",
			result: GeoResult{
				Name:        "Portland",
				Admin1:      "Oregon",
				CountryCode: "US",
			},
			state:    "OR",
			country:  "",
			expected: true,
		},
		{
			name: "Portland, OR matches Oregon filter (full name)",
			result: GeoResult{
				Name:        "Portland",
				Admin1:      "Oregon",
				CountryCode: "US",
			},
			state:    "Oregon",
			country:  "",
			expected: true,
		},
		{
			name: "Portland, ME matches Maine filter",
			result: GeoResult{
				Name:        "Portland",
				Admin1:      "Maine",
				CountryCode: "US",
			},
			state:    "Maine",
			country:  "",
			expected: true,
		},
		{
			name: "Portland, OR does not match ME filter",
			result: GeoResult{
				Name:        "Portland",
				Admin1:      "Oregon",
				CountryCode: "US",
			},
			state:    "ME",
			country:  "",
			expected: false,
		},
		{
			name: "Portland, OR matches US country filter",
			result: GeoResult{
				Name:        "Portland",
				Admin1:      "Oregon",
				Country:     "United States",
				CountryCode: "US",
			},
			state:    "",
			country:  "US",
			expected: true,
		},
		{
			name: "London, UK matches country code",
			result: GeoResult{
				Name:        "London",
				Country:     "United Kingdom",
				CountryCode: "GB",
			},
			state:    "",
			country:  "GB",
			expected: true,
		},
		{
			name: "No filter always matches",
			result: GeoResult{
				Name:        "Paris",
				CountryCode: "FR",
			},
			state:    "",
			country:  "",
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := matchesFilter(tt.result, tt.state, tt.country)
			if result != tt.expected {
				t.Errorf("matchesFilter() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestMatchesFilterOpenWeatherMap(t *testing.T) {
	tests := []struct {
		name     string
		result   OpenWeatherMapGeolocationResult
		state    string
		country  string
		expected bool
	}{
		{
			name: "Portland, OR matches Oregon filter",
			result: OpenWeatherMapGeolocationResult{
				City:    "Portland",
				State:   "Oregon",
				Country: "US",
			},
			state:    "Oregon",
			country:  "",
			expected: true,
		},
		{
			name: "Portland, ME matches Maine filter",
			result: OpenWeatherMapGeolocationResult{
				City:    "Portland",
				State:   "Maine",
				Country: "US",
			},
			state:    "Maine",
			country:  "",
			expected: true,
		},
		{
			name: "Portland, OR does not match Maine filter",
			result: OpenWeatherMapGeolocationResult{
				City:    "Portland",
				State:   "Oregon",
				Country: "US",
			},
			state:    "Maine",
			country:  "",
			expected: false,
		},
		{
			name: "Matches US country filter",
			result: OpenWeatherMapGeolocationResult{
				City:    "Portland",
				State:   "Oregon",
				Country: "US",
			},
			state:    "",
			country:  "US",
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := matchesFilterOpenWeatherMap(tt.result, tt.state, tt.country)
			if result != tt.expected {
				t.Errorf("matchesFilterOpenWeatherMap() = %v, want %v", result, tt.expected)
			}
		})
	}
}
