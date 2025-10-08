package services

import (
    "context"
    "encoding/json"
    "log"
    "time"

    "ecommerce-backend/cmd/models"
    "ecommerce-backend/pkg/kafka"
)

var Payments = map[string]models.Payment{}

func InitPaymentConsumer() {
    go kafka.Consume("OrderPlaced", "payment-service", func(msg []byte) {
        var order models.Order
        if err := json.Unmarshal(msg, &order); err != nil {
            log.Println("Error parsing order:", err)
            return
        }
        // Simulate payment
        payment := models.Payment{
            ID:      "pay-" + order.ID,
            OrderID: order.ID,
            Amount:  100, // dummy amount
            Status:  "Processed",
        }
        Payments[payment.ID] = payment

        payload, _ := json.Marshal(payment)
        writer := kafka.NewWriter("PaymentProcessed")
        defer writer.Close()
        if err := writer.WriteMessages(context.Background(), kafka.Message{
            Key:   []byte(payment.ID),
            Value: payload,
        }); err != nil {
            log.Println("Failed to publish payment event:", err)
        } else {
            log.Printf("PaymentProcessed event published for order %s", order.ID)
        }
    })
}
