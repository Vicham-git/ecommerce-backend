package cmd

import (
    "log"
    "net/http"

    "github.com/gin-gonic/gin"
    "github.com/Vicham-git/ecommerce-backend/router"
    "github.com/Vicham-git/ecommerce-backend/services"
    "github.com/Vicham-git/ecommerce-backend/pkg"
    "github.com/Vicham-git/ecommerce-backend/events"
)

func main() {
    // Start Kafka consumers
    services.InitPaymentConsumer()
    services.InitNotificationConsumer()

    r := gin.Default()
    router.RegisterRoutes(r)

    log.Println("Starting E-Commerce Backend on :8080")
    if err := http.ListenAndServe(":8080", r); err != nil {
        log.Fatal(err)
    }
}
