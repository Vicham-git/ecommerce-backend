package cmd

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "ecommerce-backend/cmd/models"
)

var users = make(map[string]models.User)

func GetUser(c *gin.Context) {
    id := c.Param("id")
    if user, ok := users[id]; ok {
        c.JSON(http.StatusOK, user)
        return
    }
    c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
}

func CreateUser(c *gin.Context) {
    var user models.User
    if err := c.ShouldBindJSON(&user); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    users[user.ID] = user
    c.JSON(http.StatusOK, user)
}
