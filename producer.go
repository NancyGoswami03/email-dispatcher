package main

import (
	"encoding/csv"
	// "fmt"
	"os"
)
type Recipient struct {
	Name string
	Email string
}

func LoadRecipient(filePath string, ch chan Recipient) (error) {
	data, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer data.Close() // close the file after the function is done

	records, err := csv.NewReader(data).ReadAll()
	if err != nil {
		return err
	}

	for _, record := range records[1:] {
		// send to consumers	
		ch <- Recipient{
			Name: record[0],
			Email: record[1],
		}
	}

	return nil
}
