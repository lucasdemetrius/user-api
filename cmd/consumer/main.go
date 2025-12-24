package main

import (
	"log"

	"github.com/lucasdemetrius/user-api/internal/rabbit"
	"github.com/streadway/amqp"
)

func main() {

	conn, err := amqp.Dial("amqp://guest:guest@localhost:5672/")
	if err != nil {
		log.Fatal(err)
	}

	ch, err := conn.Channel()
	if err != nil {
		log.Fatal(err)
	}

	log.Println("📥 Consumer aguardando mensagens...")

	err = rabbit.StartEmailConsumer(ch)
	if err != nil {
		log.Fatal(err)
	}

	select {}
}
