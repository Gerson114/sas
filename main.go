package main

import (
	"nome-do-projeto/db"
	"nome-do-projeto/router"
)

func main() {
	r := router.Router()

	db.Conectar()

	r.Run(":8080")

}
