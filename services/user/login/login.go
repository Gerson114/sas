package login

import (
	"net/http"
	"nome-do-projeto/db"
	"nome-do-projeto/jwt/utils"
	"nome-do-projeto/models"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func LoginUser(c *gin.Context) {

	var loginData models.Cadastro

	//LER JSON
	if lerJson := c.ShouldBindJSON(&loginData); lerJson != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": lerJson.Error()})
		return
	}

	//Buscar usuario no banco de dados
	var user models.Cadastro
	buscarUsuario := db.DB.Where("email = ?", loginData.Email).First(&user)
	if buscarUsuario.Error != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": buscarUsuario.Error.Error()})
		return
	}

	//comparar senha
	comparar := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(loginData.Password))
	if comparar != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Senha incorreta"})
		return
	}

	//gerar token
	token, err := utils.CriarToken(user.ID, user.Email, user.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"message": "login realizado com sucesso",
		"token":   token,
		"user": gin.H{
			"id":    user.ID,
			"name":  user.Name,
			"email": user.Email,
			"role":  user.Role,
		},
	})

}
