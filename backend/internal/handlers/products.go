package handlers

import (
	"encoding/json"
	"net/http"
	"nexus-store/backend/internal/config"
	"nexus-store/backend/internal/models"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

// Obtiene todos los productos
func GetProducts(w http.ResponseWriter, r *http.Request) {
	var products []models.Product
	// GORM busca todos los registros
	config.DB.Find(&products)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(products)
}

// Crea un nuevo registro
func CreateProduct(w http.ResponseWriter, r *http.Request) {
	var product models.Product

	// Decodificamos el JSON. Trae el "created_by" correcto desde Angular
	if err := json.NewDecoder(r.Body).Decode(&product); err != nil {
		http.Error(w, "Datos inválidos", http.StatusBadRequest)
		return
	}

	// Generar SKU si falta
	if product.SKU == "" {
		product.SKU = "PROD-" + uuid.New().String()[:8]
	}

	// Guardar directamente (GORM usará el created_by que viene del JSON)
	if err := config.DB.Create(&product).Error; err != nil {
		// Si el error es de llave foránea, es porque el ID de usuario está mal
		http.Error(w, "Error creando producto: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(product)
}

// Actualiza un producto existente
func UpdateProduct(w http.ResponseWriter, r *http.Request) {
	// Obtener ID de la URL
	vars := mux.Vars(r)
	id := vars["id"]

	var product models.Product
	// Verificar si existe
	if err := config.DB.First(&product, "id = ?", id).Error; err != nil {
		http.Error(w, "Producto no encontrado", http.StatusNotFound)
		return
	}

	// Decodificar nuevos datos
	var updatedData models.Product
	if err := json.NewDecoder(r.Body).Decode(&updatedData); err != nil {
		http.Error(w, "Datos inválidos", http.StatusBadRequest)
		return
	}

	// Actualizar campos
	product.Name = updatedData.Name
	product.Price = updatedData.Price
	product.Stock = updatedData.Stock
	product.Description = updatedData.Description

	config.DB.Save(&product)
	json.NewEncoder(w).Encode(product)
}

// Elimina un producto
func DeleteProduct(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	// Usamos Unscoped() para decirle a GORM:
	// "Ignora la protección de borrado suave y elimina la fila DE VERDAD"
	result := config.DB.Unscoped().Where("id = ?", id).Delete(&models.Product{})

	// 1. Verificamos si hubo error en la base de datos
	if result.Error != nil {
		http.Error(w, "Error crítico al borrar de la BD: "+result.Error.Error(), http.StatusInternalServerError)
		return
	}

	// 2. Verificamos si realmente borró algo (si el ID existía)
	if result.RowsAffected == 0 {
		http.Error(w, "El producto no existe o ya fue borrado", http.StatusNotFound)
		return
	}

	// 3. Éxito total (204 No Content)
	w.WriteHeader(http.StatusNoContent)
}
