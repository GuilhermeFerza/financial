package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Estrutura apenas para receber o valor do Front end
type BudgetRequisition struct {
	ExpectedIncome float64 `json:"rendaEsperada"`
}

type BudgetRequisitionMEI struct {
	ExpectedRevenue float64 `json:"faturamentoEsperado"`
	ProfitMargin    float64 `json:"margemLucro"`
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

func CalcMEIBudget(c *gin.Context) {
	var requisition BudgetRequisitionMEI

	if err := c.ShouldBindJSON(&requisition); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON Data" + err.Error()})
		return
	}

	expectedProfit := requisition.ExpectedRevenue * requisition.ProfitMargin

	spendingCap := requisition.ExpectedRevenue - expectedProfit

	c.JSON(http.StatusOK, gin.H{
		"faturamentoInformado": requisition.ExpectedRevenue,
		"margemLucroDesejada":  requisition.ProfitMargin,
		"metas": gin.H{
			"lucroEsperado":      expectedProfit,
			"tetoMaximoDeGastos": spendingCap,
		},
	})

}
