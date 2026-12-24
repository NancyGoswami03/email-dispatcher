package main

import "github.com/NancyGoswami03/email-dispatcher/producer"

type Recepient struct {
	Name  string
	Email string
}

func main() {
	producer.LoadRecepient("./emails.csv")
}
