package rabbit

import "github.com/streadway/amqp"

func Connect(url string) (*amqp.Connection, error) {
	return amqp.Dial(url)
}
