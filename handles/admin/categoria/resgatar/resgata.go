package resgatar

import (
	"net/http"
	"nome-do-projeto/db"
	adminmodels "nome-do-projeto/handles/admin/models"

	"github.com/gin-gonic/gin"
)

func BuscarCategoria(c *gin.Context) {

	// pegar token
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
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro no formato do ID do usuário"})
		return
	}

	// buscar empresa do admin
	var empresa adminmodels.ContaEmpresa
	if err := db.DB.Where("admin_id = ?", adminID).First(&empresa).Error; err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": "Crie uma empresa primeiro"})
		return
	}

	// buscar categorias da empresa
	var categorias []adminmodels.Categoria
	if err := db.DB.Where("conta_empresa_id = ?", empresa.ID).Find(&categorias).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"categorias": categorias})

}
