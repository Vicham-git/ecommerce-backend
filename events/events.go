package events

type Event struct {
    Name      string      `json:"name"`
    Payload   interface{} `json:"payload"`
    Timestamp int64       `json:"timestamp"`
}
