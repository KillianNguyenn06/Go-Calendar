package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"time"
)

// ==========================================
// 1) Appointment Object
// ==========================================
type calendar struct {
	event []appointment
	month int //Need month and cannot use vt.Month() because it cant store event
}

// ==========================================
// 2) Calendar Object
// ==========================================
type appointment struct {
	date        time.Time
	description string
}

// ==========================================
// 2.1) Append/Add new Event Method
// ==========================================
func (c *calendar) appendEvent(userDate time.Time, desc string) {

	// Check for Duplication in Event
	for _, exist := range c.event {
		if exist.date.Equal(userDate) && exist.description == desc {
			return
		}
	}
	newEvent := appointment{
		date:        userDate,
		description: desc,
	}

	c.event = append(c.event, newEvent)

}

// ==========================================
// 2.2) Display Scheduled Event Method
// ==========================================
func (c *calendar) displayEvent() {

	// Compare event[i] with event[j] and orders them earliest to latest
	sort.Slice(c.event, func(i int, j int) bool {
		return c.event[i].date.Before(c.event[j].date)
	})

	hasEvent := false
	for i, appt := range c.event {
		if len(c.event) > 0 {
			hasEvent = true
			fmt.Printf("\n\t-> [%v] %v %v%v, %v: %v", i+1, appt.date.Month().String(), appt.date.Day(), getPostFix(appt.date.Day()), appt.date.Year(), appt.description)
		}
	}
	if !hasEvent {
		fmt.Print("\n\t-> No Scheduled Event!\n")
	}
	fmt.Println()
}

// ==========================================
// 2.3) Return Event's Index
// ==========================================
func (c *calendar) getEventIndex(index int) (int, error) {
	sliceIndex := index - 1

	if sliceIndex < 0 || sliceIndex >= len(c.event) {
		return -1, fmt.Errorf("\n\tError: Event not found!\n")
	}
	return sliceIndex, nil
}

// ==========================================
// 2.4) Display Annual Calendar
// ==========================================
func (c *calendar) displayCalendar() {

	// Compare event[i] with event[j] and orders them earliest to latest
	sort.Slice(c.event, func(i int, j int) bool {
		return c.event[i].date.Before(c.event[j].date)
	})

	fmt.Print("\033[H\033[2J")
	fmt.Print("\n\t=============================================")
	fmt.Print("\n\t\t\tANNUAL CALENDAR")
	fmt.Print("\n\t=============================================")

	hasAnyEvents := false

	// 1. Loop through all 12 months (January to December)
	for m := 1; m <= 12; m++ {
		monthName := time.Month(m).String()
		monthHasEvents := false

		// 2. Scan through your entire flat slice
		for _, appt := range c.event {
			// Check if this event belongs to the current month 'm'
			if int(appt.date.Month()) == m {
				// If it's the first event we found for this month, print the Month Header!
				if !monthHasEvents {
					fmt.Printf("\n\t%s:\n", monthName)
					monthHasEvents = true
					hasAnyEvents = true
				}

				// Print the event with your postfix helper
				day := appt.date.Day()
				fmt.Printf("\t- %d%s: %s\n", day, getPostFix(day), appt.description)
			}
		}
	}

	if !hasAnyEvents {
		fmt.Println("\n\t-> No Scheduled Events for the entire year!")
	}
}

// ==========================================
// 3) VirtualTime Object
// ==========================================
type virtualTime struct {
	currentTime time.Time
}

// ==========================================
// 3.1) Reset to Machine Time
// ==========================================
func (vt *virtualTime) reset() {
	vt.currentTime = time.Now()
}

// ==========================================
// 3.2) Create new instance
// ==========================================
func newVirtualTime() *virtualTime { //Constructor
	return &virtualTime{currentTime: time.Now()}
}

// ==========================================
// 3.3) Increment Day by N(th)
// ==========================================
func (vt *virtualTime) incrementDate(day int) {
	vt.currentTime = vt.currentTime.AddDate(0, 0, day)
}

// ==========================================
// 3.4) Decrement Day by N(th)
// ==========================================
func (vt *virtualTime) decrementDate(day int) {
	vt.currentTime = vt.currentTime.AddDate(0, 0, -day)
}

// ==========================================
// 3.5) Adjust New Day
// ==========================================
func (vt *virtualTime) setDay(day int) error {

	err := vt.dayValidation(day)
	if err != nil {
		return err
	} else {
		update := time.Date(vt.currentTime.Year(), vt.currentTime.Month(), day, 0, 0, 0, 0, time.Local)
		vt.currentTime = update
	}

	return nil
}

// ==========================================
// 3.6) Day Validation
// ==========================================
func (vt *virtualTime) dayValidation(day int) error {

	if day < 1 || day > 31 {
		return fmt.Errorf("\n\tInvalid Date!\n")
	} else if (vt.currentTime.Month() == 4 ||
		vt.currentTime.Month() == 6 ||
		vt.currentTime.Month() == 9 ||
		vt.currentTime.Month() == 11) && day > 30 {
		return fmt.Errorf("\n\tInvalid Date! %v (%v) only have 30 days!\n", int(vt.currentTime.Month()), vt.currentTime.Month().String())
	} else if vt.currentTime.Month() == 2 && !leapYear(vt.currentTime.Year()) && day > 29 {
		return fmt.Errorf("\n\tInvalid Date! Cannot change to %v due to not being a Leap Year!\n", day)
	}
	return nil
}

// ==========================================
// 3.7) Adjust New Month
// ==========================================
func (vt *virtualTime) setMonth(month int) error {

	err := vt.monthValidation(month)
	if err != nil {
		return err
	} else {
		update := time.Date(vt.currentTime.Year(), time.Month(month), vt.currentTime.Day(), 0, 0, 0, 0, time.Local)
		vt.currentTime = update
	}
	return nil
}

// ==========================================
// 3.8) Month Validation
// ==========================================
func (vt *virtualTime) monthValidation(month int) error {

	if month < 1 || month > 12 {
		return fmt.Errorf("\n\tInvalid Input! Please select month between 1...12.\n")
	} else if (month == 4 ||
		month == 6 ||
		month == 9 ||
		month == 11) && vt.currentTime.Day() > 30 {
		return fmt.Errorf("\n\tInvalid Month! %v only have 30 days!\n", time.Month(month).String())
	} else if month == 2 && !leapYear(vt.currentTime.Year()) && vt.currentTime.Day() > 28 {
		return fmt.Errorf("\n\tInvalid Month! %v only have 28 days in %v!\n", time.Month(month).String(), vt.currentTime.Year())
	}
	return nil
}

// ==========================================
// 3.9) Adjust New Year
// ==========================================
func (vt *virtualTime) setYear(year int) error {

	err := vt.yearValidation(year)
	if err != nil {
		return err
	} else {
		update := time.Date(year, vt.currentTime.Month(), vt.currentTime.Day(), 0, 0, 0, 0, time.Local)
		vt.currentTime = update
	}
	return nil
}

// ==========================================
// 3.10) Year Validation
// ==========================================
func (vt *virtualTime) yearValidation(year int) error {

	if year < 1000 || year > 9999 {
		return fmt.Errorf("\n\tInvalid Year! Enter year between 1000...9999.\n")
	}
	return nil
}

// ==========================================
// 3.11) Display the Whole Calendar
// ==========================================
func (vt *virtualTime) displayCalendar() {

	fmt.Printf("\nCurrent: %v, %v %v%v, %v", vt.currentTime.Weekday(), vt.currentTime.Month().String(), vt.currentTime.Day(), getPostFix(vt.currentTime.Day()), vt.currentTime.Year())
	fmt.Printf("\nDate:    %v%v", vt.currentTime.Day(), getPostFix(vt.currentTime.Day()))
	fmt.Printf("\nMonth:   %v (%v)", int(vt.currentTime.Month()), vt.currentTime.Month().String())
	fmt.Printf("\nYear:    %v", vt.currentTime.Year())
	fmt.Printf("\n-----------------------------------")
}

// ==========================================
// 4) API Holiday Object
// ==========================================
type APIHoliday struct {
	Date string `json:"date"`
	Name string `json:"name"`
}

// ==========================================
// 4.1) Fetch Holiday API
// ==========================================
func (c *calendar) fetchAPI(year int, countryCode string) error {

	url := fmt.Sprintf("https://date.nager.at/api/v3/PublicHolidays/%d/%s", year, countryCode)

	respone, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("\n\tError: Unable to fetch data!\n")
	}
	defer respone.Body.Close()

	if respone.StatusCode != http.StatusOK {
		return fmt.Errorf("\n\tAPI returned bad status: %s\n", respone.Status)
	}

	var api []APIHoliday
	if err := json.NewDecoder(respone.Body).Decode(&api); err != nil {
		return fmt.Errorf("\n\tError: Failed to parse data!\n")
	}

	for _, h := range api {
		parseDate, err := time.Parse("2006-01-02", h.Date)
		if err != nil {
			continue
		}

		c.appendEvent(parseDate, "[Holiday]"+h.Name)
	}
	return nil
}

func leapYear(year int) bool {
	return year%4 == 0 && (year%100 != 0 || year%400 == 0)
}

func getPostFix(day int) string {

	switch day {
	case 1, 21, 31:
		return "st"
	case 2, 22:
		return "nd"
	case 3, 23:
		return "rd"
	default:
		return "th"
	}
}

func pause() {
	fmt.Print("\n\tPress Enter to continue...")
	fmt.Scanln()
	fmt.Print("\033[H\033[2J")
}

func menu() {

	fmt.Print("\n\t1) Change Date")
	fmt.Print("\n\t2) Schedule Event Date")
	fmt.Print("\n\t3) Display Calendar")
	fmt.Print("\n\t4) Reset Date")
	fmt.Print("\n\t5) Fetch Public Holidays")
	fmt.Print("\n\t6) Empty Whole Calendar")
	fmt.Print("\n\t------------------------------")
	fmt.Print("\n\t0) Exit Program")
	fmt.Print("\n\t------------------------------")
}
