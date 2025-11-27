# WebSocket Echo Server Lab Exercise

## Objective
Extend the existing echo server to handle different message types and add new functionality.

---

## Setup
1. Make sure the server runs: `go run cmd/web/main.go`
2. Open `http://localhost:4000` in your browser
3. Click "Connect" to establish a WebSocket connection
4. Test the echo functionality with "Start Sending"

---

## Part 1: Uppercase Echo (15 minutes)

**Goal**: When a message starts with `"UPPER:"`, echo back the rest of the message in uppercase.

**Example**:
- Client sends: `"UPPER:hello world"`
- Server echoes: `"HELLO WORLD"`

**Instructions**:

Open `internal/ws/handler.go` and find the echo section (around line 94):

```go
// Echo back text messages
if msgType == websocket.TextMessage {
    _ = conn.SetWriteDeadline(time.Now().Add(writeWait))
    
    // TODO 1: Check if the message starts with "UPPER:"
    // HINT: Use strings.HasPrefix(string(payload), "UPPER:")
    // HINT: Extract the rest with strings.TrimPrefix(...)
    // HINT: Convert to uppercase with strings.ToUpper(...)
    
    if err := conn.WriteMessage(websocket.TextMessage, payload); err != nil {
        log.Printf("write error: %v", err)
        break
    }
}
```

**Testing**:
1. Modify the HTML to add a new button that sends `"UPPER:your text here"`
2. Verify the server responds with uppercase text

---

## Part 2: Reverse Echo (20 minutes)

**Goal**: When a message starts with `"REVERSE:"`, echo back the rest of the message reversed.

**Example**:
- Client sends: `"REVERSE:hello"`
- Server echoes: `"olleh"`

**Instructions**:

```go
// TODO 2: Add a function to reverse a string
// HINT: Convert string to []rune to handle Unicode properly
// HINT: Iterate from end to start
// HINT: Example skeleton:
//
// func reverseString(s string) string {
//     runes := []rune(s)
//     // TODO: swap elements from both ends moving toward middle
//     return string(runes)
// }

// TODO 3: In the echo section, check for "REVERSE:" prefix
// HINT: Similar pattern to TODO 1
// HINT: Call your reverseString function on the extracted text
```

**Testing**:
1. Add another button in the HTML to send `"REVERSE:test message"`
2. Verify the response is reversed

---

## Part 3: Broadcast Counter (30 minutes)

**Goal**: Keep track of total messages received and broadcast the count with each echo.

**Example**:
- Client sends: `"hello"`
- Server echoes: `"[Msg #5] hello"`

**Instructions**:

At the top of `handler.go`, add a package-level counter:

```go
import (
    "log"
    "net/http"
    "strings"
    "sync/atomic"  // TODO 4: Add this import
    "time"

    "github.com/gorilla/websocket"
)

// TODO 5: Declare a message counter
// HINT: Use var messageCounter uint64
// HINT: Must be thread-safe since multiple connections access it
```

In the echo section:

```go
// Echo back text messages
if msgType == websocket.TextMessage {
    // TODO 6: Increment the counter atomically
    // HINT: Use atomic.AddUint64(&messageCounter, 1)
    
    // TODO 7: Format the response with the counter
    // HINT: Use fmt.Sprintf("[Msg #%d] %s", count, payload)
    // HINT: Don't forget to import "fmt"
    
    _ = conn.SetWriteDeadline(time.Now().Add(writeWait))
    if err := conn.WriteMessage(websocket.TextMessage, payload); err != nil {
        log.Printf("write error: %v", err)
        break
    }
}
```

**Testing**:
1. Connect and send multiple messages
2. Verify each response includes an incrementing counter
3. Open a second browser tab and verify the counter continues across connections

---

## Part 4: JSON Command Processing (Advanced - 45 minutes)

**Goal**: Accept JSON commands and respond with JSON results.

**Example**:
- Client sends: `{"command": "add", "a": 5, "b": 3}`
- Server echoes: `{"result": 8, "command": "add"}`

**Instructions**:

Add structures at the top of `handler.go`:

```go
// TODO 8: Define request and response structures
// HINT: 
// type CommandRequest struct {
//     Command string  `json:"command"`
//     A       float64 `json:"a"`
//     B       float64 `json:"b"`
// }
//
// type CommandResponse struct {
//     Result  float64 `json:"result"`
//     Command string  `json:"command"`
//     Error   string  `json:"error,omitempty"`
// }

// TODO 9: Add "encoding/json" to imports
```

Add a command processor function:

```go
// TODO 10: Implement processCommand function
// HINT: func processCommand(payload []byte) ([]byte, error) {
//     var req CommandRequest
//     // Unmarshal JSON
//     // Switch on req.Command for "add", "subtract", "multiply", "divide"
//     // Create CommandResponse with result
//     // Marshal back to JSON
//     // Return JSON bytes
// }
```

In the echo section:

```go
if msgType == websocket.TextMessage {
    _ = conn.SetWriteDeadline(time.Now().Add(writeWait))
    
    // TODO 11: Check if payload is JSON (starts with '{')
    // HINT: if len(payload) > 0 && payload[0] == '{' {
    //     response, err := processCommand(payload)
    //     if err != nil { /* handle error */ }
    //     // Write response instead of payload
    // }
    
    if err := conn.WriteMessage(websocket.TextMessage, payload); err != nil {
        log.Printf("write error: %v", err)
        break
    }
}
```

**Testing**:
1. Add a button in HTML that sends JSON: 
   ```javascript
   socket.send(JSON.stringify({command: "add", a: 10, b: 5}));
   ```
2. Parse and display the JSON response in the browser
3. Test all four operations: add, subtract, multiply, divide
4. Test error handling with invalid JSON or unknown commands

---

## Bonus Challenges

### Challenge 1: Rate Limiting
Add a rate limiter that allows maximum 10 messages per minute per connection.

**HINT**: Use a slice to store timestamps of recent messages, remove old ones before checking count.

### Challenge 2: Command History
Keep track of the last 5 commands per connection and add a `"HISTORY"` command to retrieve them.

**HINT**: Use a circular buffer or slice with a maximum length.

### Challenge 3: Multi-Client Broadcast
When any client sends `"BROADCAST:message"`, send that message to all connected clients.

**HINT**: Keep a map of all active connections with a mutex for thread safety.

---

## Submission Checklist

- [ ] Part 1: Uppercase echo works
- [ ] Part 2: Reverse echo works
- [ ] Part 3: Message counter increments correctly across connections
- [ ] Part 4: JSON calculator handles all four operations
- [ ] Code is properly formatted (`go fmt`)
- [ ] Server logs show all operations
- [ ] No race conditions (test with `go run -race`)

---

## Questions to Consider

1. Why do we need `atomic.AddUint64` instead of regular `++`?
2. What happens if two clients send messages at exactly the same time?
3. How would you handle binary messages instead of text?
4. What security concerns exist with accepting arbitrary JSON commands?

---

## Grading Rubric

| Component | Points | Criteria |
|-----------|--------|----------|
| Part 1: Uppercase Echo | 20 | Correctly identifies and transforms UPPER: prefix messages |
| Part 2: Reverse Echo | 20 | Correctly reverses strings, handles Unicode |
| Part 3: Message Counter | 25 | Thread-safe counter, correct formatting, persists across connections |
| Part 4: JSON Commands | 30 | All operations work, proper error handling, valid JSON responses |
| Code Quality | 5 | Proper formatting, clear variable names, comments |
| **Total** | **100** | |

**Bonus**: +10 points each for completed bonus challenges (max +30)

---

## Common Pitfalls to Avoid

1. **Forgetting to convert []byte to string**: `string(payload)` is needed before using string functions
2. **Not handling edge cases**: What if someone sends just `"UPPER:"` with no text?
3. **Race conditions**: Always use atomic operations for shared counters
4. **JSON errors**: Always check errors when unmarshaling JSON
5. **Memory leaks**: Make sure to close connections properly in broadcast scenarios

---

## Resources

- [Gorilla WebSocket Documentation](https://pkg.go.dev/github.com/gorilla/websocket)
- [Go strings package](https://pkg.go.dev/strings)
- [Go sync/atomic package](https://pkg.go.dev/sync/atomic)
- [Go encoding/json package](https://pkg.go.dev/encoding/json)

---

## Need Help?

If you get stuck:
1. Check the server logs for error messages
2. Use `log.Printf()` to debug values
3. Test each part independently before moving to the next
4. Review the HINTS carefully - they contain the key functions you'll need

Good luck! 🚀