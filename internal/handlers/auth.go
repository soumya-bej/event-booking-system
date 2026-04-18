package handlers

import (
	"event-booking/internal/models"
	"event-booking/pkg/db"
	"event-booking/pkg/middleware"


	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func Register(c *gin.Context) {
	var user models.User

	c.BindJSON(&user)

	hash, _ := bcrypt.GenerateFromPassword([]byte(user.Password), 10)
	user.Password = string(hash)
	user.Role = "user"

	db.DB.Create(&user)

	c.JSON(200, gin.H{"message": "registered"})
}

func Login(c *gin.Context) {
	var input models.User
	c.BindJSON(&input)

	var user models.User
	db.DB.Where("email = ?", input.Email).First(&user)

	if user.ID == 0 {
		c.JSON(401, gin.H{"error": "User not found"})
		return
	}

	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)) != nil {
		c.JSON(401, gin.H{"error": "Wrong password"})
		return
	}

	token, _ := middleware.GenerateToken(user.ID)

	c.JSON(200, gin.H{"token": token})
}