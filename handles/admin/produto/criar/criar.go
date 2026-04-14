package criar

import (
	"net/http"
	"nome-do-projeto/db"
	adminmodels "nome-do-projeto/handles/admin/models"

	"github.com/gin-gonic/gin"
)

func CriarProduto(c *gin.Context) {

	var produto adminmodels.Produto

	// 1. pegar user do token
	adminIDRaw, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuário não autenticado"})
		return
	}

	var adminID uint64
	switch v := adminIDRaw.(type) {
	case float64:
		adminID = uint64(v)
	case uint64:
		adminID = v
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro no ID"})
		return
	}

	// 2. buscar empresa do admin
	var empresa adminmodels.ContaEmpresa
	if err := db.DB.Where("admin_id = ?", adminID).First(&empresa).Error; err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": "Crie uma empresa primeiro"})
		return
	}

	// 3. ler json
	if err := c.ShouldBindJSON(&produto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 4. validar campos
	if produto.Nome == "" || produto.Preco <= 0 || produto.CategoriaID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Campos obrigatórios inválidos"})
		return
	}

	// 5. validar se categoria pertence à empresa
	var categoria adminmodels.Categoria
	err := db.DB.Where("id = ? AND conta_empresa_id = ?", produto.CategoriaID, empresa.ID).First(&categoria).Error
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Categoria inválida"})
		return
	}

	// 6. vincular produto à empresa
	produto.ContaEmpresaID = empresa.ID

	// 7. evitar duplicado na mesma empresa
	var count int64
	db.DB.Model(&adminmodels.Produto{}).
		Where("nome = ? AND conta_empresa_id = ?", produto.Nome, empresa.ID).
		Count(&count)

	if count > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Produto já existe nesta empresa"})
		return
	}

	// 8. salvar
	if err := db.DB.Create(&produto).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Produto criado com sucesso",
		"data":    produto,
	})
}
