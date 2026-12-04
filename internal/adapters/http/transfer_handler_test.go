package http

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Julianfreak/Wallet--Engine/internal/application"
	"github.com/Julianfreak/Wallet--Engine/internal/domain"
	"github.com/Julianfreak/Wallet--Engine/internal/testutils"
)

func TestTransferHandler_ValidationShield(t *testing.T) {
	// 1. Arrange: Construimos el servicio con los Fakes que ya demostraron ser estables
	fakeAccountRepo := &testutils.FakeAccountRepository{
		Accounts: map[string]*domain.Account{
			"A1":           {ID: "A1", Owner: "Julian", Balance: 100000},
			"A2":           {ID: "A2", Owner: "Mercado Libre", Balance: 0},
			"cuenta_pobre": {ID: "cuenta_pobre", Owner: "Julian", Balance: 5000},
		},
	}

	fakeTxRepo := &testutils.FakeTransactionRepository{}
	fakeTxManager := &testutils.FakeTxManager{}
	fakeLogger := &testutils.FakeLogger{}
	fakeNotifier := &testutils.FakeNotificationSender{
		Done: make(chan bool, 1),
	}

	service := application.NewTransferService(fakeAccountRepo, fakeTxRepo, fakeTxManager, fakeLogger, fakeNotifier)
	handler := NewTransferHandler(service)

	// 2. Definimos la tabla con TODOS los caminos tristes
	casos := []struct {
		nombre         string
		metodo         string
		cuerpoRequest  string
		codigoEsperado int
		textoEsperado  string
	}{
		{
			nombre:         "Rechazar monto negativo",
			metodo:         http.MethodPost,
			cuerpoRequest:  `{"from_account_id": "A1", "to_account_id": "A2", "amount": "-1000"}`,
			codigoEsperado: http.StatusBadRequest,
			textoEsperado:  "failed on the 'gt' tag",
		},
		{
			nombre:         "Rechazar autotransferencia",
			metodo:         http.MethodPost,
			cuerpoRequest:  `{"from_account_id": "A1", "to_account_id": "A1", "amount": "5000"}`,
			codigoEsperado: http.StatusBadRequest,
			textoEsperado:  "failed on the 'nefield' tag",
		},
		{
			nombre:         "Falla por método incorrecto (PUT)",
			metodo:         http.MethodPut,
			cuerpoRequest:  `{}`,
			codigoEsperado: http.StatusMethodNotAllowed,
			textoEsperado:  "",
		},
		{
			nombre:         "Falla por JSON inválido",
			metodo:         http.MethodPost,
			cuerpoRequest:  `{"from_account_id": "A1", mal_formado}`,
			codigoEsperado: http.StatusBadRequest,
		},
		{
			nombre:         "Falla por cuentas vacías",
			metodo:         http.MethodPost,
			cuerpoRequest:  `{"from_account_id": "", "to_account_id": "", "amount": "5000"}`,
			codigoEsperado: http.StatusBadRequest,
		},
		{
			nombre:         "Falla en el servicio (Fondos insuficientes)",
			metodo:         http.MethodPost,
			cuerpoRequest:  `{"from_account_id": "cuenta_pobre", "to_account_id": "A2", "amount": "500000"}`,
			codigoEsperado: http.StatusBadRequest,
			textoEsperado:  "fondos insuficientes",
		},
		{
			nombre:         "Rechazar monto JSON numérico fuera del contrato",
			metodo:         http.MethodPost,
			cuerpoRequest:  `{"from_account_id": "A1", "to_account_id": "A2", "amount": 5000}`,
			codigoEsperado: http.StatusBadRequest,
			textoEsperado:  "formato JSON inválido",
		},
		{
			nombre:         "Aceptar monto expresado como cadena de unidades menores",
			metodo:         http.MethodPost,
			cuerpoRequest:  `{"from_account_id": "A1", "to_account_id": "A2", "amount": "1"}`,
			codigoEsperado: http.StatusOK,
		},
	}

	// 3. Iteramos sobre la tabla y ejecutamos cada caso
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			payload := []byte(caso.cuerpoRequest)
			req := httptest.NewRequest(caso.metodo, "/transfers", bytes.NewBuffer(payload))

			req = req.WithContext(context.WithValue(req.Context(), AccountIDKey, "Julian"))

			rec := httptest.NewRecorder()

			handler.HandleTransactions(rec, req)

			if rec.Code != caso.codigoEsperado {
				t.Errorf("Se esperaba %d, se obtuvo: %d en el caso '%s'", caso.codigoEsperado, rec.Code, caso.nombre)
			}

			respuestaDelServidor := rec.Body.String()
			if !strings.Contains(respuestaDelServidor, caso.textoEsperado) {
				t.Errorf("Se esperaba que la respuesta contuviera '%s', pero respondió: %s", caso.textoEsperado, respuestaDelServidor)
			}
		})
	}
}
