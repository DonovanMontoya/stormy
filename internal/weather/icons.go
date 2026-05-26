package weather

const weatherArtBlank = "             "

var (
	// icon base monochrome icons with consistent 7-line height (top/bottom padding)
	icon = map[string][]string{
		ConditionUnknown: {
			"             ",
			"    .-.      ",
			"     __)     ",
			"    (        ",
			"     `-’     ",
			"      •      ",
			"             ",
		},
		ConditionSunny: {
			"             ",
			"    \\   /    ",
			"     .-.     ",
			"  ― (   ) ―  ",
			"     `-’     ",
			"    /   \\    ",
			"             ",
		},
		ConditionPartlyCloudy: {
			"             ",
			"   \\  /      ",
			" _ /\"\".-.    ",
			"   \\_(   ).  ",
			"   /(___(__) ",
			"             ",
			"             ",
		},
		ConditionCloudy: {
			"             ",
			"             ",
			"     .--.    ",
			"  .-(    ).  ",
			" (___.__)__) ",
			"             ",
			"             ",
		},
		ConditionVeryCloudy: {
			"             ",
			"             ",
			"     .--.    ",
			"  .-(    ).  ",
			" (___.__)__) ",
			"             ",
			"             ",
		},
		ConditionLightShowers: {
			"             ",
			" _`/\"\".-.    ",
			"  ,\\_(   ).  ",
			"   /(___(__) ",
			"     ' ' ' ' ",
			"    ' ' ' '  ",
			"             ",
		},
		ConditionHeavyShowers: {
			"             ",
			" _`/\"\".-.    ",
			"  ,\\_(   ).  ",
			"   /(___(__) ",
			"   ‚'‚'‚'‚'  ",
			"   ‚'‚'‚'‚'  ",
			"             ",
		},
		ConditionLightSnow: {
			"             ",
			"     .-.     ",
			"    (   ).   ",
			"   (___(__)  ",
			"    *  *  *  ",
			"   *  *  *   ",
			"             ",
		},
		ConditionHeavySnow: {
			"             ",
			"     .-.     ",
			"    (   ).   ",
			"   (___(__)  ",
			"   * * * *   ",
			"  * * * *    ",
			"             ",
		},
		ConditionThunderstorm: {
			"             ",
			"     .-.     ",
			"    (   ).   ",
			"   (___(__)  ",
			"    ⚡\"\"⚡\"\" ",
			"  ‚'‚'‚'‚'   ",
			"             ",
		},
		ConditionFog: {
			"             ",
			"             ",
			" _ - _ - _ - ",
			"  _ - _ - _  ",
			" _ - _ - _ - ",
			"             ",
			"             ",
		},
	}

	animatedIcon = map[string][][]string{
		ConditionSunny: {
			icon[ConditionSunny],
			{
				weatherArtBlank,
				"     \\ | /   ",
				"      .-.    ",
				"  -- (   ) --",
				"      `-'    ",
				"     / | \\   ",
				weatherArtBlank,
			},
		},
		ConditionPartlyCloudy: {
			icon[ConditionPartlyCloudy],
			{
				weatherArtBlank,
				"    \\  /     ",
				"  _ /\"\".-.   ",
				"    \\_(   ). ",
				"    /(___(__)",
				weatherArtBlank,
				weatherArtBlank,
			},
		},
		ConditionCloudy: {
			icon[ConditionCloudy],
			{
				weatherArtBlank,
				weatherArtBlank,
				"      .--.   ",
				"   .-(    ). ",
				"  (___.__)__)",
				weatherArtBlank,
				weatherArtBlank,
			},
		},
		ConditionVeryCloudy: {
			icon[ConditionVeryCloudy],
			{
				weatherArtBlank,
				weatherArtBlank,
				"    .--.     ",
				" .-(    ).   ",
				"(___.__)__)  ",
				weatherArtBlank,
				weatherArtBlank,
			},
			{
				weatherArtBlank,
				weatherArtBlank,
				"      .--.   ",
				"   .-(    ). ",
				"  (___.__)__)",
				weatherArtBlank,
				weatherArtBlank,
			},
		},
		ConditionLightShowers: {
			icon[ConditionLightShowers],
			{
				weatherArtBlank,
				" _`/\"\".-.    ",
				"  ,\\_(   ).  ",
				"   /(___(__) ",
				"    ' ' ' '  ",
				"     ' ' ' ' ",
				weatherArtBlank,
			},
		},
		ConditionHeavyShowers: {
			icon[ConditionHeavyShowers],
			{
				weatherArtBlank,
				" _`/\"\".-.    ",
				"  ,\\_(   ).  ",
				"   /(___(__) ",
				"    ‚'‚'‚'‚' ",
				"     ‚'‚'‚'‚'",
				weatherArtBlank,
			},
		},
		ConditionLightSnow: {
			icon[ConditionLightSnow],
			{
				weatherArtBlank,
				"     .-.     ",
				"    (   ).   ",
				"   (___(__)  ",
				"   *  *  *   ",
				"    *  *  *  ",
				weatherArtBlank,
			},
		},
		ConditionHeavySnow: {
			icon[ConditionHeavySnow],
			{
				weatherArtBlank,
				"     .-.     ",
				"    (   ).   ",
				"   (___(__)  ",
				"  * * * *    ",
				"   * * * *   ",
				weatherArtBlank,
			},
		},
		ConditionThunderstorm: {
			icon[ConditionThunderstorm],
			{
				weatherArtBlank,
				"     .-.     ",
				"    (   ).   ",
				"   (___(__)  ",
				"    ⚡  ⚡    ",
				"   ‚'‚'‚'‚'  ",
				weatherArtBlank,
			},
		},
		ConditionFog: {
			icon[ConditionFog],
			{
				weatherArtBlank,
				weatherArtBlank,
				" - _ - _ - _ ",
				" _ - _ - _ - ",
				" - _ - _ - _ ",
				weatherArtBlank,
				weatherArtBlank,
			},
		},
	}

	// coloredIcon colored icons with the same spacing
	coloredIcon = map[string][]string{
		ConditionSunny: {
			"             ",
			"\033[38;5;226m    \\   /    \033[0m",
			"\033[38;5;226m     .-.     \033[0m",
			"\033[38;5;226m  ― (   ) ―  \033[0m",
			"\033[38;5;226m     `-’     \033[0m",
			"\033[38;5;226m    /   \\    \033[0m",
			"             ",
		},
		ConditionPartlyCloudy: {
			"             ",
			"\033[38;5;226m   \\  /\033[0m      ",
			"\033[38;5;226m _ /\"\"\033[38;5;250m.-.    \033[0m",
			"\033[38;5;226m   \\_\033[38;5;250m(   ).  \033[0m",
			"\033[38;5;226m   /\033[38;5;250m(___(__) \033[0m",
			"             ",
			"             ",
		},
		ConditionCloudy: {
			"             ",
			"             ",
			"\033[38;5;250m     .--.    \033[0m",
			"\033[38;5;250m  .-(    ).  \033[0m",
			"\033[38;5;250m (___.__)__) \033[0m",
			"             ",
			"             ",
		},
		ConditionVeryCloudy: {
			"             ",
			"             ",
			"\033[38;5;240;1m     .--.    \033[0m",
			"\033[38;5;240;1m  .-(    ).  \033[0m",
			"\033[38;5;240;1m (___.__)__) \033[0m",
			"             ",
			"             ",
		},
		ConditionLightShowers: {
			"             ",
			"\033[38;5;226m _`/\"\"\033[38;5;250m.-.    \033[0m",
			"\033[38;5;226m  ,\\_\033[38;5;250m(   ).  \033[0m",
			"\033[38;5;226m   /\033[38;5;250m(___(__) \033[0m",
			"\033[38;5;111m     ' ' ' ' \033[0m",
			"\033[38;5;111m    ' ' ' '  \033[0m",
			"             ",
		},
		ConditionHeavyShowers: {
			"             ",
			"\033[38;5;226m _`/\"\"\033[38;5;240;1m.-.    \033[0m",
			"\033[38;5;226m  ,\\_\033[38;5;240;1m(   ).  \033[0m",
			"\033[38;5;226m   /\033[38;5;240;1m(___(__) \033[0m",
			"\033[38;5;21;1m   ‚'‚'‚'‚'  \033[0m",
			"\033[38;5;21;1m   ‚'‚'‚'‚'  \033[0m",
			"             ",
		},
		ConditionLightSnow: {
			"             ",
			"\033[38;5;250m     .-.     \033[0m",
			"\033[38;5;250m    (   ).   \033[0m",
			"\033[38;5;250m   (___(__)  \033[0m",
			"\033[38;5;255m    *  *  *  \033[0m",
			"\033[38;5;255m   *  *  *   \033[0m",
			"             ",
		},
		ConditionHeavySnow: {
			"             ",
			"\033[38;5;240;1m     .-.     \033[0m",
			"\033[38;5;240;1m    (   ).   \033[0m",
			"\033[38;5;240;1m   (___(__)  \033[0m",
			"\033[38;5;255;1m   * * * *   \033[0m",
			"\033[38;5;255;1m  * * * *    \033[0m",
			"             ",
		},
		ConditionThunderstorm: {
			"             ",
			"\033[38;5;240;1m     .-.     \033[0m",
			"\033[38;5;240;1m    (   ).   \033[0m",
			"\033[38;5;240;1m   (___(__)  \033[0m",
			"\033[38;5;228;5m    ⚡\033[38;5;111;25m\"\"\033[38;5;228;5m⚡\033[38;5;111;25m\"\" \033[0m",
			"\033[38;5;21;1m  ‚'‚'‚'‚'   \033[0m",
			"             ",
		},
		ConditionFog: {
			"             ",
			"             ",
			"\033[38;5;251m _ - _ - _ - \033[0m",
			"\033[38;5;251m  _ - _ - _  \033[0m",
			"\033[38;5;251m _ - _ - _ - \033[0m",
			"             ",
			"             ",
		},
	}

	coloredAnimatedIcon = map[string][][]string{
		ConditionSunny: {
			coloredIcon[ConditionSunny],
			{
				weatherArtBlank,
				"\033[38;5;226m     \\ | /   \033[0m",
				"\033[38;5;226m      .-.    \033[0m",
				"\033[38;5;226m  -- (   ) --\033[0m",
				"\033[38;5;226m      `-'    \033[0m",
				"\033[38;5;226m     / | \\   \033[0m",
				weatherArtBlank,
			},
		},
		ConditionPartlyCloudy: {
			coloredIcon[ConditionPartlyCloudy],
			{
				weatherArtBlank,
				"\033[38;5;226m    \\  /\033[0m     ",
				"\033[38;5;226m  _ /\"\"\033[38;5;250m.-.   \033[0m",
				"\033[38;5;226m    \\_\033[38;5;250m(   ). \033[0m",
				"\033[38;5;226m    /\033[38;5;250m(___(__)\033[0m",
				weatherArtBlank,
				weatherArtBlank,
			},
		},
		ConditionCloudy: {
			coloredIcon[ConditionCloudy],
			{
				weatherArtBlank,
				weatherArtBlank,
				"\033[38;5;250m      .--.   \033[0m",
				"\033[38;5;250m   .-(    ). \033[0m",
				"\033[38;5;250m  (___.__)__)\033[0m",
				weatherArtBlank,
				weatherArtBlank,
			},
		},
		ConditionVeryCloudy: {
			coloredIcon[ConditionVeryCloudy],
			{
				weatherArtBlank,
				weatherArtBlank,
				"\033[38;5;240;1m    .--.     \033[0m",
				"\033[38;5;240;1m .-(    ).   \033[0m",
				"\033[38;5;240;1m(___.__)__)  \033[0m",
				weatherArtBlank,
				weatherArtBlank,
			},
			{
				weatherArtBlank,
				weatherArtBlank,
				"\033[38;5;240;1m      .--.   \033[0m",
				"\033[38;5;240;1m   .-(    ). \033[0m",
				"\033[38;5;240;1m  (___.__)__)\033[0m",
				weatherArtBlank,
				weatherArtBlank,
			},
		},
		ConditionLightShowers: {
			coloredIcon[ConditionLightShowers],
			{
				weatherArtBlank,
				"\033[38;5;226m _`/\"\"\033[38;5;250m.-.    \033[0m",
				"\033[38;5;226m  ,\\_\033[38;5;250m(   ).  \033[0m",
				"\033[38;5;226m   /\033[38;5;250m(___(__) \033[0m",
				"\033[38;5;111m    ' ' ' '  \033[0m",
				"\033[38;5;111m     ' ' ' ' \033[0m",
				weatherArtBlank,
			},
		},
		ConditionHeavyShowers: {
			coloredIcon[ConditionHeavyShowers],
			{
				weatherArtBlank,
				"\033[38;5;226m _`/\"\"\033[38;5;240;1m.-.    \033[0m",
				"\033[38;5;226m  ,\\_\033[38;5;240;1m(   ).  \033[0m",
				"\033[38;5;226m   /\033[38;5;240;1m(___(__) \033[0m",
				"\033[38;5;21;1m    ‚'‚'‚'‚' \033[0m",
				"\033[38;5;21;1m     ‚'‚'‚'‚'\033[0m",
				weatherArtBlank,
			},
		},
		ConditionLightSnow: {
			coloredIcon[ConditionLightSnow],
			{
				weatherArtBlank,
				"\033[38;5;250m     .-.     \033[0m",
				"\033[38;5;250m    (   ).   \033[0m",
				"\033[38;5;250m   (___(__)  \033[0m",
				"\033[38;5;255m   *  *  *   \033[0m",
				"\033[38;5;255m    *  *  *  \033[0m",
				weatherArtBlank,
			},
		},
		ConditionHeavySnow: {
			coloredIcon[ConditionHeavySnow],
			{
				weatherArtBlank,
				"\033[38;5;240;1m     .-.     \033[0m",
				"\033[38;5;240;1m    (   ).   \033[0m",
				"\033[38;5;240;1m   (___(__)  \033[0m",
				"\033[38;5;255;1m  * * * *    \033[0m",
				"\033[38;5;255;1m   * * * *   \033[0m",
				weatherArtBlank,
			},
		},
		ConditionThunderstorm: {
			coloredIcon[ConditionThunderstorm],
			{
				weatherArtBlank,
				"\033[38;5;240;1m     .-.     \033[0m",
				"\033[38;5;240;1m    (   ).   \033[0m",
				"\033[38;5;240;1m   (___(__)  \033[0m",
				"\033[38;5;228;5m    ⚡  ⚡    \033[0m",
				"\033[38;5;21;1m   ‚'‚'‚'‚'  \033[0m",
				weatherArtBlank,
			},
		},
		ConditionFog: {
			coloredIcon[ConditionFog],
			{
				weatherArtBlank,
				weatherArtBlank,
				"\033[38;5;251m - _ - _ - _ \033[0m",
				"\033[38;5;251m _ - _ - _ - \033[0m",
				"\033[38;5;251m - _ - _ - _ \033[0m",
				weatherArtBlank,
				weatherArtBlank,
			},
		},
	}
)

// getIcon returns the ASCII art for a given weather condition with proper spacing
func getIcon(name string, useColors bool, frame int) []string {
	if frame < 0 {
		frame = 0
	}

	if useColors {
		if frames, ok := coloredAnimatedIcon[name]; ok && len(frames) > 0 {
			return frames[frame%len(frames)]
		}
	}

	if frames, ok := animatedIcon[name]; ok && len(frames) > 0 {
		return frames[frame%len(frames)]
	}

	if useColors {
		if ci, ok := coloredIcon[name]; ok {
			return ci
		}
	}
	if !useColors {
		return icon[name]
	}

	return icon[name]
}

func resolveWeatherIconName(weatherMain string, weatherID int) string {
	if weatherID >= 0 && weatherID <= 99 {
		baseMain := openMeteoCodeToMainCondition(weatherID)
		if weatherMain != "" && weatherMain != ConditionUnknown && weatherMain != baseMain {
			switch weatherMain {
			case ConditionRain:
				return ConditionLightShowers
			case ConditionDrizzle:
				return ConditionLightShowers
			case ConditionSnow:
				return ConditionLightSnow
			case ConditionThunderstorm:
				return ConditionThunderstorm
			case ConditionFog:
				return ConditionFog
			}
		}
	}

	iconMap := map[int]string{
		// Open-Meteo WMO weather codes
		0:  ConditionSunny,
		1:  ConditionPartlyCloudy,
		2:  ConditionCloudy,
		3:  ConditionVeryCloudy,
		45: ConditionFog,
		48: ConditionFog,
		51: ConditionLightShowers,
		53: ConditionLightShowers,
		55: ConditionHeavyShowers,
		56: ConditionHeavyShowers,
		57: ConditionHeavyShowers,
		61: ConditionLightShowers,
		63: ConditionLightShowers,
		65: ConditionHeavyShowers,
		66: ConditionHeavyShowers,
		67: ConditionHeavyShowers,
		71: ConditionLightSnow,
		73: ConditionLightSnow,
		75: ConditionHeavySnow,
		77: ConditionLightSnow,
		80: ConditionLightShowers,
		81: ConditionLightShowers,
		82: ConditionHeavyShowers,
		85: ConditionLightSnow,
		86: ConditionHeavySnow,
		95: ConditionThunderstorm,
		96: ConditionThunderstorm,
		99: ConditionThunderstorm,

		// Thunderstorm
		200: ConditionThunderstorm,
		201: ConditionThunderstorm,
		202: ConditionThunderstorm,
		210: ConditionThunderstorm,
		211: ConditionThunderstorm,
		212: ConditionThunderstorm,
		221: ConditionThunderstorm,
		230: ConditionThunderstorm,
		231: ConditionThunderstorm,
		232: ConditionThunderstorm,

		// Drizzle
		300: ConditionLightShowers,
		301: ConditionLightShowers,
		302: ConditionLightShowers,
		310: ConditionLightShowers,
		311: ConditionLightShowers,
		312: ConditionLightShowers,
		313: ConditionLightShowers,
		314: ConditionLightShowers,
		321: ConditionLightShowers,

		// Rain
		500: ConditionLightShowers,
		501: ConditionLightShowers,
		502: ConditionHeavyShowers,
		503: ConditionHeavyShowers,
		504: ConditionHeavyShowers,
		511: ConditionLightSnow,
		520: ConditionLightShowers,
		521: ConditionLightShowers,
		522: ConditionHeavyShowers,
		531: ConditionHeavyShowers,

		// Snow
		600: ConditionLightSnow,
		601: ConditionHeavySnow,
		602: ConditionHeavySnow,
		611: ConditionLightSnow,
		612: ConditionLightSnow,
		613: ConditionLightSnow,
		615: ConditionLightSnow,
		616: ConditionLightSnow,
		620: ConditionLightSnow,
		621: ConditionHeavySnow,
		622: ConditionHeavySnow,

		// Atmosphere
		701: ConditionFog,
		711: ConditionFog,
		721: ConditionFog,
		731: ConditionFog,
		741: ConditionFog,
		751: ConditionFog,
		761: ConditionFog,
		762: ConditionFog,
		771: ConditionFog,
		781: ConditionFog,

		// Clear
		800: ConditionSunny,

		// Clouds
		801: ConditionPartlyCloudy,
		802: ConditionCloudy,
		803: ConditionVeryCloudy,
		804: ConditionVeryCloudy,
	}

	iconName := ConditionUnknown
	if name, ok := iconMap[weatherID]; ok {
		iconName = name
	} else {
		switch weatherMain {
		case ConditionClear:
			iconName = ConditionSunny
		case ConditionClouds:
			iconName = ConditionCloudy
		case ConditionRain:
			iconName = ConditionLightShowers
		case ConditionDrizzle:
			iconName = ConditionLightShowers
		case ConditionThunderstorm:
			iconName = ConditionThunderstorm
		case ConditionSnow:
			iconName = ConditionLightSnow
		case ConditionMist, ConditionSmoke, ConditionHaze, ConditionDust, ConditionFog, ConditionSand, ConditionAsh, ConditionSquall, ConditionTornado:
			iconName = ConditionFog
		}
	}

	return iconName
}

func getWeatherAnimationFrameCount(weatherMain string, weatherID int) int {
	iconName := resolveWeatherIconName(weatherMain, weatherID)
	if frames, ok := animatedIcon[iconName]; ok && len(frames) > 0 {
		return len(frames)
	}

	return 1
}

// getWeatherIcon determines which icon to use based on weather condition.
func getWeatherIcon(weatherMain string, weatherID int, useColors bool, frame int) []string {
	iconName := resolveWeatherIconName(weatherMain, weatherID)
	return getIcon(iconName, useColors, frame)
}
