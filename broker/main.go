package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"
)

// Message represents a message in the broker
type Message struct {
	Topic     string    `json:"topic"`
	Content   string    `json:"message"`
	Timestamp time.Time `json:"timestamp"`
}

// Broker represents the message broker
type Broker struct {
	topics map[string][]Message
	mutex  sync.RWMutex
}

// NewBroker creates a new broker instance
func NewBroker() *Broker {
	return &Broker{
		topics: make(map[string][]Message),
	}
}

// PublishMessage adds a message to a topic
func (b *Broker) PublishMessage(topic, content string) {
	b.mutex.Lock()
	defer b.mutex.Unlock()

	message := Message{
		Topic:     topic,
		Content:   content,
		Timestamp: time.Now(),
	}

	b.topics[topic] = append(b.topics[topic], message)
	log.Printf("Published message to topic '%s': %s", topic, content)
}

// ConsumeMessages returns all messages from a topic and clears them
func (b *Broker) ConsumeMessages(topic string) []Message {
	b.mutex.Lock()
	defer b.mutex.Unlock()

	messages := b.topics[topic]
	b.topics[topic] = []Message{} // Clear messages after consumption
	return messages
}

// GetTopics returns all available topics
func (b *Broker) GetTopics() []string {
	b.mutex.RLock()
	defer b.mutex.RUnlock()

	topics := make([]string, 0, len(b.topics))
	for topic := range b.topics {
		topics = append(topics, topic)
	}
	return topics
}

// Global broker instance
var broker = NewBroker()

// HTTP Handlers

func publishHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var message Message
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&message); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if message.Topic == "" || message.Content == "" {
		http.Error(w, "Topic and message are required", http.StatusBadRequest)
		return
	}

	broker.PublishMessage(message.Topic, message.Content)

	w.Header().Set("Content-Type", "application/json")
	response := map[string]string{
		"status": "published",
		"topic":  message.Topic,
	}
	json.NewEncoder(w).Encode(response)
}

func consumeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	topic := r.URL.Query().Get("topic")
	if topic == "" {
		http.Error(w, "Topic parameter is required", http.StatusBadRequest)
		return
	}

	messages := broker.ConsumeMessages(topic)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"topic":    topic,
		"messages": messages,
		"count":    len(messages),
	})
}

func topicsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	topics := broker.GetTopics()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"topics": topics,
		"count":  len(topics),
	})
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "healthy",
		"time":   time.Now().Format(time.RFC3339),
	})
}

func main() {
	// Setup routes
	http.HandleFunc("/publish", publishHandler)
	http.HandleFunc("/consume", consumeHandler)
	http.HandleFunc("/topics", topicsHandler)
	http.HandleFunc("/health", healthHandler)

	port := ":8081"
	log.Printf("Message broker starting on port %s", port)
	log.Println("Available endpoints:")
	log.Println("  POST /publish     - Publish a message")
	log.Println("  GET  /consume     - Consume messages (requires ?topic=name)")
	log.Println("  GET  /topics      - List all topics")
	log.Println("  GET  /health      - Health check")

	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
