package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ashish0kumar/stormy/internal/weather"
	"github.com/fatih/color"
	"github.com/k0kubun/go-ansi"
	"golang.org/x/term"
)

// version is set during build time using -ldflags
var version = "dev"

const (
	liveRefreshInterval = 15 * time.Second
	animationFrameDelay = 800 * time.Millisecond
)

func restoreTerminal() {
	_, _ = ansi.Print("\x1b[?25h\x1b[?1049l")
}

func prepareLiveTerminal() {
	_, _ = ansi.Print("\x1b[?1049h\x1b[2J\x1b[H\x1b[?25l")
}

func init() {
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM, syscall.SIGQUIT)
	go func() {
		stop := <-c
		// reset cursor visibility for live mode
		restoreTerminal()
		switch stop {
		case os.Interrupt, syscall.SIGTERM:
			_, _ = fmt.Fprintf(
				os.Stderr, "\n\n[%s] Program interrupted. Bye!\n", color.New(color.FgRed).SprintFunc()("x"),
			)
			os.Exit(1)
		case syscall.SIGQUIT:
			fmt.Printf("\n\n[%s] Stopping now, bye!\n", color.New(color.FgGreen).SprintFunc()("✓"))
			os.Exit(0)
		}
	}()
}

func listenForQuit(stop chan struct{}) {
	var shouldExit, shouldInterrupt bool
	fd := int(os.Stdin.Fd())
	// Switch stdin into 'raw' mode
	oldState, errRaw := term.MakeRaw(fd)
	if errRaw != nil {
		_, _ = fmt.Fprintf(os.Stderr, "Error setting raw mode: %v\n", errRaw)
		return
	}
	// Make stdin non-blocking so reads return immediately when no key is pressed,
	// allowing the stop channel to be checked without requiring a keypress.
	_ = syscall.SetNonblock(fd, true)
	defer func() {
		_ = syscall.SetNonblock(fd, false)
		_ = term.Restore(fd, oldState)
		if shouldExit {
			restoreTerminal()
			fmt.Printf("\n\n[%s] Stopping now, bye!\n", color.New(color.FgGreen).SprintFunc()("✓"))
			os.Exit(0)
		}
		if shouldInterrupt {
			restoreTerminal()
			_, _ = fmt.Fprintf(
				os.Stderr, "\n\n[%s] Program interrupted. Bye!\n", color.New(color.FgRed).SprintFunc()("x"),
			)
			os.Exit(1)
		}
	}()

	buffer := make([]byte, 1)
	for {
		select {
		case <-stop:
			return
		default:
		}

		n, err := syscall.Read(fd, buffer)
		if n == 0 || err == syscall.EAGAIN || err == syscall.EWOULDBLOCK {
			// No key available yet; sleep briefly to avoid spinning.
			time.Sleep(50 * time.Millisecond)
			continue
		}
		if err != nil {
			time.Sleep(50 * time.Millisecond)
			continue
		}

		char := buffer[0]
		if char == 'q' || char == 'Q' {
			shouldExit = true
			return
		}
		if char == 3 { // Ctrl+C
			shouldInterrupt = true
			return
		}
	}
}

func main() {
	// Parse command line flags
	flags := weather.ParseFlags()

	// Handle version flag
	if flags.Version {
		fmt.Printf("stormy version %s\n", version)
		os.Exit(0)
	}

	// Read/create config
	config := weather.ReadConfig()

	// Override config with command line flags if provided
	preFlagsConfig := config
	weather.ApplyFlags(&config, flags)

	scanner := bufio.NewScanner(os.Stdin)

	// Check if the city is set
	if config.City == "" {
		fmt.Printf("No city found in your configuration, please enter the city to check the weather for: ")
		scanner.Scan()
		newCity := scanner.Text()
		config.City = newCity
		preFlagsConfig.City = newCity
		err := weather.WriteConfig(preFlagsConfig, weather.GetConfigPath())
		if err != nil {
			_, _ = fmt.Fprintf(os.Stderr, "Failed to update your stored config: %v\n", err)
			_, _ = fmt.Fprintln(os.Stderr, "You'll need to enter your city back next time if still not provided through the configuration or command line flags")
			_, _ = fmt.Fprintln(os.Stderr, "Proceeding with the provided city")
		}
	}

	// Check if the API key and city are set
	if config.Provider == weather.ProviderOpenWeatherMap && config.ApiKey == "" {
		fmt.Printf("No API key provided for %s, please enter it: ", config.Provider)
		scanner.Scan()
		apiKey := scanner.Text()
		config.ApiKey = apiKey
		preFlagsConfig.ApiKey = apiKey
		err := weather.WriteConfig(preFlagsConfig, weather.GetConfigPath())
		if err != nil {
			_, _ = fmt.Fprintf(os.Stderr, "Failed to update your stored config: %v\n", err)
			_, _ = fmt.Fprintln(os.Stderr, "You'll need to enter your API key back next time if still not provided through the configuration or command line flags")
			_, _ = fmt.Fprintln(os.Stderr, "Proceeding with the provided API key")
		}
	}

	if config.LiveMode {
		runLiveMode(config)
		return
	}

	weather.DisplayWeather(fetchWeatherOrExit(config), config)
}

func fetchWeatherOrExit(config weather.Config) *weather.Weather {
	weatherData, err := weather.FetchWeather(config)
	if err != nil {
		restoreTerminal()
		_, _ = fmt.Fprintf(os.Stderr, "Failed to fetch weather data: %v\n", err)
		if errors.Is(err, weather.ErrUnsupportedQuery) {
			_, _ = fmt.Fprintf(
				os.Stderr, "Detailed queries are not supported by %s, try using other providers.\n",
				weather.ProviderOpenMeteo,
			)
		} else {
			if config.Provider == weather.ProviderOpenWeatherMap {
				_, _ = fmt.Fprintln(os.Stderr, "Please check your internet connection and API key.")
			} else {
				_, _ = fmt.Fprintln(os.Stderr, "Please check your internet connection.")
			}
		}
		os.Exit(1)
	}

	return weatherData
}

func resetLiveRender() {
	_, _ = ansi.Print("\x1b[2J\x1b[H")
}

func runLiveMode(config weather.Config) {
	weatherData := fetchWeatherOrExit(config)

	prepareLiveTerminal()
	stop := make(chan struct{})
	go listenForQuit(stop)
	defer close(stop)

	weather.DisplayWeatherFrame(weatherData, config, 0)
	frameCount := weather.AnimationFrameCount(weatherData)
	frame := 0

	refreshTicker := time.NewTicker(liveRefreshInterval)
	defer refreshTicker.Stop()

	var animationTicker *time.Ticker
	if config.Animate && frameCount > 1 {
		animationTicker = time.NewTicker(animationFrameDelay)
		defer animationTicker.Stop()
	}

	var animationCh <-chan time.Time
	if animationTicker != nil {
		animationCh = animationTicker.C
	}

	for {
		select {
		case <-animationCh:
			frame = (frame + 1) % frameCount
			resetLiveRender()
			weather.DisplayWeatherFrame(weatherData, config, frame)
		case <-refreshTicker.C:
			refreshedWeather, err := weather.FetchWeather(config)
			if err != nil {
				resetLiveRender()
				weather.DisplayWeatherFrame(weatherData, config, frame)
				_, _ = fmt.Fprintf(
					os.Stderr,
					"\nRefresh failed: %v (keeping last successful weather data)\n",
					err,
				)
				continue
			}
			weatherData = refreshedWeather
			frame = 0
			frameCount = weather.AnimationFrameCount(weatherData)
			if animationTicker != nil {
				animationTicker.Stop()
				animationTicker = nil
				animationCh = nil
			}
			if config.Animate && frameCount > 1 {
				animationTicker = time.NewTicker(animationFrameDelay)
				animationCh = animationTicker.C
			}
			resetLiveRender()
			weather.DisplayWeatherFrame(weatherData, config, frame)
		}
	}
}
