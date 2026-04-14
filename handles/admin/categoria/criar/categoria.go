package categoria

import (
	"net/http"
	"nome-do-projeto/db"
	adminmodels "nome-do-projeto/handles/admin/models"

	"github.com/gin-gonic/gin"
)

func CriarCategoria(c *gin.Context) {
	// 1. Pega o ID do Admin logado pelo Token (middleware)
	adminIDRaw, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuário não autenticado"})
		return
	}

	// Conversão segura para o ID
	var adminID uint64
	switch v := adminIDRaw.(type) {
	case float64:
		adminID = uint64(v)
	case uint64:
		adminID = v
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro no formato do ID do usuário"})
		return
	}

	// 2. Busca a Empresa desse Admin
	var empresa adminmodels.ContaEmpresa
	if err := db.DB.Where("admin_id = ?", adminID).First(&empresa).Error; err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": "Você precisa cadastrar uma empresa antes de criar categorias"})
		return
	}

	var categoria adminmodels.Categoria

	//ler json
	if lerJson := c.ShouldBindJSON(&categoria); lerJson != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": lerJson.Error()})
		return
	}

	//validar json
	if categoria.Nome == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Todos os campos são obrigatórios"})
		return
	}

	// 3. 🛡️ IMPORTANTE: Vincular a categoria à empresa do Admin
	categoria.ContaEmpresaID = empresa.ID

	// 4. Verificar se a categoria ja existe NESTA EMPRESA (não no mundo todo)
	var count int64
	db.DB.Model(&adminmodels.Categoria{}).Where("nome = ? AND conta_empresa_id = ?", categoria.Nome, empresa.ID).Count(&count)
	if count > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Você já possui uma categoria com este nome"})
		return
	}

	//salvar no banco de dados
	result := db.DB.Create(&categoria)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Categoria criada com sucesso"})

}
