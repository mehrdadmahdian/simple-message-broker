package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

// Message represents a message from the broker
type Message struct {
	Topic     string    `json:"topic"`
	Content   string    `json:"message"`
	Timestamp time.Time `json:"timestamp"`
}

// ConsumeResponse represents the response from the broker when consuming
type ConsumeResponse struct {
	Topic    string    `json:"topic"`
	Messages []Message `json:"messages"`
	Count    int       `json:"count"`
}

// Consumer handles message consumption
type Consumer struct {
	brokerURL string
	client    *http.Client
}

// NewConsumer creates a new consumer instance
func NewConsumer(brokerURL string) *Consumer {
	return &Consumer{
		brokerURL: brokerURL,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// ConsumeMessages retrieves messages from a topic
func (c *Consumer) ConsumeMessages(topic string) ([]Message, error) {
	url := fmt.Sprintf("%s/consume?topic=%s", c.brokerURL, topic)

	resp, err := c.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to consume messages: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("broker returned status %d", resp.StatusCode)
	}

	var response ConsumeResponse
	decoder := json.NewDecoder(resp.Body)
	if err := decoder.Decode(&response); err != nil {
		return nil, fmt.Errorf("failed to decode response: %v", err)
	}

	return response.Messages, nil
}

// GetTopics retrieves all available topics from the broker
func (c *Consumer) GetTopics() ([]string, error) {
	url := fmt.Sprintf("%s/topics", c.brokerURL)

	resp, err := c.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get topics: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("broker returned status %d", resp.StatusCode)
	}

	var response struct {
		Topics []string `json:"topics"`
		Count  int      `json:"count"`
	}

	decoder := json.NewDecoder(resp.Body)
	if err := decoder.Decode(&response); err != nil {
		return nil, fmt.Errorf("failed to decode topics response: %v", err)
	}

	return response.Topics, nil
}

// ProcessMessage simulates message processing
func (c *Consumer) ProcessMessage(message Message) {
	fmt.Printf("📨 [%s] %s\n", message.Topic, message.Content)
	fmt.Printf("   ⏰ Received at: %s\n", message.Timestamp.Format("15:04:05"))
	fmt.Println()
}

func main() {
	// Default broker URL
	brokerURL := "http://localhost:8081"
	if url := os.Getenv("BROKER_URL"); url != "" {
		brokerURL = url
	}

	consumer := NewConsumer(brokerURL)

	// Check if a specific topic is provided
	if len(os.Args) >= 2 {
		topic := os.Args[1]
		fmt.Printf("Consuming messages from topic: %s\n", topic)
		fmt.Printf("Connected to broker: %s\n", brokerURL)
		fmt.Println("Press Ctrl+C to stop")
		fmt.Println()

		// Continuous polling for the specified topic
		for {
			messages, err := consumer.ConsumeMessages(topic)
			if err != nil {
				log.Printf("Error consuming messages: %v", err)
				time.Sleep(5 * time.Second)
				continue
			}

			if len(messages) > 0 {
				fmt.Printf("📦 Received %d message(s) from topic '%s':\n", len(messages), topic)
				for _, message := range messages {
					consumer.ProcessMessage(message)
				}
			}

			time.Sleep(2 * time.Second) // Poll every 2 seconds
		}
	}

	// Interactive mode - consume from all available topics
	fmt.Println("Message Consumer")
	fmt.Printf("Connected to broker: %s\n", brokerURL)
	fmt.Println("Usage: go run consumer/main.go <topic>")
	fmt.Println("Or run without arguments to consume from all topics")
	fmt.Println("Set BROKER_URL environment variable to change broker address")
	fmt.Println()

	fmt.Println("Starting consumer for all topics...")
	fmt.Println("Press Ctrl+C to stop")
	fmt.Println()

	// Continuous polling for all topics
	for {
		// Get available topics
		topics, err := consumer.GetTopics()
		if err != nil {
			log.Printf("Error getting topics: %v", err)
			time.Sleep(5 * time.Second)
			continue
		}

		// Consume from each topic
		totalMessages := 0
		for _, topic := range topics {
			messages, err := consumer.ConsumeMessages(topic)
			if err != nil {
				log.Printf("Error consuming from topic '%s': %v", topic, err)
				continue
			}

			if len(messages) > 0 {
				totalMessages += len(messages)
				fmt.Printf("📦 Received %d message(s) from topic '%s':\n", len(messages), topic)
				for _, message := range messages {
					consumer.ProcessMessage(message)
				}
			}
		}

		if totalMessages == 0 && len(topics) > 0 {
			fmt.Printf("⏳ No new messages. Monitoring %d topic(s)...\n", len(topics))
		} else if len(topics) == 0 {
			fmt.Println("📭 No topics available yet...")
		}

		time.Sleep(3 * time.Second) // Poll every 3 seconds
	}
}
