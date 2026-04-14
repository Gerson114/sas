package loginadmin

import (
	"net/http"
	"nome-do-projeto/db"
	adminmodels "nome-do-projeto/handles/admin/models"
	"nome-do-projeto/jwt/utils"
	"nome-do-projeto/models"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func LoginAdmin(c *gin.Context) {

	var loginData models.Admin

	//LER JSON
	if lerJson := c.ShouldBindJSON(&loginData); lerJson != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": lerJson.Error()})
		return
	}

	//Buscar usuario no banco de dados
	var admin models.Admin
	buscarUsuario := db.DB.Where("email = ?", loginData.Email).First(&admin)
	if buscarUsuario.Error != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": buscarUsuario.Error.Error()})
		return
	}

	//comparar senha
	comparar := bcrypt.CompareHashAndPassword([]byte(admin.Password), []byte(loginData.Password))
	if comparar != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Senha incorreta"})
		return
	}

	//gerar token
	token, err := utils.CriarToken(admin.ID, admin.Email, admin.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Verificar se o admin já tem uma empresa
	var empresa adminmodels.ContaEmpresa
	temEmpresa := db.DB.Where("admin_id = ?", admin.ID).First(&empresa).Error == nil

	c.JSON(200, gin.H{
		"message":     "login realizado com sucesso",
		"token":       token,
		"tem_empresa": temEmpresa, // true se tiver, false se não tiver
		"admin": gin.H{
			"id":    admin.ID,
			"name":  admin.Name,
			"email": admin.Email,
			"role":  admin.Role,
		},
	})
}
