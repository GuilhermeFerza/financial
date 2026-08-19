package controllers

import (
	"main/database"
	"main/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func CreateTransaction(c *gin.Context) {
	var newTransaction models.Transacao

	if err := c.ShouldBindJSON(&newTransaction); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON Data" + err.Error()})
		return
	}

	result := database.DB.Create(&newTransaction)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error when saving base" + result.Error.Error()})
		return
	}
	c.JSON(http.StatusCreated, newTransaction)
}

func GetTransaction(c *gin.Context) {
	var transactions []models.Transacao
	database.DB.Find(&transactions)
	c.JSON(http.StatusOK, transactions)
}
