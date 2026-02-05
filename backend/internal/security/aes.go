package security

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"errors"
	"os"
)

// GetAESConfig lee las llaves secretas del archivo .env
func GetAESConfig() ([]byte, []byte, error) {
	key := os.Getenv("AES_SECRET_KEY")
	iv := os.Getenv("AES_IV_KEY")

	// Verificación estricta de seguridad
	if len(key) != 32 || len(iv) != 16 {
		return nil, nil, errors.New("configuración AES inválida: Key debe ser 32 bytes e IV 16 bytes")
	}
	return []byte(key), []byte(iv), nil
}

// Encrypt cifra un texto plano y lo convierte a Base64 para enviarlo al frontend
func Encrypt(plainText string) (string, error) {
	key, iv, err := GetAESConfig()
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	// Relleno (Padding) manual para cumplir con bloques estándar
	padding := aes.BlockSize - len(plainText)%aes.BlockSize
	padtext := make([]byte, padding)
	for i := range padtext {
		padtext[i] = byte(padding)
	}
	payload := append([]byte(plainText), padtext...)

	ciphertext := make([]byte, len(payload))
	mode := cipher.NewCBCEncrypter(block, iv)
	mode.CryptBlocks(ciphertext, payload)

	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// Decrypt descifra un texto en Base64 que viene del frontend
func Decrypt(cryptoText string) (string, error) {
	key, iv, err := GetAESConfig()
	if err != nil {
		return "", err
	}

	ciphertext, err := base64.StdEncoding.DecodeString(cryptoText)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	if len(ciphertext)%aes.BlockSize != 0 {
		return "", errors.New("texto cifrado corrupto o tamaño incorrecto")
	}

	mode := cipher.NewCBCDecrypter(block, iv)
	mode.CryptBlocks(ciphertext, ciphertext)

	// Eliminar el relleno (Unpadding)
	length := len(ciphertext)
	if length == 0 {
		return "", errors.New("texto vacío")
	}
	unpadding := int(ciphertext[length-1])
	if unpadding > length || unpadding == 0 {
		return "", errors.New("padding inválido")
	}

	return string(ciphertext[:length-unpadding]), nil
}
