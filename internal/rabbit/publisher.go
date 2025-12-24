package rabbit

import (
	"encoding/json"

	"github.com/lucasdemetrius/user-api/internal/entity"

	"github.com/streadway/amqp"
)

type Publisher struct {
	ch *amqp.Channel
}

func NewPublisher(ch *amqp.Channel) *Publisher {
	return &Publisher{ch}
}

func (p *Publisher) PublishUserCreated(user *entity.User) {
	body, _ := json.Marshal(user)

	p.ch.Publish(
		"user.exchange",
		"user.created",
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
}
