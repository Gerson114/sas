package cadastro

import (
	"net/http"
	"nome-do-projeto/db"
	"nome-do-projeto/models"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func CreateUser(c *gin.Context) {

	var user models.Cadastro

	//ler o json
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	//validar o json
	if user.Name == "" || user.Email == "" || user.Password == "" || user.Telefone == "" || user.Data_nascimento == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Todos os campos são obrigatórios"})
		return
	}

	//verificar se o email ja existe
	var count int64
	db.DB.Model(&models.Cadastro{}).Where("email = ?", user.Email).Count(&count)
	if count > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Email ja cadastrado"})
		return
	}

	// hash da senha com validacao de erro
	pass, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	user.Password = string(pass)
	user.Role = "user" // Força o nível de acesso para não depender do JSON

	//salvar no banco de dados
	result := db.DB.Create(&user)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Usuário criado com sucesso"})

}
