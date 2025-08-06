package config

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type DBConfig struct {
	Host     string
	DbName   string
	User     string
	Password string
	Port     string
}

// BigQueryconfig contiene la configuración para BigQuery.
// Se utiliza para almacenar las credenciales y la información del proyecto y dataset.
type BigQueryconfig struct {
	CredentialsPath string
	ProjectID       string
	Dataset         string
}

type AppConfig struct {
	DefaultRegistrationPoints int
	ExpirationTimeMinutes     int
	FontPath                  string
	DB                        map[string]*gorm.DB // Conexiones a base de datos por clave
	DBConfigs                 map[string]DBConfig // Configs por clave
	BigQueryconfig            BigQueryconfig
}

var App AppConfig

// LoadConfig carga las configuraciones desde las variables de entorno.
func LoadConfig() error {
	App.DefaultRegistrationPoints = getEnvInt("DEFAULT_REGISTRATION_POINTS", 10)
	App.ExpirationTimeMinutes = getEnvInt("EXPIRATION_TIME_MINUTES", 15)
	App.FontPath = getEnv("FONT_PATH")
	App.DB = make(map[string]*gorm.DB)
	App.DBConfigs = make(map[string]DBConfig)

	connStr := getEnv("APP_DB")
	configMap := parseConnectionString(connStr)

	App.DBConfigs["App"] = DBConfig{
		Host:     configMap["Host"],
		Port:     configMap["Port"],
		DbName:   configMap["Database"],
		User:     configMap["Username"],
		Password: configMap["Password"],
	}

	App.BigQueryconfig.CredentialsPath = getEnv("BIGQUERY_CREDENTIALS_PATH")
	App.BigQueryconfig.ProjectID = getEnv("BIGQUERY_PROJECT_ID")
	App.BigQueryconfig.Dataset = getEnv("BIGQUERY_DATASET")

	return nil
}

// InitDBConnections inicializa todas las conexiones definidas en DBConfigs.
func InitDBConnections() {
	for key, cfg := range App.DBConfigs {
		dsn := fmt.Sprintf(
			"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
			cfg.Host, cfg.User, cfg.Password, cfg.DbName, cfg.Port,
		)

		db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err != nil {
			log.Fatalf("❌ Failed to connect to the %s database: %v", key, err)
		}

		App.DB[key] = db
		log.Printf("✅ Successfully connected to the %s database", key)
	}
}

// GetDB obtiene una conexión de base de datos por clave.
func GetDB(key string) *gorm.DB {
	db, exists := App.DB[key]
	if !exists {
		log.Fatalf("❌ Database connection with key '%s' does not exist", key)
	}
	return db
}

// CloseDBConnectionByKey cierra la conexión de base de datos asociada a una clave específica.
func CloseDBConnectionByKey(key string) {
	gormDB, exists := App.DB[key]
	if !exists {
		log.Printf("⚠️ No database connection found for key: %s", key)
		return
	}

	sqlDB, err := gormDB.DB()
	if err != nil {
		log.Printf("❌ Could not extract sql.DB from GORM for key [%s]: %v", key, err)
		return
	}

	if err := sqlDB.Close(); err != nil {
		log.Printf("❌ Failed to close database connection [%s]: %v", key, err)
	} else {
		log.Printf("🔒 Closed database connection [%s] successfully", key)
		delete(App.DB, key) // Elimina la entrada del mapa si se cerró correctamente
	}
}

// CloseDBConnections cierra todas las conexiones activas.
func CloseDBConnections() {
	for key, gormDB := range App.DB {
		sqlDB, err := gormDB.DB()
		if err != nil {
			log.Printf("⚠️ Could not get sql.DB from GORM instance [%s]: %v", key, err)
			continue
		}

		err = sqlDB.Close()
		if err != nil {
			log.Printf("❌ Error closing DB connection [%s]: %v", key, err)
		} else {
			log.Printf("🔒 Closed DB connection [%s] successfully", key)
		}
	}
}

// getEnv obtiene una variable de entorno o falla si no está definida.
func getEnv(key string) string {
	value := os.Getenv(key)
	if value == "" {
		log.Fatalf("❌ The environment variable %s is not set", key)
	}
	return value
}

func getEnvInt(key string, defaultValue int) int {
	valStr := os.Getenv(key)
	if valStr == "" {
		return defaultValue
	}

	valInt, err := strconv.Atoi(valStr)
	if err != nil {
		log.Printf("⚠️ No se pudo convertir %s='%s' a int. Usando valor por defecto: %d", key, valStr, defaultValue)
		return defaultValue
	}

	return valInt
}

func parseConnectionString(connStr string) map[string]string {
	result := make(map[string]string)
	pairs := strings.Split(connStr, ";")
	for _, pair := range pairs {
		if kv := strings.SplitN(pair, "=", 2); len(kv) == 2 {
			key := strings.TrimSpace(kv[0])
			value := strings.TrimSpace(kv[1])
			result[key] = value
		}
	}
	return result
}
