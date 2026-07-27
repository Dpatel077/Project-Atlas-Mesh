package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Job struct {
	ID       int    `json:"id"`
	Prompt   string `json:"prompt"`
	Priority string `json:"priority"`
}

func failOnError(err error, msg string) {
	if err != nil {
		log.Panicf("%s: %s", msg, err)
	}
}

func main() {
	// 1. Connect to our RabbitMQ Docker container
	conn, err := amqp.Dial("amqp://guest:guest@localhost:5672/")
	failOnError(err, "Failed to connect to RabbitMQ")
	defer conn.Close()

	ch, err := conn.Channel()
	failOnError(err, "Failed to open a channel")
	defer ch.Close()

	// 2. Declare our Queue (it will be created if it doesn't exist)
	q, err := ch.QueueDeclare("task_queue", true, false, false, false, nil)
	failOnError(err, "Failed to declare a queue")

	jobs := []Job{
		{ID: 101, Prompt: "Analyze Tokyo AI market", Priority: "High"},
		{ID: 102, Prompt: "Filter data for insights", Priority: "Low"},
		{ID: 103, Prompt: "Write summary report", Priority: "High"},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 3. Publish the jobs to the Queue
	for _, job := range jobs {
		body, _ := json.Marshal(job)
		err = ch.PublishWithContext(ctx,
			"",     // exchange
			q.Name, // routing key (queue name)
			false,  // mandatory
			false,  // immediate
			amqp.Publishing{
				ContentType: "application/json",
				Body:        body,
			})
		fmt.Printf("Go Orchestrator: Dropped Task %d into the queue.\n", job.ID)
	}
}
