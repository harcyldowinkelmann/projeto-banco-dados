package httpapi

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"projeto-banco-de-dados-ufgd/backend/internal/config"
	"projeto-banco-de-dados-ufgd/backend/internal/database"
)

func TestMySQLRegistrations(t *testing.T) {
	name := os.Getenv("TEST_DB_NAME")
	if name == "" {
		t.Skip("requer banco isolado de integração")
	}
	if !strings.HasPrefix(name, "ubs_aulas11_check_") {
		t.Fatal("o teste só pode usar um banco isolado com o prefixo ubs_aulas11_check_")
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	cfg.DBName = name
	db, err := database.Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	handler := New(db, slog.New(slog.NewTextHandler(io.Discard, nil)), "http://localhost:5173")
	invoke := func(method, path, body string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		handler.ServeHTTP(rec, req)
		return rec
	}
	fixtures := []struct{ resource, id, body string }{
		{"ubs", "101", `{"codigo":101,"nome":"Unidade de integração","horario_func":"07:00 às 17:00","rua":"Rua de teste","numero":"1","bairro":"Centro","cidade":"Dourados","estado":"MS","cep":"79800000","telefones":["6730009000","67999990000"]}`},
		{"suprimentos", "101", `{"codigo":101,"nome":"Material de integração","tipo":"Material","formato":"Unidade"}`},
		{"fornecedores", "90000000000101", `{"cnpj":"90000000000101","razao_social":"Fornecedor de integração","emails":["integracao@example.com"],"telefones":["6730009001"]}`},
		{"funcionarios", "90000000101", `{"cpf":"90000000101","nome":"Funcionário de integração","cargo":"Atendente","login":"integracao.aulas11","senha":"SenhaDeTeste123","ubs_codigo":101,"data_contratacao":"2026-01-01","emails":["funcionario@example.com"]}`},
		{"medicos", "TESTE%2FMS", `{"crm":"TESTE/MS","nome":"Médico de integração","especialidades":["Clínica Médica","Pediatria"],"emails":["medico@example.com"]}`},
		{"pacientes", "800000000000101", `{"cns":"800000000000101","cpf":"80000000101","nome":"Paciente de integração","data_nascimento":"1990-01-01","rua":"Rua de teste","numero":"1","bairro":"Centro","cidade":"Dourados","estado":"MS","cep":"79800000","emails":["paciente@example.com"]}`},
		{"lotes", "TESTE-101", `{"numero_lote":"TESTE-101","quantidade":0,"data_fabricacao":"2026-01-01","data_validade":"2026-12-31","ubs_codigo":101,"suprimento_codigo":101,"fornecedor_cnpj":"90000000000101"}`},
	}
	for _, fixture := range fixtures {
		t.Run(fixture.resource, func(t *testing.T) {
			result := invoke("POST", "/api/"+fixture.resource, fixture.body)
			if result.Code != 201 {
				t.Fatalf("cadastro: %d %s", result.Code, result.Body.String())
			}
			detail := invoke("GET", "/api/"+fixture.resource+"/"+fixture.id, "")
			if detail.Code != 200 {
				t.Fatalf("detalhe: %d %s", detail.Code, detail.Body.String())
			}
			if strings.Contains(detail.Body.String(), "senha") {
				t.Fatal("senha exposta no detalhe")
			}
			duplicate := invoke("POST", "/api/"+fixture.resource, fixture.body)
			if duplicate.Code != 409 {
				t.Fatalf("duplicado retornou %d", duplicate.Code)
			}
			list := invoke("GET", "/api/"+fixture.resource+"?q=integra&limit=2", "")
			if list.Code != 200 {
				t.Fatalf("pesquisa: %s", list.Body.String())
			}
		})
	}
	// Confirma contatos múltiplos e os relacionamentos consultados após o commit.
	physician := invoke("GET", "/api/medicos/TESTE%2FMS", "")
	var detail map[string]any
	if err := json.Unmarshal(physician.Body.Bytes(), &detail); err != nil {
		t.Fatal(err)
	}
	if len(detail["especialidades"].([]any)) != 2 {
		t.Fatal("especialidades não persistiram")
	}
	employee := invoke("GET", "/api/funcionarios/90000000101", "")
	if !strings.Contains(employee.Body.String(), "Unidade de integração") {
		t.Fatal("vínculo com UBS ausente")
	}
	var hash string
	if err := db.QueryRow("SELECT senha_hash FROM FUNCIONARIO WHERE cpf=?", "90000000101").Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hash, "$2a$") {
		t.Fatal("senha sem bcrypt")
	}
	history := invoke("GET", "/api/dispensacoes/DSP001", "")
	if history.Code != 200 || !strings.Contains(history.Body.String(), "Paracetamol") {
		t.Fatalf("itens do histórico: %s", history.Body.String())
	}
	// Um fornecedor inexistente não pode deixar um lote parcialmente criado.
	bad := invoke("POST", "/api/lotes", `{"numero_lote":"TESTE-FK","quantidade":1,"data_fabricacao":"2026-01-01","data_validade":"2027-01-01","ubs_codigo":101,"suprimento_codigo":101,"fornecedor_cnpj":"99999999999999"}`)
	if bad.Code != 422 {
		t.Fatalf("vínculo inválido: %d %s", bad.Code, bad.Body.String())
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM LOTE WHERE numero_lote='TESTE-FK'").Scan(&count); err != nil || count != 0 {
		t.Fatal("gravação parcial após falha")
	}
	for _, resource := range []string{"ubs", "funcionarios", "suprimentos", "fornecedores", "lotes", "medicos", "pacientes", "dispensacoes"} {
		result := invoke("GET", "/api/"+resource+"?limit=3&page=2", "")
		if result.Code != 200 {
			t.Fatal(fmt.Sprintf("listagem %s: %s", resource, result.Body.String()))
		}
	}
}
