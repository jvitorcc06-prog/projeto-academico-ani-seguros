package handlers

import (
	"aula_go/validators"
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
)

// PingHandler lida com a rota /ping
func PingHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"mensagem": "pong",
	})
}

// OlaHandler lida com a rota /ola
func OlaHandler(c *gin.Context) {
	var request struct {
		Nome string `json:"nome" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "O campo 'nome' é obrigatório."})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"texto": "Olá, " + request.Nome + "!",
	})
}

// ValidationRequest é a struct que define o corpo da requisição de validação.
type ValidationRequest struct {
	Type  string `json:"type" binding:"required"`
	Value string `json:"value" binding:"required"`
}

// FileValidationRequest é a struct para validação de arquivos
type FileValidationRequest struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
}

// ValidateHandler lida com a rota /validate
func ValidateHandler(c *gin.Context) {
	var request ValidationRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"erro":    "JSON inválido.",
			"detalhe": "Certifique-se de enviar os campos 'type' e 'value'.",
		})
		return
	}

	var isValid bool

	switch request.Type {
	case "cpf":
		isValid = validators.IsValidCPF(request.Value)
	case "cnpj":
		isValid = validators.IsValidCNPJ(request.Value)
	case "email":
		isValid = validators.IsValidEmail(request.Value)
	case "phone":
		isValid = validators.IsValidPhone(request.Value)
	case "protocol":
		isValid = validators.IsValidProtocol(request.Value)
	case "category":
		isValid = validators.IsValidCategory(request.Value)
	case "status":
		isValid = validators.IsValidStatus(request.Value)
	case "file-extension":
		isValid = validators.IsValidFileExtension(request.Value)
	case "file-size":
		var fileData FileValidationRequest
		if err := json.Unmarshal([]byte(request.Value), &fileData); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"erro": "Dados do arquivo inválidos",
			})
			return
		}
		isValid = validators.IsValidFileSize(fileData.Name, fileData.Size)
	default:
		c.JSON(http.StatusNotImplemented, gin.H{
			"erro":    "Tipo de validação não suportado.",
			"detalhe": "Tipos suportados: [cpf, cnpj, email, phone, protocol, category, status, file-extension, file-size]",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"type":  request.Type,
		"value": request.Value,
		"valid": isValid,
	})
}
