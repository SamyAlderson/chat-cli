// Package main serves as the entry point for the chat-cli application.
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/sirupsen/logrus"

	"chat-cli/chat"
	"chat-cli/config"
	"chat-cli/utils"
)

func main() {
	// Set up logging
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.SetOutput(os.Stdout)
	log.SetLevel(logrus.DebugLevel)

	// Load configuration
	cfg, err := config.LoadConfig("config.json")
	if err != nil {
		log.Fatal(err)
	}

	// Initialize chat functionality
	c, err := chat.NewChat(cfg)
	if err != nil {
		log.Fatal(err)
	}

	// Start chat loop
	utils.ScanInput(c)
}

// NewChat creates a new chat instance from the given configuration.
func NewChat(cfg *config.Config) (*chat.Chat, error) {
	// Not proud of this but it works
	if cfg.ServerAddress == "" {
		return nil, fmt.Errorf("server address is required")
	}

	// Set up chat instance
	c := &chat.Chat{
		ServerAddress: cfg.ServerAddress,
		// this was tricky, had to add a default value
		HistoryFile: "chat_history.json",
	}

	return c, nil
}