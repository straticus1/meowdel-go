# Meowdel Go SDK

Official Go client for the Meowdel AI API.

## Installation

```bash
go get github.com/afterdarksystems/meowdel-go
```

## Quick Start

```go
package main

import (
    "fmt"
    "log"

    "github.com/afterdarksystems/meowdel-go/meowdel"
)

func main() {
    // Initialize client
    client, err := meowdel.NewClient(&meowdel.Config{
        APIKey: "mdl_your_key_here",
    })
    if err != nil {
        log.Fatal(err)
    }

    // Simple chat
    resp, err := client.Chat(&meowdel.ChatRequest{
        Message: "How do I fix this Go error?",
    })
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println(resp.Message)
}
```

## Configuration

### API Key

Set your API key via environment variable:

```bash
export MEOWDEL_API_KEY="mdl_your_key_here"
```

Or pass it in the config:

```go
client, err := meowdel.NewClient(&meowdel.Config{
    APIKey: "mdl_your_key_here",
})
```

Get your API key from: https://meowdel.ai/profile

### Custom Configuration

```go
client, err := meowdel.NewClient(&meowdel.Config{
    APIKey:  "mdl_your_key_here",
    BaseURL: "https://api.meowdel.ai",
    Timeout: 60 * time.Second,
})
```

## Examples

### Basic Chat

```go
resp, err := client.Chat(&meowdel.ChatRequest{
    Message:         "Explain goroutines",
    Personality:     "professor",
    UseBrainContext: false,
})
if err != nil {
    log.Fatal(err)
}

fmt.Println(resp.Message)
fmt.Printf("Tokens used: %d\n", resp.TokensUsed)
```

### Chat with Conversation History

```go
history := []meowdel.Message{
    {Role: "user", Content: "What is Go?"},
    {Role: "assistant", Content: "Go is a programming language..."},
}

resp, err := client.Chat(&meowdel.ChatRequest{
    Message:             "Can you give an example?",
    ConversationHistory: history,
    Personality:         "professor",
})
```

### Combine Operations

```go
resp, err := client.Combine(&meowdel.CombineRequest{
    Query:                "What is concurrency?",
    Operations:           []string{"search", "explain", "code_example"},
    PrimaryPersonality:   "professor",
    SecondaryPersonality: "mittens",
})
if err != nil {
    log.Fatal(err)
}

fmt.Println(resp.Result)
```

### Using Brain Context

```go
resp, err := client.Chat(&meowdel.ChatRequest{
    Message:         "What projects have I worked on?",
    UseBrainContext: true,
    Personality:     "mittens",
})
```

### Health Check

```go
health, err := client.HealthCheck()
if err != nil {
    log.Fatal(err)
}

fmt.Printf("Status: %s\n", health.Status)
fmt.Printf("Uptime: %.2f seconds\n", health.Uptime)
```

## Available Personalities

- `mittens` - Playful and friendly (default)
- `luna` - Elegant and sophisticated
- `professor` - Scholarly and analytical
- `ninja` - Stealthy and mysterious
- `zoomies` - Hyper and energetic

## Error Handling

```go
resp, err := client.Chat(&meowdel.ChatRequest{
    Message: "Hello",
})

if err != nil {
    switch e := err.(type) {
    case *meowdel.AuthenticationError:
        fmt.Println("Invalid API key")
    case *meowdel.RateLimitError:
        fmt.Println("Rate limit exceeded")
    case *meowdel.APIError:
        fmt.Printf("API error: %s (HTTP %d)\n", e.Message, e.StatusCode)
    default:
        fmt.Printf("Error: %v\n", err)
    }
    return
}
```

## Testing

```bash
go test ./...
```

## License

MIT

## Support

- Documentation: https://docs.meowdel.ai
- Issues: https://github.com/afterdarksystems/meowdel-go/issues
- Email: support@meowdel.ai
