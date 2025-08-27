package rabbitMQ

import (
	"log"
	"os"

	"github.com/streadway/amqp"
)

func PublishUserCreated(username string) {
	rabbitURL := os.Getenv("RABBITMQ_URL")
	if rabbitURL == "" {
		log.Println("RABBITMQ_URL не установлена")
		return
	}

	log.Println("Отправка сообщения")

	conn, err := amqp.Dial(rabbitURL)
	if err != nil {
		log.Printf("❌ RabbitMQ connect error: %v", err)
		return
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Printf("❌ Channel error: %v", err)
		return
	}
	defer ch.Close()

	err = ch.Publish(
		"amq.topic",   // exchange (default)
		"user_events", // routing key / очередь
		false,         // mandatory
		false,         // immediate
		amqp.Publishing{
			ContentType: "application/json",
			Body:        []byte(`{"event":"user_created","username":"` + username + `"}`),
		},
	)
	if err != nil {
		log.Printf("❌ Ошибка публикации в RabbitMQ: %v", err)
		return
	}

	log.Printf("✅ Событие 'user_created' опубликовано: %s", username)
}

func PublishUserLogined(username string) {
	rabbitURL := os.Getenv("RABBITMQ_URL")
	if rabbitURL == "" {
		log.Println("RABBITMQ_URL не установлена")
		return
	}

	log.Println("Отправка сообщения")

	conn, err := amqp.Dial(rabbitURL)
	if err != nil {
		log.Printf("❌ RabbitMQ connect error: %v", err)
		return
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Printf("❌ Channel error: %v", err)
		return
	}
	defer ch.Close()

	err = ch.Publish(
		"amq.topic",   // exchange (default)
		"user_events", // routing key / очередь
		false,         // mandatory
		false,         // immediate
		amqp.Publishing{
			ContentType: "application/json",
			Body:        []byte(`{"event":"user_logined","username":"` + username + `"}`),
		},
	)
	if err != nil {
		log.Printf("❌ Ошибка публикации в RabbitMQ: %v", err)
		return
	}

	log.Printf("✅ Событие 'user_logined' опубликовано: %s", username)
}
