package domain

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestTransactionAmountJSONUsesMinorUnitString(t *testing.T) {
	payload, err := json.Marshal(Transaction{Amount: 1250})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(payload), `"amount":"1250"`) {
		t.Fatalf("se esperaba amount como cadena de unidades menores, se obtuvo: %s", payload)
	}
}
