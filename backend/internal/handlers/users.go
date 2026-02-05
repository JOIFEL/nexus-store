package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"nexus-store/backend/internal/config"
	"nexus-store/backend/internal/models"

	"github.com/gorilla/mux"
	"golang.org/x/crypto/bcrypt"
)

// 1. LISTAR (GET) - Patrón Observer
func GetUsers(w http.ResponseWriter, r *http.Request) {
	var users []models.User
	// Omitimos la contraseña en la respuesta JSON por seguridad
	config.DB.Find(&users)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

// 2. CREAR (POST)
func CreateUser(w http.ResponseWriter, r *http.Request) {
	var userData struct {
		FullName string `json:"full_name"` // <--- Nuevo campo
		Username string `json:"username"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}

	if err := json.NewDecoder(r.Body).Decode(&userData); err != nil {
		http.Error(w, "Datos inválidos", http.StatusBadRequest)
		return
	}

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(userData.Password), bcrypt.DefaultCost)

	newUser := models.User{
		FullName:     userData.FullName, // <--- Guardamos el nombre
		Username:     userData.Username,
		PasswordHash: string(hashedPassword),
		Role:         userData.Role,
	}

	if err := config.DB.Create(&newUser).Error; err != nil {
		if strings.Contains(err.Error(), "duplicate key") {
			http.Error(w, "El usuario ya existe", http.StatusConflict)
			return
		}
		http.Error(w, "Error creando usuario: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(newUser)
}

// 3. ACTUALIZAR (PUT)
func UpdateUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var user models.User
	if err := config.DB.First(&user, "id = ?", id).Error; err != nil {
		http.Error(w, "Usuario no encontrado", http.StatusNotFound)
		return
	}

	var updatedData struct {
		FullName string `json:"full_name"` // <--- Nuevo campo
		Username string `json:"username"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}
	json.NewDecoder(r.Body).Decode(&updatedData)

	// Actualizamos campos
	user.FullName = updatedData.FullName // <--- Actualizamos nombre
	user.Username = updatedData.Username
	user.Role = updatedData.Role

	if updatedData.Password != "" {
		hash, _ := bcrypt.GenerateFromPassword([]byte(updatedData.Password), bcrypt.DefaultCost)
		user.PasswordHash = string(hash)
	}

	config.DB.Save(&user)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

// 4. BORRAR (DELETE)
func DeleteUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	// Soft Delete automático gracias a GORM
	if err := config.DB.Where("id = ?", id).Delete(&models.User{}).Error; err != nil {
		http.Error(w, "Error eliminando usuario", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
