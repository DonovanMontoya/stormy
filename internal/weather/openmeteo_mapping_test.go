package weather

import "testing"

func TestConvertOpenMeteoToWeatherUsesDetailedDescription(t *testing.T) {
	om := OpenMeteoWeather{}
	om.Current.WeatherCode = 3

	weather := ConvertOpenMeteoToWeather(om, "New Gloucester")

	if got := weather.Weather[0].Main; got != ConditionClouds {
		t.Fatalf("main condition = %q, want %q", got, ConditionClouds)
	}

	if got := weather.Weather[0].Description; got != "Overcast" {
		t.Fatalf("description = %q, want %q", got, "Overcast")
	}
}

func TestConvertOpenMeteoToWeatherPrefersCurrentRainSignal(t *testing.T) {
	om := OpenMeteoWeather{}
	om.Current.WeatherCode = 3
	om.Current.Rain = 0.4
	om.Current.Precipitation = 0.4

	weather := ConvertOpenMeteoToWeather(om, "New Gloucester")

	if got := weather.Weather[0].Main; got != ConditionRain {
		t.Fatalf("main condition = %q, want %q", got, ConditionRain)
	}

	if got := weather.Weather[0].Description; got != "Raining now" {
		t.Fatalf("description = %q, want %q", got, "Raining now")
	}
}

func TestResolveWeatherIconNameSupportsOpenMeteoCodes(t *testing.T) {
	tests := []struct {
		name      string
		weatherID int
		want      string
	}{
		{name: "mainly clear", weatherID: 1, want: ConditionPartlyCloudy},
		{name: "overcast", weatherID: 3, want: ConditionVeryCloudy},
		{name: "fog", weatherID: 45, want: ConditionFog},
		{name: "drizzle", weatherID: 53, want: ConditionLightShowers},
		{name: "heavy rain", weatherID: 65, want: ConditionHeavyShowers},
		{name: "snow", weatherID: 73, want: ConditionLightSnow},
		{name: "thunderstorm", weatherID: 95, want: ConditionThunderstorm},
	}

	for _, tc := range tests {
		if got := resolveWeatherIconName(ConditionUnknown, tc.weatherID); got != tc.want {
			t.Fatalf("%s icon = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestResolveWeatherIconNamePrefersWetOverrideForOpenMeteoCodes(t *testing.T) {
	if got := resolveWeatherIconName(ConditionRain, 3); got != ConditionLightShowers {
		t.Fatalf("rain override icon = %q, want %q", got, ConditionLightShowers)
	}
}
