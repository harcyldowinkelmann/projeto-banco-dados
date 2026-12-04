package httpapi

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRejectedRegistrationsDoNotReachDatabase(t *testing.T) {
	// A conexão nil garante que pedidos rejeitados não tentem gravar dados.
	handler := New(nil, slog.New(slog.NewTextHandler(io.Discard, nil)), "http://localhost:5173")
	cases := []struct {
		name, path, body, field string
		status                  int
	}{
		{"quantidade negativa", "lotes", `{"numero_lote":"VALIDACAO","quantidade":-1,"data_fabricacao":"2026-01-01","data_validade":"2027-01-01","ubs_codigo":1,"suprimento_codigo":1,"fornecedor_cnpj":"90000000000001"}`, "quantidade", 422},
		{"validade anterior à fabricação", "lotes", `{"numero_lote":"VALIDACAO","quantidade":1,"data_fabricacao":"2026-02-01","data_validade":"2026-01-01","ubs_codigo":1,"suprimento_codigo":1,"fornecedor_cnpj":"90000000000001"}`, "data_validade", 422},
		{"telefones repetidos", "medicos", `{"crm":"TESTE/MS","nome":"Teste","telefones":["(67) 99999-1234","67999991234"]}`, "telefones", 422},
		{"email inválido", "fornecedores", `{"cnpj":"90000000000011","razao_social":"Teste","emails":["invalido"]}`, "emails", 422},
		{"campo não permitido", "suprimentos", `{"codigo":999,"nome":"Teste","tipo":"Material","formato":"Unidade","saldo_inventado":1}`, "saldo_inventado", 422},
		{"JSON adicional", "suprimentos", `{} {}`, "", 400},
		{"corpo nulo", "ubs", `null`, "", 400},
		{"recurso desconhecido", "desconhecido", `{}`, "", 404},
		{"dispensação sem dados", "dispensacoes", `{}`, "itens", 422},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPost, "/api/"+tc.path, strings.NewReader(tc.body))
			request.Header.Set("Content-Type", "application/json")
			handler.ServeHTTP(recorder, request)
			if recorder.Code != tc.status {
				t.Fatalf("status %d, esperado %d: %s", recorder.Code, tc.status, recorder.Body.String())
			}
			if tc.field != "" {
				var response struct {
					Fields map[string]string `json:"fields"`
				}
				if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
					t.Fatal(err)
				}
				if response.Fields[tc.field] == "" {
					t.Fatalf("diagnóstico do campo %s ausente", tc.field)
				}
			}
		})
	}
}

func TestUnexpectedBrowserOriginIsRejected(t *testing.T) {
	handler := New(nil, slog.New(slog.NewTextHandler(io.Discard, nil)), "http://localhost:5173")
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/api/ubs", strings.NewReader(`{}`))
	request.Header.Set("Origin", "http://outro-site.invalid")
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("origem inesperada retornou %d", recorder.Code)
	}
}
