package main

import (
	"log"

	"github.com/streadway/amqp"
)

func main() {
	conn, err := amqp.Dial("amqp://user:pass@localhost:5672/") //"amqp://user:pass@rabbitmq:5672/"
	if err != nil {
		log.Fatal(err, "Не удалось подключиться к RabbitMQ")
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatal("Ошибка канала")
	}
	defer ch.Close()

	q, err := ch.QueueDeclare("user_events", false, false, false, false, nil)
	if err != nil {
		log.Fatal("Ошибка очереди")
	}

	err = ch.QueueBind(q.Name, "user_events", "amq.topic", false, nil)
	if err != nil {
		log.Fatal("Ошибка привязки")
	}

	msgs, err := ch.Consume(q.Name, "", true, false, false, false, nil)
	if err != nil {
		log.Fatal("Ошибка потребления")
	}

	log.Println("Notification Service слушает события...")
	forever := make(chan bool)

	go func() {
		for msg := range msgs {
			log.Printf("🔔 Уведомление: %s", msg.Body)
		}
	}()

	<-forever
}
