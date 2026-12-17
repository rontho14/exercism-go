package partyrobot

import (
	"fmt"
	"strconv"
)

// Welcome greets a person by name.
func Welcome(name string) string {
	welcome := fmt.Sprintf("Welcome to my party, %s!", name)
	return welcome
}

// HappyBirthday wishes happy birthday to the birthday person and exclaims their age.
func HappyBirthday(name string, age int) string {
	birthday := fmt.Sprintf("Happy birthday %s! You are now %d years old!", name, age)
	return birthday
}

// AssignTable assigns a table to each guest.
func AssignTable(name string, table int, neighbor, direction string, distance float64) string {
	firstLine := Welcome(name)

	t := strconv.Itoa(table)
	switch {
	case table > 9 && table < 100:
		t = "0" + t
	case table < 9 && table >= 0:
		t = "00" + t
	}

	secondLine := fmt.Sprintf("You have been assigned to table %s. Your table is %s, exactly %.1f meters from here.\n", t, direction, distance)
	thirdLine := fmt.Sprintf("You will be sitting next to %s.", neighbor)
	return firstLine + "\n" + secondLine + thirdLine
}
