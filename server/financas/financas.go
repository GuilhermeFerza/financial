package financas

// CalcularMetasPessoais recebe a renda informada e devolve o teto ideal para cada area
func CalcularMetasPessoais(rendaMensal float64) map[string]float64 {
	metas := make(map[string]float64)

	metas["tetoEssencial"] = rendaMensal * 0.50
	metas["tetoLazer"] = rendaMensal * 0.30
	metas["metaPoupanca"] = rendaMensal * 0.20

	return metas
}

// CalcularTetoGastosMEI trava o gasto com base no que a empresa espera faturar e lucrar
func CalcularTetoGastosMEI(faturamentoEsperado float64, margemLucroDesejado float64) float64 {
	// margemLucroDesejada seria um valor como 0.30 para 30%
	tetoGastos := faturamentoEsperado * (1.0 - margemLucroDesejado)

	return tetoGastos
}
