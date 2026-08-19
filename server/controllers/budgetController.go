package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Estrutura apenas para receber o valor do Front end
type BudgetRequisition struct {
	ExpectedIncome float64 `json:"rendaEsperada"`
}

func CalcPersonalBudget(c *gin.Context) {
	var requisition BudgetRequisition
	if err := c.ShouldBindJSON(&requisition); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "Invalid JSON Data" + err.Error()})
		return
	}

	essentialCeiling := requisition.ExpectedIncome * 0.50
	leisureCeiling := requisition.ExpectedIncome * 0.30
	savingTarget := requisition.ExpectedIncome * 0.20

	c.JSON(http.StatusOK, gin.H{
		"RendaInformada": requisition.ExpectedIncome,
		"limites": gin.H{
			"essencial": essentialCeiling,
			"lazer":     leisureCeiling,
			"poupanca":  savingTarget,
		},
	})
}
