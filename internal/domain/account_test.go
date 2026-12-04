package domain

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
)

func TestAccount_Withdraw(t *testing.T) {
	// Escenario 1: Retiro exitoso con fondos suficientes
	acc := &Account{ID: "A1", Owner: "Julian", Balance: 50000}
	err := acc.Withdraw(20000)

	if err != nil {
		t.Fatalf("se esperaba un retiro exitoso, pero dio error: %v", err)
	}
	if acc.Balance != 30000 {
		t.Errorf("saldo esperado: 30000, saldo obtenido: %d", acc.Balance)
	}

	// Escenario 2: Intento de retiro con fondos insuficientes
	err = acc.Withdraw(100000)
	if err == nil {
		t.Error("se esperaba un error por fondos insuficientes, pero la operación pasó")
	}
	if err.Error() != "fondos insuficientes en la cuenta" {
		t.Errorf("mensaje de error inesperado: %v", err)
	}
}

func TestAccount_Deposit(t *testing.T) {
	acc := &Account{ID: "A2", Owner: "Mercado Libre", Balance: 10000}
	_ = acc.Deposit(15000)

	if acc.Balance != 25000 {
		t.Errorf("saldo esperado tras depósito: 25000, obtenido: %d", acc.Balance)
	}
}

func TestAccount_DepositRejectsOverflow(t *testing.T) {
	acc := &Account{Balance: math.MaxInt64}

	if err := acc.Deposit(1); err != ErrBalanceOverflow {
		t.Fatalf("se esperaba ErrBalanceOverflow, se obtuvo: %v", err)
	}
}

func TestAccountBalanceJSONUsesMinorUnitString(t *testing.T) {
	payload, err := json.Marshal(Account{Balance: 1250})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(payload), `"balance":"1250"`) {
		t.Fatalf("se esperaba balance como cadena de unidades menores, se obtuvo: %s", payload)
	}
}
