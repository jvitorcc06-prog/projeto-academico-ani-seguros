package validators

import (
	"path/filepath"
	"regexp"
	"strings"
)

// IsValidEmail valida e-mails dos usuários
func IsValidEmail(email string) bool {
	pattern := `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
	match, _ := regexp.MatchString(pattern, email)
	return match
}

// IsValidPhone valida telefones brasileiros (fixo e celular)
func IsValidPhone(phone string) bool {
	// Remove caracteres não numéricos
	phone = removeNonDigits(phone)

	// Verifica se tem 10 (fixo) ou 11 (celular) dígitos
	if len(phone) != 10 && len(phone) != 11 {
		return false
	}

	// Verifica DDD válido (11-99)
	ddd, _ := regexp.MatchString("^[1-9][1-9]", phone)
	if !ddd {
		return false
	}

	// Para celular (11 dígitos), primeiro dígito deve ser 9
	if len(phone) == 11 && phone[2] != '9' {
		return false
	}

	return true
}

// IsValidProtocol valida o formato do protocolo de denúncia (ANI-YYYYMMDD-XXXXX)
func IsValidProtocol(protocol string) bool {
	pattern := `^ANI-\d{8}-\d{5}$`
	match, _ := regexp.MatchString(pattern, protocol)
	return match
}

// IsValidCategory valida categorias de denúncia
func IsValidCategory(category string) bool {
	validCategories := []string{
		"violencia_fisica",
		"negligencia",
		"abandono",
		"maus_tratos",
		"comercio_ilegal",
		"outro",
	}

	category = strings.ToLower(strings.TrimSpace(category))
	for _, valid := range validCategories {
		if category == valid {
			return true
		}
	}
	return false
}

// IsValidStatus valida status do fluxo da denúncia
func IsValidStatus(status string) bool {
	validStatus := []string{
		"recebida",
		"em_analise",
		"em_investigacao",
		"encaminhada",
		"concluida",
		"arquivada",
		"cancelada",
	}

	status = strings.ToLower(strings.TrimSpace(status))
	for _, valid := range validStatus {
		if status == valid {
			return true
		}
	}
	return false
}

// IsValidFileExtension valida extensões de arquivos de mídia
func IsValidFileExtension(filename string) bool {
	validExtensions := []string{
		".jpg", ".jpeg", ".png", ".gif", // imagens
		".mp4", ".avi", ".mov", // vídeos
		".mp3", ".wav", ".ogg", // áudio
		".pdf", ".doc", ".docx", // documentos
	}

	ext := strings.ToLower(filepath.Ext(filename))
	for _, valid := range validExtensions {
		if ext == valid {
			return true
		}
	}
	return false
}

// IsValidFileSize valida tamanho dos arquivos (50MB vídeos, 10MB imagens/áudio)
func IsValidFileSize(filename string, size int64) bool {
	const (
		MB                = 1024 * 1024
		MaxVideoSize      = 50 * MB
		MaxImageAudioSize = 10 * MB
	)

	ext := strings.ToLower(filepath.Ext(filename))

	// Verifica se é vídeo
	videoExts := []string{".mp4", ".avi", ".mov"}
	for _, vExt := range videoExts {
		if ext == vExt {
			return size <= MaxVideoSize
		}
	}

	// Para outros tipos de arquivo (imagens, áudio, documentos)
	return size <= MaxImageAudioSize
}
