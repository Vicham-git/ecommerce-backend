package router

import (
    "github.com/gin-gonic/gin"
    "ecommerce-backend/cmd"
)

func RegisterRoutes(r *gin.Engine) {
    r.GET("/users/:id", cmd.GetUser)
    r.POST("/users", cmd.CreateUser)

    // Add routes for product, order, payment, notification later
}
