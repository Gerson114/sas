package adminmodels

import (
	"nome-do-projeto/models"
	"time"
)

type Produto struct {
	ID             uint64       `json:"id"`
	Nome           string       `json:"nome" binding:"required"`
	Preco          float64      `json:"preco" binding:"required,gt=0"`
	Descricao      string       `json:"descricao"`
	Imagem         string       `json:"imagem"`
	CategoriaID    uint64        `json:"categoria_id" binding:"required"`
	Categoria      *Categoria    `json:"-" gorm:"foreignKey:CategoriaID"`
	Estoque        int           `json:"estoque"`
	ContaEmpresaID uint64        `json:"conta_empresa_id"`
	ContaEmpresa   *ContaEmpresa `json:"-" gorm:"foreignKey:ContaEmpresaID"`
	Ativo          bool          `json:"ativo"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

type Categoria struct {
	ID             uint64        `json:"id"`
	Nome           string        `json:"nome" binding:"required"`
	ContaEmpresaID uint64        `json:"conta_empresa_id"`
	ContaEmpresa   *ContaEmpresa `json:"-" gorm:"foreignKey:ContaEmpresaID"`
	CreatedAt      time.Time    `json:"created_at"`
	UpdatedAt      time.Time    `json:"updated_at"`
}

type ContaEmpresa struct {
	ID            uint64       `json:"id"`
	NomeDaEmpresa string       `json:"NomeDaEmpresa" binding:"required"`
	Logo          string       `json:"logo" binding:"required"`
	Cnpj          string       `json:"cnpj" binding:"required"`
	Endereco      string       `json:"endereco" binding:"required"`
	Cidade        string       `json:"cidade" binding:"required"`
	Estado        string       `json:"estado" binding:"required"`
	Cep           string       `json:"cep" binding:"required"`
	AdminID       uint64       `json:"admin_id"`
	Admin         *models.Admin `json:"-" gorm:"foreignKey:AdminID"`
	Produtos      []Produto    `json:"produtos" gorm:"foreignKey:ContaEmpresaID"`
	Categorias    []Categoria  `json:"categorias" gorm:"foreignKey:ContaEmpresaID"`
	Ativo         bool         `json:"ativo"`

	CreatedAt time.Time
	UpdatedAt time.Time
}
