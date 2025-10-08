package services

import (
    "encoding/json"
    "log"

    "ecommerce-backend/cmd/models"
    "ecommerce-backend/pkg/kafka"
)

func InitNotificationConsumer() {
    go kafka.Consume("PaymentProcessed", "notification-service", func(msg []byte) {
        var payment models.Payment
        if err := json.Unmarshal(msg, &payment); err != nil {
            log.Println("Error parsing payment:", err)
            return
        }
        SendNotification("Payment completed for order: " + payment.OrderID)
    })
}
