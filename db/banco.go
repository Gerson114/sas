package db

import (
	"log"
	adminmodels "nome-do-projeto/handles/admin/models"
	"nome-do-projeto/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB
func Conectar() {
	dsn := "postgres://postgres:postgres@127.0.0.1:5433/meu_banco?sslmode=disable"

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Erro ao conectar ao banco de dados")
	}

	log.Println("Banco conectado 🚀")
	db.AutoMigrate(&models.Cadastro{}, &models.Admin{}, &adminmodels.Categoria{}, &adminmodels.Produto{}, &adminmodels.ContaEmpresa{})

	DB = db

}
