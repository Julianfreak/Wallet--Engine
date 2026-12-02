package config

import (
	"log"

	"github.com/spf13/viper"
)

// Config guarda toda la configuración de la aplicación
type Config struct {
	DBDriver           string `mapstructure:"DB_DRIVER"`
	DBSource           string `mapstructure:"DB_SOURCE"`
	ServerAddress      string `mapstructure:"SERVER_ADDRESS"`
	JWTSecret          string `mapstructure:"JWT_SECRET"`
	GoogleClientID     string `mapstructure:"GOOGLE_CLIENT_ID"`
	GoogleClientSecret string `mapstructure:"GOOGLE_CLIENT_SECRET"`
	GoogleRedirectURL  string `mapstructure:"GOOGLE_REDIRECT_URL"`
}

// LoadConfig carga la configuración desde un archivo .env o variables de entorno
func LoadConfig(path string) (config Config, err error) {
	viper.SetConfigFile(path + "/.env") // Asegura que leemos el archivo correcto
	viper.SetConfigType("env")          // Especifica el tipo
	viper.AutomaticEnv()                // Lee variables de sistema si el archivo falla
	viper.SetDefault("JWT_SECRET", "super_secret_wallet_key_2026")

	for _, key := range []string{
		"DB_DRIVER",
		"DB_SOURCE",
		"SERVER_ADDRESS",
		"JWT_SECRET",
		"GOOGLE_CLIENT_ID",
		"GOOGLE_CLIENT_SECRET",
		"GOOGLE_REDIRECT_URL",
	} {
		if err := viper.BindEnv(key); err != nil {
			return config, err
		}
	}

	if err := viper.ReadInConfig(); err != nil {
		log.Printf("Aviso: No se pudo leer el archivo: %v", err)
	}

	err = viper.Unmarshal(&config)

	return
}

/* func LoadConfig(path string) (config Config, err error) {
	// 1. Cargamos el .env explícitamente
	godotenv.Load(path + "/.env")

	viper.AddConfigPath(path)
	viper.SetConfigName(".env")
	viper.SetConfigType("env")
	viper.AutomaticEnv()

	// Intentamos leer
	if err := viper.ReadInConfig(); err != nil {
		log.Printf("Aviso: Viper no pudo leer el archivo: %v", err)
	}

	// DEBUG: Ver dónde está buscando Viper
	log.Printf("DEBUG: Archivo usado por Viper: %s", viper.ConfigFileUsed())

	// 2. Mapeamos
	err = viper.Unmarshal(&config)

	// DEBUG: Imprimir qué cargó
	log.Printf("DEBUG: Config cargada: %+v", config)

	// 3. Validación crítica
	if config.DBSource == "" {
		log.Fatal("ERROR CRÍTICO: La variable DB_SOURCE está vacía. Verifica tu .env")
	}

	return
} */
