package rabbit

import "github.com/streadway/amqp"

func DeclareEmailQueue(ch *amqp.Channel) error {
	q, err := ch.QueueDeclare(
		"user.email.queue",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	return ch.QueueBind(
		q.Name,
		"user.created",
		"user.exchange",
		false,
		nil,
	)
}
