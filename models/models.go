package models

type Cadastro struct {
	ID              uint64 `json:"id"`
	Name            string `json:"name"`
	Email           string `json:"email"`
	Password        string `json:"password"`
	Telefone        string `json:"telefone"`
	Data_nascimento string `json:"data_nascimento"`
	Role            string `json:"role"`
}

type Admin struct {
	ID              uint64 `json:"id"`
	Name            string `json:"name"`
	Email           string `json:"email"`
	Password        string `json:"password"`
	Telefone        string `json:"telefone"`
	Data_nascimento string `json:"data_nascimento"`
	Nome_da_empresa string `json:"nome_da_empresa"`
	Cnpj            string `json:"cnpj"`
	Endereco        string `json:"endereco"`
	Cidade          string `json:"cidade"`
	Estado          string `json:"estado"`
	Cep             string `json:"cep"`
	Role            string `json:"role"`
}
