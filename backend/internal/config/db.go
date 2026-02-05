package config

import (
	"fmt"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// DB es la variable global
var DB *gorm.DB

// Inicializa la conexión a PostgreSQL
func ConnectDB() {
	var err error

	// Construimos la cadena de conexión usando las variables del .env
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=America/Bogota",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_PORT"),
	)

	// Intentamos conectar
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("❌ Error fatal conectando a la base de datos: ", err)
	}

	log.Println("✅ Conexión a Base de Datos (PostgreSQL) exitosa")
}
