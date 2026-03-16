package main

import (
	"fmt"
	"log"

	"github.com/afterdarksystems/meowdel-go/meowdel"
)

func main() {
	// Initialize client (uses MEOWDEL_API_KEY env var)
	client, err := meowdel.NewClient(nil)
	if err != nil {
		log.Fatal(err)
	}

	// Simple chat
	fmt.Println("=== Simple Chat ===")
	resp, err := client.Chat(&meowdel.ChatRequest{
		Message: "What is a goroutine?",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Response: %s\n\n", resp.Message)

	// Chat with professor personality
	fmt.Println("=== With Professor Personality ===")
	resp, err = client.Chat(&meowdel.ChatRequest{
		Message:     "Explain channels in Go",
		Personality: "professor",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Response: %s\n\n", resp.Message)

	// Chat with Brain context
	fmt.Println("=== With Brain Context ===")
	resp, err = client.Chat(&meowdel.ChatRequest{
		Message:         "What projects have I worked on?",
		UseBrainContext: true,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Response: %s\n\n", resp.Message)
}
