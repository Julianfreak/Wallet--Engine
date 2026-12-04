package domain

import "time"

// User representa a un usuario registrado en el sistema con credenciales de acceso.
type User struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	// Balance se expresa en centavos de COP y se serializa como cadena decimal.
	Balance      int64     `json:"balance,string" swaggertype:"string" example:"100000"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}
