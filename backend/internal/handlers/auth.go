package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"nexus-store/backend/internal/config"
	"nexus-store/backend/internal/models"
	"nexus-store/backend/internal/security"

	"golang.org/x/crypto/bcrypt"
)

type LoginRequest struct {
	Data string `json:"data"`
}

type AuthCredentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	var request LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	decryptedJSON, err := security.Decrypt(request.Data)
	if err != nil {
		http.Error(w, "Error seguridad", http.StatusInternalServerError)
		return
	}
	decryptedJSON = strings.TrimSpace(strings.Trim(decryptedJSON, "\x00"))

	var creds AuthCredentials
	if err := json.Unmarshal([]byte(decryptedJSON), &creds); err != nil {
		http.Error(w, "Datos corruptos", http.StatusBadRequest)
		return
	}

	var user models.User
	if err := config.DB.Where("username = ?", creds.Username).First(&user).Error; err != nil {
		http.Error(w, "Credenciales incorrectas", http.StatusUnauthorized)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(creds.Password)); err != nil {
		http.Error(w, "Credenciales incorrectas", http.StatusUnauthorized)
		return
	}

	// RESPUESTA CORRECTA CON ID Y ROL
	responseMap := map[string]string{
		"message": "Login exitoso",
		"id":      user.ID.String(),
		"user":    user.Username,
		"role":    user.Role,
	}

	jsonBytes, _ := json.Marshal(responseMap)
	encryptedResponse, _ := security.Encrypt(string(jsonBytes))

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"data": encryptedResponse,
	})
}
