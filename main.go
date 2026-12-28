package main

import (
	"log"
)

func main() {
	// channel to send recipients
	recipientChannel := make(chan Recipient)

	// load recipients from the csv file
	err := LoadRecipient("./emails.csv", recipientChannel)
	if err != nil {
		log.Fatalf("Failed to load recipients: %v", err)
	}

	// close the channel after the recipients are loaded
	close(recipientChannel)

	// consume recipients from the channel
}
