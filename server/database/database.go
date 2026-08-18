package database

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InicializarBanco() {

	err := godotenv.Load()
	if err != nil {
		log.Println("Aviso: arquivo env nao encontrado")
	}

	// Busca a string de conexao de forma segura
	connString := os.Getenv("DB_URL")

	var errConection error
	DB, errConection = gorm.Open(postgres.Open(connString), &gorm.Config{})

	if errConection != nil {
		log.Fatal("Falha ao conectar no Supabase: ", errConection)
	}

	log.Println("Conexão com Supabase estabelecida com sucesso!")
}
