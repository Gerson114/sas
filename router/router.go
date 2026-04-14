package router

import (
	categoria "nome-do-projeto/handles/admin/categoria/criar"
	resgatarCategoria "nome-do-projeto/handles/admin/categoria/resgatar"
	"nome-do-projeto/handles/admin/produto/criar"
	resgatar "nome-do-projeto/handles/admin/produto/resgatarProduto"
	"nome-do-projeto/jwt/middlewares"
	loginadmin "nome-do-projeto/services/admin/LoginAdmin"
	cadastroadmin "nome-do-projeto/services/admin/cadastroAdmin"
	"nome-do-projeto/services/user/cadastro"
	"nome-do-projeto/services/user/login"

	"github.com/gin-gonic/gin"
)

func Router() *gin.Engine {
	r := gin.Default()

	api := r.Group("/api")
	{
		// rotas admin
		api.POST("/LoginAdmin", loginadmin.LoginAdmin)
		api.POST("/RegisterAdmin", cadastroadmin.CreateAdmin)

		// rotas user
		api.POST("/LoginUser", login.LoginUser)
		api.POST("/RegisterUser", cadastro.CreateUser)
	}

	Adm := api.Group("/admin")
	Adm.Use(middlewares.AuthMiddleware())
	{
		Adm.POST("/CriarProduto", criar.CriarProduto)
		Adm.POST("/CriarCategoria", categoria.CriarCategoria)
		Adm.GET("/BuscarCategoria", resgatarCategoria.BuscarCategoria)
		Adm.GET("/BuscarProduto", resgatar.BuscarProduto)
	}

	return r
}
