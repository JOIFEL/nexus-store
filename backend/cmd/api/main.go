package main

import (
	"log"
	"net/http"
	"os"

	"nexus-store/backend/internal/config"
	"nexus-store/backend/internal/handlers"
	"nexus-store/backend/internal/models"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func main() {
	// 1. Cargar variables de entorno
	godotenv.Load("../../.env")

	// 2. Conectar a Base de Datos
	config.ConnectDB()

	// 3. === MIGRACIÓN AUTOMÁTICA ===
	log.Println("🔄 Verificando y actualizando tablas de base de datos...")
	err := config.DB.AutoMigrate(&models.User{}, &models.Product{})
	if err != nil {
		log.Fatal("❌ Error en migración:", err)
	}
	log.Println("✅ Tablas sincronizadas correctamente.")

	// 4. Asegurar que exista el Admin
	ensureAdminExists()

	// 5. Configurar Rutas
	r := mux.NewRouter()
	r.Use(corsMiddleware)    // 1. Permisos (CORS)
	r.Use(loggingMiddleware) // 2. Logs en consola

	api := r.PathPrefix("/api").Subrouter()

	// --- RUTAS DE AUTENTICACIÓN ---
	api.HandleFunc("/login", handlers.LoginHandler).Methods("POST", "OPTIONS")

	// --- RUTAS DE PRODUCTOS (CRUD) ---
	api.HandleFunc("/products", handlers.GetProducts).Methods("GET", "OPTIONS")
	api.HandleFunc("/products", handlers.CreateProduct).Methods("POST", "OPTIONS")
	api.HandleFunc("/products/{id}", handlers.UpdateProduct).Methods("PUT", "OPTIONS")
	api.HandleFunc("/products/{id}", handlers.DeleteProduct).Methods("DELETE", "OPTIONS")

	// --- RUTAS DE USUARIOS (CRUD) ---
	api.HandleFunc("/users", handlers.GetUsers).Methods("GET", "OPTIONS")
	api.HandleFunc("/users", handlers.CreateUser).Methods("POST", "OPTIONS")
	api.HandleFunc("/users/{id}", handlers.UpdateUser).Methods("PUT", "OPTIONS")
	api.HandleFunc("/users/{id}", handlers.DeleteUser).Methods("DELETE", "OPTIONS")

	// 6. Arrancar Servidor
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("🚀 Servidor NexusStore corriendo en http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}

// FUNCIONES AUXILIARES (Admin, CORS, Logs)

func ensureAdminExists() {
	hash, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	pass := string(hash)
	var user models.User
	// Buscamos admin ignorando si fue borrado (Unscoped)
	if err := config.DB.Unscoped().Where("username = ?", "admin").First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			log.Println("⚙️ Creando usuario admin...")
			config.DB.Create(&models.User{
				ID:           uuid.New(),
				Username:     "admin",
				FullName:     "Administrador del Sistema", // Agregamos el nombre completo
				PasswordHash: pass,
				Role:         "admin",
			})
		}
	} else {
		// Si ya existe, aseguramos que tenga pass y nombre correctos
		config.DB.Model(&user).Updates(map[string]interface{}{
			"password_hash": pass,
			"deleted_at":    nil, // Lo revivimos si estaba borrado
		})
	}
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("Petición: %s %s", r.Method, r.RequestURI)
		next.ServeHTTP(w, r)
	})
}
