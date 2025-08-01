package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

// Message represents a message to be published
type Message struct {
	Topic   string `json:"topic"`
	Content string `json:"message"`
}

// BrokerResponse represents the response from the broker
type BrokerResponse struct {
	Status string `json:"status"`
	Topic  string `json:"topic"`
}

// Producer handles message publishing
type Producer struct {
	brokerURL string
	client    *http.Client
}

// NewProducer creates a new producer instance
func NewProducer(brokerURL string) *Producer {
	return &Producer{
		brokerURL: brokerURL,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// PublishMessage sends a message to the broker
func (p *Producer) PublishMessage(topic, content string) error {
	message := Message{
		Topic:   topic,
		Content: content,
	}

	jsonData, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %v", err)
	}

	resp, err := p.client.Post(p.brokerURL+"/publish", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to send message: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("broker returned status %d", resp.StatusCode)
	}

	var response BrokerResponse
	decoder := json.NewDecoder(resp.Body)
	if err := decoder.Decode(&response); err != nil {
		return fmt.Errorf("failed to decode response: %v", err)
	}

	log.Printf("Message published successfully to topic '%s'", response.Topic)
	return nil
}

func main() {
	// Default broker URL
	brokerURL := "http://localhost:8081"
	if url := os.Getenv("BROKER_URL"); url != "" {
		brokerURL = url
	}

	producer := NewProducer(brokerURL)

	// Check if command line arguments are provided
	if len(os.Args) >= 3 {
		topic := os.Args[1]
		message := os.Args[2]

		log.Printf("Publishing message to topic '%s': %s", topic, message)
		if err := producer.PublishMessage(topic, message); err != nil {
			log.Printf("Error publishing message: %v", err)
			os.Exit(1)
		}
		return
	}

	// Interactive mode
	fmt.Println("Message Producer")
	fmt.Printf("Connected to broker: %s\n", brokerURL)
	fmt.Println("Usage: go run producer/main.go <topic> <message>")
	fmt.Println("Or set BROKER_URL environment variable to change broker address")
	fmt.Println()

	// Demonstrate with some example messages
	examples := []struct {
		topic   string
		message string
	}{
		{"news", "Breaking: Go 1.22 released!"},
		{"alerts", "System maintenance scheduled"},
		{"news", "New features in latest update"},
		{"logs", "Application started successfully"},
	}

	fmt.Println("Publishing example messages...")
	for i, example := range examples {
		fmt.Printf("Publishing message %d/%d...\n", i+1, len(examples))
		if err := producer.PublishMessage(example.topic, example.message); err != nil {
			log.Printf("Error publishing message: %v", err)
		}
		time.Sleep(1 * time.Second) // Delay between messages
	}

	fmt.Println("\nExample messages published!")
	fmt.Println("You can now run the consumer to see these messages.")
}
