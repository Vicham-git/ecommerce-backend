package services

import (
    "context"
    "encoding/json"
    "log"
    "time"

    "ecommerce-backend/cmd/models"
    "ecommerce-backend/pkg/kafka"
)

var Orders = map[string]models.Order{}

func CreateOrder(order models.Order) {
    order.Status = "Created"
    Orders[order.ID] = order

    // Publish Kafka event
    payload, _ := json.Marshal(order)
    writer := kafka.NewWriter("OrderPlaced")
    defer writer.Close()

    err := writer.WriteMessages(context.Background(),
        kafka.Message{
            Key:   []byte(order.ID),
            Value: payload,
        },
    )
    if err != nil {
        log.Println("Failed to publish order event:", err)
    } else {
        log.Printf("OrderPlaced event published for order %s at %v", order.ID, time.Now())
    }
}
