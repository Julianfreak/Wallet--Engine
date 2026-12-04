package domain

import (
	"errors"
	"math"
)

// Errores de negocio específicos que entenderá cualquier parte de nuestra app
var ErrInsufficientFunds = errors.New("fondos insuficientes en la cuenta")
var ErrInvalidAmount = errors.New("el monto debe ser mayor a cero")
var ErrBalanceOverflow = errors.New("el saldo supera el límite permitido")

type Account struct {
	ID    string `json:"id"`
	Owner string `json:"owner"`
	// Balance se expresa en centavos de COP y se serializa como cadena decimal.
	Balance int64 `json:"balance,string" swaggertype:"string" example:"100000"`
}

// Deposit añade saldo a la cuenta validando que el monto sea lógico
func (a *Account) Deposit(amount int64) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}
	if amount > math.MaxInt64-a.Balance {
		return ErrBalanceOverflow
	}
	a.Balance += amount
	return nil
}

// Withdraw retira saldo validando que existan fondos suficientes
func (a *Account) Withdraw(amount int64) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}
	if amount > a.Balance {
		return ErrInsufficientFunds
	}
	a.Balance -= amount
	return nil
}
