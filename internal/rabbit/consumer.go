package rabbit

import (
	"log"

	"github.com/streadway/amqp"
)

func StartEmailConsumer(ch *amqp.Channel) error {
	msgs, err := ch.Consume(
		"user.email.queue",
		"",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	go func() {
		for msg := range msgs {
			log.Println("📧 Enviar e-mail:", string(msg.Body))
			ch.Ack(msg.DeliveryTag, false)
		}
	}()

	return nil
}
