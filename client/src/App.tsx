import React, { useState } from "react"

interface ResultadoMetas{
  lucroEsperado: number;
  tetoMaximoDeGastos: number;
}

export default function App(){

  const[faturamento, setFaturamento]=useState('')
  const[margem, setMargem]=useState('')
  const[resultado, setResultado]=useState<ResultadoMetas| null>(null)

  const calcularOrcamento = async (e: React.FormEvent)=>{
    e.preventDefault()
    try{
      const response = await fetch("http://localhost:8080/budget/mei", {
        method: 'POST',
        headers: {
          'Content-Type':'application/json'
        },
        body: JSON.stringify({
          faturamentoEsperado: parseFloat(faturamento),
          margemLucro: parseFloat(margem)
        })
      });
      console.log(JSON.stringify({faturamentoEsperado: parseFloat(faturamento),
          margemLucro: parseFloat(margem)}))
      const dados = await response.json();
      if (response.ok){
        setResultado(dados.metas)
      }else{
        alert("Erro retornado pela API: " + dados.erro)
      }
    }catch(error){
      console.error("erro de conexao: ", error)
      alert("nao foi possivel conectar ao servidor. o Go esta rodando?")
    }
  }

  return(
    <div className="min-h-screen flex items-center justify-center p-4">
      <div className="bg-white p-8 rounded-xl shadow-lg w-full max-w-md border border-gray-100">
        <h1 className="text-2xl font-bold text-gray-800 mb-6 text-center">
          Painel Financeiro MEI
        </h1>
        
        <form onSubmit={calcularOrcamento} className="space-y-5">
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">
              Faturamento Esperado (R$)
            </label>
            <input 
              type="number" 
              className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500 outline-none transition-colors"
              placeholder="Ex: 5000"
              value={faturamento} 
              onChange={(e) => setFaturamento(e.target.value)} 
            />
          </div>

          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">
              Margem de Lucro Desejada
            </label>
            <input 
              type="number" 
              step="0.01"
              className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500 outline-none transition-colors"
              placeholder="Ex: 0.30 para 30%"
              value={margem} 
              onChange={(e) => setMargem(e.target.value)} 
            />
          </div>

          <button 
            type="submit"
            className="w-full bg-blue-600 hover:bg-blue-700 text-white font-semibold py-3 rounded-lg transition-colors shadow-sm"
          >
            Calcular Teto de Gastos
          </button>
        </form>

        <div className="mt-8 p-5 bg-blue-50 rounded-lg border border-blue-100">
          <h2 className="text-lg font-semibold text-blue-900 mb-3">Suas Metas:</h2>
          <div className="flex justify-between items-center mb-2">
            <span className="text-blue-800">Lucro Esperado:</span>
            <span className="font-bold text-green-600">R$ 0,00</span>
          </div>
          <div className="flex justify-between items-center border-t border-blue-200 pt-2 mt-2">
            <span className="text-blue-800">Teto de Gastos:</span>
            <span className="font-bold text-red-500">R$ 0,00</span>
          </div>
        </div>
      </div>
      {resultado && (
          <div className="mt-8 p-5 bg-blue-50 rounded-lg border border-blue-100">
            <h2 className="text-lg font-semibold text-blue-900 mb-3">Suas Metas:</h2>
            <div className="flex justify-between items-center mb-2">
              <span className="text-blue-800">Lucro Esperado:</span>
              <span className="font-bold text-green-600">
                R$ {resultado.lucroEsperado.toFixed(2)}
              </span>
            </div>
            <div className="flex justify-between items-center border-t border-blue-200 pt-2 mt-2">
              <span className="text-blue-800">Teto de Gastos:</span>
              <span className="font-bold text-red-500">
                R$ {resultado.tetoMaximoDeGastos.toFixed(2)}
              </span>
            </div>
          </div>
        )}
    </div>

  )
}