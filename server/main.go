package main

import (
	"main/controllers"
	"main/database"
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {

	database.InicializarBanco()

	r := gin.Default()
	r.Use(cors.Default())

	usersRoutes := r.Group("/users")
	{
		usersRoutes.POST("/", controllers.CreateUser)
		usersRoutes.GET("/", controllers.GetUsers)
	}

	transactionRoutes := r.Group("/transactions")
	{
		transactionRoutes.POST("/", controllers.CreateTransaction)
		transactionRoutes.GET("/", controllers.GetTransaction)
	}

	budgetRoutes := r.Group("budget")
	{
		budgetRoutes.POST("/personal", controllers.CalcPersonalBudget)
		budgetRoutes.POST("/mei", controllers.CalcMEIBudget)
	}

	taxesRoutes := r.Group("/taxes")
	{
		taxesRoutes.POST("/", agendarImposto)
		taxesRoutes.GET("/alerts", checarAlertasImpostos)
	}
	r.Run(":8080")

}

func criarTransacao(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"mensagem": "Transacao criada com sucesso"})
}

func agendarImposto(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"mensagem": "Alerta de imposto configurado"})
}

func buscarTransacao(c *gin.Context) {
}

func checarAlertasImpostos(c *gin.Context) {
}
