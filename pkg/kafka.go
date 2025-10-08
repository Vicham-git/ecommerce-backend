package kafka
git init
import (
    "context"
    "log"
    "os"
    "os/signal"
    "syscall"

    "github.com/segmentio/kafka-go"
)

var (
    KafkaBroker = "localhost:9092"
)

func NewWriter(topic string) *kafka.Writer {
    return &kafka.Writer{
        Addr:     kafka.TCP(KafkaBroker),
        Topic:    topic,
        Balancer: &kafka.LeastBytes{},
    }
}

func NewReader(topic, groupID string) *kafka.Reader {
    return kafka.NewReader(kafka.ReaderConfig{
        Brokers: []string{KafkaBroker},
        Topic:   topic,
        GroupID: groupID,
    })
}

func Consume(topic, groupID string, handleMessage func([]byte)) {
    reader := NewReader(topic, groupID)
    defer reader.Close()

    ctx := context.Background()
    sigs := make(chan os.Signal, 1)
    signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)

    log.Printf("Kafka consumer listening on topic %s", topic)

    for {
        m, err := reader.ReadMessage(ctx)
        if err != nil {
            log.Println("Error reading message:", err)
            continue
        }
        handleMessage(m.Value)
    }

    <-sigs
    log.Println("Kafka consumer shutting down")
}
