package greetings

import (
	"errors"
	"fmt"
	"math/rand"
)

func Greet(name string) (string, error) { // a  function whose name starts with uppercase can be called in another package
	if name == "" { //name is type string & if empty
		return "", errors.New("empty name")
	}
	message := fmt.Sprintf(randomFloat(), name)
	return message, nil // nil means no error
}

func randomFloat() string { // this function is only accessbile within it's own package
	//  a slice
	// returns a randm string
	formats := []string{
		"%v  Flex off! Flex Off ",
		"%v  I am the Storm that approaches ",
		"%v  Jackpot! ",
	}
	// the above is a slice: mutable as it does not have a predefined value

	return formats[rand.Intn(len(formats))]
}

func Greets(names []string) (map[string]string, error) { //uppercase function can be called in another package
	// map to associate names with messages
	messages := make(map[string]string)
	// loop thru the recieved names:[]string
	// then call Greet() for each name to get message
	for _, name := range names {
		message, err := Greet(name)
		if err != nil { // err is equal to nil when we have message and is nill whne no name is given ,
			return nil, err
		}
		messages[name] = message
	}
	return messages, nil
}
