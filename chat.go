package chat

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"github.com/sirupsen/logrus"
)

// Chat represents a simple chat application
type Chat struct {
	history   map[string][]string
	filename  string
	mu        sync.Mutex
	logger    *logrus.Logger
	historyFP string
}

// NewChat returns a new instance of the chat application
func NewChat(filename string) (*Chat, error) {
	// Set up logging
	logger := logrus.New()
	logger.SetLevel(logrus.DebugLevel)
	return &Chat{
		history:   make(map[string][]string),
		filename:  filename,
		logger:    logger,
		historyFP: filename,
	}, nil
}

// AddMessage adds a new message to the chat history
func (c *Chat) AddMessage(username, message string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Check if username is new
	if _, ok := c.history[username]; !ok {
		c.history[username] = make([]string, 0)
	}

	// Add message to history
	c.history[username] = append(c.history[username], message)

	// Save chat history to file
	if err := c.saveHistory(); err != nil {
		return err
	}
	return nil
}

// GetHistory returns the chat history for a given username
func (c *Chat) GetHistory(username string) ([]string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Check if username exists
	if history, ok := c.history[username]; ok {
		return history, nil
	}
	return nil, fmt.Errorf("username %s not found in chat history", username)
}

// saveHistory saves the chat history to the file
func (c *Chat) saveHistory() error {
	// Create directory if it doesn't exist
	if err := os.MkdirAll(filepath.Dir(c.historyFP), 0755); err != nil {
		return err
	}

	// Marshal chat history to JSON
	history := make(map[string][]string)
	for username, messages := range c.history {
		history[username] = messages
	}
	data, err := json.MarshalIndent(history, "", "  ")
	if err != nil {
		return err
	}

	// Save to file
	if err := os.WriteFile(c.historyFP, data, 0644); err != nil {
		return err
	}
	return nil
}

// loadHistory loads the chat history from the file
func (c *Chat) loadHistory() error {
	// Check if file exists
	if _, err := os.Stat(c.historyFP); os.IsNotExist(err) {
		return nil
	}

	// Load chat history from file
	data, err := os.ReadFile(c.historyFP)
	if err != nil {
		return err
	}

	// Unmarshal chat history from JSON
	var history map[string][]string
	if err := json.Unmarshal(data, &history); err != nil {
		return err
	}

	// Update chat history
	c.mu.Lock()
	defer c.mu.Unlock()
	for username, messages := range history {
		c.history[username] = messages
	}

	return nil
}

// Run runs the chat application
func (c *Chat) Run() error {
	// Load chat history
	if err := c.loadHistory(); err != nil {
		return err
	}

	// Start chat loop
	for {
		// Read username and message from stdin
		var username, message string
		fmt.Print("Username: ")
		fmt.Scanln(&username)
		fmt.Print("Message: ")
		fmt.Scanln(&message)

		// Add message to chat history
		if err := c.AddMessage(username, message); err != nil {
			c.logger.Error(err)
		}

		// Get history for username
		history, err := c.GetHistory(username)
		if err != nil {
			c.logger.Error(err)
		} else {
			// Print chat history for username
			sort.Strings(history)
			for _, msg := range history {
				fmt.Printf("%s: %s\n", username, msg)
			}
		}
	}
}

func main() {
	// Create a new chat instance
	c, err := NewChat("chat.json")
	if err != nil {
		log.Fatal(err)
	}

	// Run the chat application
	if err := c.Run(); err != nil {
		log.Fatal(err)
	}
}