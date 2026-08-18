package controllers

import (
	"main/database"
	"main/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func CreateUser(c *gin.Context) {
	var newUser models.Usuario

	if err := c.ShouldBindJSON(&newUser); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Data" + err.Error()})
		return
	}
	// 2. Salva o novo usuário no Supabase usando o GORM
	result := database.DB.Create(&newUser)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "saving Fault" + result.Error.Error()})
		return
	}
	c.JSON(http.StatusCreated, newUser)
}

func GetUsers(c *gin.Context) {
	var usuarios []models.Usuario
	database.DB.Find(&usuarios)
	c.JSON(http.StatusOK, usuarios)
}
