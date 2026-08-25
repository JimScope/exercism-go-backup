// Package weather package returns climate conditions for diferents
// locations in Goblinocus.
package weather

var (
    // CurrentCondition holds the current weather.
	CurrentCondition string
    // CurrentLocation holds the current location.
	CurrentLocation  string
)

// Forecast returns the weather for a certain location in Goblinocus.
func Forecast(city, condition string) string {
	CurrentLocation, CurrentCondition = city, condition
	return CurrentLocation + " - current weather condition: " + CurrentCondition
}
