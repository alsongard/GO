package main

import (
	"fmt"
	"log"

	"example.com/greetings"
) // this is a standard library for workign with formatting text

func main() {
	// Set properties of the predefined Logger, including
	// the log entry prefix and a flag to disable printing
	// the time, source file, and line number.

	names := []string{"Trish", "Kyrie", "Nero", "Vergil", "Dante"}
	thewords, err := greetings.Greets(names)
	log.SetPrefix("greetings: ")
	log.SetFlags(0)
	message, err := greetings.Greet("Nero")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(message)

	fmt.Println(thewords)
}
