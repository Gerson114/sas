package cadastroadmin

import (
	"net/http"
	"nome-do-projeto/db"
	adminmodels "nome-do-projeto/handles/admin/models"
	"nome-do-projeto/models"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func CreateAdmin(c *gin.Context) {

	var admin models.Admin

	//ler o json
	if LerJson := c.ShouldBindJSON(&admin); LerJson != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": LerJson.Error()})
		return
	}

	// validar o json
	if admin.Name == "" || admin.Email == "" || admin.Password == "" || admin.Telefone == "" || admin.Data_nascimento == "" || admin.Nome_da_empresa == "" || admin.Cnpj == "" || admin.Endereco == "" || admin.Cidade == "" || admin.Estado == "" || admin.Cep == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Todos os campos são obrigatórios"})
		return
	}

	//verificar se o email ja existe
	var count int64
	db.DB.Model(&models.Admin{}).Where("email = ?", admin.Email).Count(&count)
	if count > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Email ja cadastrado"})
		return
	}

	//hash da senha
	pass, err := bcrypt.GenerateFromPassword([]byte(admin.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	admin.Password = string(pass)
	admin.Role = "admin" // Força o nível de acesso independente do JSON

	// 1. Iniciar Transação
	tx := db.DB.Begin()

	// 2. Salvar o Admin
	if err := tx.Create(&admin).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao criar usuário: " + err.Error()})
		return
	}

	// 3. Criar a Empresa automaticamente
	empresa := adminmodels.ContaEmpresa{
		NomeDaEmpresa: admin.Nome_da_empresa,
		Cnpj:          admin.Cnpj,
		Endereco:      admin.Endereco,
		Cidade:        admin.Cidade,
		Estado:        admin.Estado,
		Cep:           admin.Cep,
		AdminID:       admin.ID,
		Ativo:         true,
	}

	if err := tx.Create(&empresa).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao criar empresa: " + err.Error()})
		return
	}

	// 4. Se tudo deu certo, Commit!
	tx.Commit()

	c.JSON(http.StatusOK, gin.H{
		"message": "Admin e Empresa criados com sucesso!",
		"admin":   admin.Name,
		"empresa": empresa.NomeDaEmpresa,
	})

}
