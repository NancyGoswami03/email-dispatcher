package producer

import (
	"encoding/csv"
	"fmt"
	"os"
)

func LoadRecepient(filePath string) error {
	data, err := os.Open(filePath)
	if err != nil {
		return err
	}

	records, err := csv.NewReader(data).ReadAll()
	if err != nil {
		return err
	}

	for _, record := range records[1:] {
		fmt.Println(record)
	}
	return nil
}
