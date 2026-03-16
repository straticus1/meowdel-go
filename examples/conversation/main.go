package main

import (
	"fmt"
	"log"

	"github.com/afterdarksystems/meowdel-go/meowdel"
)

func main() {
	client, err := meowdel.NewClient(nil)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("=== Multi-turn Conversation ===\n")

	var history []meowdel.Message

	// Turn 1
	msg1 := "What is Docker?"
	fmt.Printf("You: %s\n", msg1)

	resp1, err := client.Chat(&meowdel.ChatRequest{
		Message:     msg1,
		Personality: "professor",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Meowdel: %s\n\n", resp1.Message)

	history = append(history, meowdel.Message{Role: "user", Content: msg1})
	history = append(history, meowdel.Message{Role: "assistant", Content: resp1.Message})

	// Turn 2 - with context
	msg2 := "Can you give me a simple example?"
	fmt.Printf("You: %s\n", msg2)

	resp2, err := client.Chat(&meowdel.ChatRequest{
		Message:             msg2,
		ConversationHistory: history,
		Personality:         "professor",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Meowdel: %s\n\n", resp2.Message)

	history = append(history, meowdel.Message{Role: "user", Content: msg2})
	history = append(history, meowdel.Message{Role: "assistant", Content: resp2.Message})

	// Turn 3
	msg3 := "What are the main benefits?"
	fmt.Printf("You: %s\n", msg3)

	resp3, err := client.Chat(&meowdel.ChatRequest{
		Message:             msg3,
		ConversationHistory: history,
		Personality:         "professor",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Meowdel: %s\n\n", resp3.Message)
}
