package rabbit

import "github.com/streadway/amqp"

func DeclareUserExchange(ch *amqp.Channel) error {
	return ch.ExchangeDeclare(
		"user.exchange",
		"topic",
		true,
		false,
		false,
		false,
		nil,
	)
}
