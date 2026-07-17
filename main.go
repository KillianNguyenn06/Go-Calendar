package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

func main() {
	virtualTime := newVirtualTime()
	newCalendar := &calendar{}
	scanner := bufio.NewScanner(os.Stdin) //Replace fmt.Scan in order to read space between string

	for {
		fmt.Print("\033[H\033[2J")
		virtualTime.displayCalendar()
		menu()

		var choice int
		fmt.Print("\n\tOption: ")
		_, err := fmt.Scan(&choice)
		if err != nil {
			fmt.Print("\n\tInvalid Input!")
			continue
		}
		switch choice {
		case 1:
			adjustDate(virtualTime)
		case 2:
			scheduleEvent(scanner, newCalendar)
		case 3:
			newCalendar.displayCalendar()
			fmt.Print("\n\tPress Enter to continue...") //Still only display Event, NOT the whole Calendar
			fmt.Scanln()
		case 4:
			virtualTime.reset()
		case 5:
			storeAPI(newCalendar)
		case 6:
			deleteCalendar(newCalendar)
			pause()
		case 0:
			os.Exit(0)
		default:
			fmt.Print("\n\tPlease choose the correct option!\n")
		}
	}

}

func adjustDate(vt *virtualTime) {
	fmt.Print("\033[H\033[2J")
	for {
		var choice int
		vt.displayCalendar()
		fmt.Print("\n\t1) Change the Date")
		fmt.Print("\n\t2) Change the Month")
		fmt.Print("\n\t3) Change the Year")
		fmt.Print("\n\t4) Jump ahead N Day")
		fmt.Print("\n\t5) Jump back N Day")
		fmt.Print("\n\t-----------------------")
		fmt.Print("\n\t0) Return to Main Menu")
		fmt.Print("\n\t-----------------------")
		fmt.Print("\n\tOption: ")
		fmt.Scan(&choice)

		switch choice {
		case 1:
			var userDate int
			fmt.Print("\n\tEnter the Date: ")
			_, err := fmt.Scan(&userDate)
			if err != nil {
				fmt.Printf("\n\tError: %v", err)
			} else {
				err = vt.setDay(userDate)
				if err != nil {
					fmt.Print(err)
				} else {
					fmt.Printf("\n\tSuccessfully change Day to %v\n", userDate)
					pause()
				}
			}

		case 2:
			var userMonth int
			fmt.Print("\n\tEnter the Month: ")
			_, err := fmt.Scan(&userMonth)
			if err != nil {
				fmt.Printf("\n\tError: %v\n", err)
			} else {
				err = vt.setMonth(userMonth)
				if err != nil {
					fmt.Print(err)
				} else {
					fmt.Printf("\n\tSuccessfully change Month to %v (%v)\n", userMonth, time.Month(userMonth).String())
					pause()
				}
			}

		case 3:
			var userYear int
			fmt.Print("\n\tEnter the Year: ")
			_, err := fmt.Scan(&userYear)
			if err != nil {
				fmt.Printf("\n\tError: %v\n", err)
			} else {
				err = vt.setYear(userYear)
				if err != nil {
					fmt.Print(err)
				} else {
					fmt.Printf("\n\tSuccessfully change Year to %v\n", userYear)
					pause()
				}
			}
		case 4:
			var jumpForward int
			fmt.Print("\n\tEnter N day to jump forward: ")
			_, err := fmt.Scan(&jumpForward)
			if err != nil {
				fmt.Printf("\n\tError: %v\n", err)
			} else {
				vt.incrementDate(jumpForward)
				fmt.Printf("\n\tSuccessfully jumped %v day(s) ahead\n", jumpForward)
				pause()
			}

		case 5:
			var jumpBack int
			fmt.Print("\n\tEnter N day to jump back: ")
			_, err := fmt.Scan(&jumpBack)
			if err != nil {
				fmt.Printf("\n\tError: %v\n", err)
			} else {
				vt.decrementDate(jumpBack)
				fmt.Printf("\n\tSuccessfully went back %v day(s)\n", jumpBack)
				pause()
			}

		case 0:
			return
		default:
			fmt.Print("\n\tInvalid Option!\n")
		}
	}

}

func scheduleEvent(scanner *bufio.Scanner, c *calendar) {

	var userDay, userMonth, userYear int
	fmt.Print("\033[H\033[2J")

	for {

		var choice int
		fmt.Print("\n\t1) Schedule an Event")
		fmt.Print("\n\t2) Reschedule/Change an Event")
		fmt.Print("\n\t3) Delete a Scheduled Event")
		fmt.Print("\n\t4) Display Scheduled Event")
		fmt.Print("\n\t-------------------------------")
		fmt.Print("\n\t0) Return to Main Menu")
		fmt.Print("\n\t-------------------------------")
		fmt.Print("\n\tOption: ")
		fmt.Scan(&choice)

		switch choice {
		case 1:

			fmt.Print("\n\tEvent's Description: ")
			scanner.Scan() //Tell scanner to read the next full line
			desc := strings.TrimSpace(scanner.Text())
			fmt.Print("\tEnter Event's Year: ")
			fmt.Scan(&userYear)
			fmt.Print("\tEnter Event's Month: ")
			fmt.Scan(&userMonth)
			fmt.Print("\tEnter Event's Day: ")
			fmt.Scan(&userDay)

			validation := time.Date(userYear, time.Month(userMonth), userDay, 0, 0, 0, 0, time.Local)
			if validation.Day() != userDay || int(validation.Month()) != userMonth {
				fmt.Print("\n\tInvalid Date Combination!\n\tSchedule Event Failed!\n")
				pause()
			} else {
				fmt.Printf("\n\tScheduled Event: %v %v%v, %v ", time.Month(userMonth).String(), userDay, getPostFix(userDay), userYear)
				fmt.Printf("\n\tEvent's Title: %v\n", desc)
				pause()
				c.appendEvent(validation, desc)
			}

		case 2:
			if len(c.event) == 0 {
				fmt.Print("\n\tNo Scheduled Event!\n")
			} else {
				index := 0
				c.displayEvent()
				fmt.Print("\n\tSelect Event's Index to Reschedule: ")
				_, err := fmt.Scan(&index)
				if err != nil {
					fmt.Println(err)
					continue
				} else {
					index, err = c.getEventIndex(index)
					if err != nil {
						fmt.Println(err)
						continue
					} else {
						eventChange := &c.event[index] //Access by Index

						fmt.Print("\n\tEvent's Description: ")
						scanner.Scan() //Tell scanner to read the next full line
						desc := strings.TrimSpace(scanner.Text())
						fmt.Print("\tEnter Event's Year: ")
						fmt.Scan(&userYear)
						fmt.Print("\tEnter Event's Month: ")
						fmt.Scan(&userMonth)
						fmt.Print("\tEnter Event's Day: ")
						fmt.Scan(&userDay)

						validation := time.Date(userYear, time.Month(userMonth), userDay, 0, 0, 0, 0, time.Local)
						if validation.Day() != userDay || int(validation.Month()) != userMonth {
							fmt.Print("\n\tInvalid Date Combination!\n\tReschedule Event Failed!\n")
							pause()
						} else {
							fmt.Printf("\n\tRescheduled Event: %v %v%v, %v ", time.Month(userMonth).String(), userDay, getPostFix(userDay), userYear)
							fmt.Printf("\n\tEvent's Title: %v\n", desc)
							pause()
							eventChange.date = time.Date(userYear, time.Month(userMonth), userDay, 0, 0, 0, 0, time.Local)
							eventChange.description = desc
						}
					}
				}
			}

		case 3:
			if len(c.event) == 0 {
				fmt.Print("\n\tNo Scheduled Event!\n")
			} else {
				index := 0
				c.displayEvent()
				fmt.Print("\n\tSelect Event's Index to Remove: ")
				_, err := fmt.Scan(&index)
				if err != nil {
					fmt.Println(err)
					continue
				} else {
					index, err = c.getEventIndex(index)
					if err != nil {
						fmt.Println(err)
						continue
					} else {
						c.event = append(c.event[:index], c.event[index+1:]...)
						fmt.Printf("\n\tSuccessfully Remove Event at index[%v]\n", index+1)
						// ':' means working with range
						// Going from all left : not including index : then all right(which is index+1)...
						pause()
					}
				}
			}
		case 4:
			c.displayEvent()
		case 0:
			return
		default:
			fmt.Print("\n\tInvalid Option!")
		}

	}

}

func storeAPI(c *calendar) {

	var countryCode string
	var year int

	fmt.Print("\n\tEnter Country Code to Fetch Holidays (US, CA,...): ")
	fmt.Scan(&countryCode)
	fmt.Print("\n\tEnter Year to Fetch Holidays: ")
	fmt.Scan(&year)

	err := c.fetchAPI(year, strings.ToUpper(countryCode))
	if err != nil {
		fmt.Printf("\n\tERROR: %s", err)
		pause()
	} else {
		fmt.Print("\n\tSuccessfully Fetch Data!\n")
		pause()
	}

}

func deleteCalendar(c *calendar) {

	if len(c.event) == 0 {
		fmt.Print("\n\tNo Event to Empty!\n")
		return
	} else {
		c.event = nil
		fmt.Print("\n\tSuccessfully Empty All Events!\n") //Need validation
	}
}
