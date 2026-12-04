package httpapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-sql-driver/mysql"
)

type dispensationItem struct {
	lot      string
	quantity int64
	index    int
}

func dispensationIssues(w http.ResponseWriter, status int, issues map[string]string) {
	respond(w, status, map[string]any{"error": "Confira os dados da dispensação.", "fields": issues})
}

func (h Handler) createDispensation(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 64*1024)
	decoder := json.NewDecoder(r.Body)
	decoder.UseNumber()
	var input map[string]any
	if err := decoder.Decode(&input); err != nil || input == nil {
		respond(w, 400, map[string]string{"error": "Envie um objeto JSON válido de até 64 KB."})
		return
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		respond(w, 400, map[string]string{"error": "Envie apenas um objeto JSON."})
		return
	}
	values := map[string]any{}
	issues := map[string]string{}
	allowed := map[string]bool{"itens": true}
	for _, f := range resources["dispensacoes"].fields {
		// The API supplies the event time when the withdrawal is recorded.
		if f.name == "data_hora" {
			continue
		}
		allowed[f.name] = true
		value, issue := validate(f, input[f.name])
		values[f.name] = value
		if issue != "" {
			issues[f.name] = issue
		}
	}
	for key := range input {
		if !allowed[key] {
			issues[key] = "Campo não permitido."
		}
	}
	rawItems, ok := input["itens"].([]any)
	if !ok || len(rawItems) < 1 || len(rawItems) > 100 {
		issues["itens"] = "Informe entre 1 e 100 lotes para a entrega."
	}
	items := make([]dispensationItem, 0)
	seen := map[string]bool{}
	if ok && len(rawItems) <= 100 {
		for i, raw := range rawItems {
			prefix := fmt.Sprintf("itens.%d.", i)
			item, ok := raw.(map[string]any)
			if !ok {
				issues["itens"] = "Cada item deve informar lote e quantidade entregue."
				continue
			}
			for key := range item {
				if key != "lote_numero_lote" && key != "quantidade_entregue" {
					issues["itens"] = "Os itens aceitam apenas lote e quantidade entregue."
				}
			}
			lot, lotIssue := validate(text("lote_numero_lote", 50), item["lote_numero_lote"])
			quantity, quantityIssue := validate(integer("quantidade_entregue"), item["quantidade_entregue"])
			if lotIssue != "" {
				issues[prefix+"lote_numero_lote"] = lotIssue
			}
			if quantityIssue != "" {
				issues[prefix+"quantidade_entregue"] = quantityIssue
			}
			if lotIssue == "" && quantityIssue == "" {
				id := lot.(string)
				if seen[strings.ToLower(id)] {
					issues[prefix+"lote_numero_lote"] = "Informe cada lote uma única vez e concentre sua quantidade no mesmo item."
				}
				seen[strings.ToLower(id)] = true
				items = append(items, dispensationItem{lot: id, quantity: quantity.(int64), index: i})
			}
		}
	}
	if len(issues) > 0 {
		dispensationIssues(w, 422, issues)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	tx, err := h.db.BeginTx(ctx, nil)
	if err != nil {
		h.failure(w, err)
		return
	}
	defer tx.Rollback()
	var unit int64
	err = tx.QueryRowContext(ctx, "SELECT ubs_codigo FROM FUNCIONARIO WHERE cpf=? FOR SHARE", values["funcionario_cpf"]).Scan(&unit)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			dispensationIssues(w, 422, map[string]string{"funcionario_cpf": "Selecione um funcionário cadastrado."})
		} else {
			h.failure(w, err)
		}
		return
	}
	for _, parent := range []struct{ table, key string }{{"PACIENTE", "cns"}, {"MEDICO", "crm"}} {
		field := strings.ToLower(parent.table) + "_" + parent.key
		var id string
		err = tx.QueryRowContext(ctx, "SELECT `"+parent.key+"` FROM `"+parent.table+"` WHERE `"+parent.key+"`=? FOR SHARE", values[field]).Scan(&id)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				dispensationIssues(w, 422, map[string]string{field: "O cadastro selecionado não existe."})
			} else {
				h.failure(w, err)
			}
			return
		}
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO DISPENSACAO
		(protocolo,data_hora,observacoes,funcionario_cpf,paciente_cns,medico_crm,data_emissao_receita)
		VALUES (?,?,?,?,?,?,?)`, values["protocolo"], time.Now().Format("2006-01-02 15:04:05"), values["observacoes"], values["funcionario_cpf"], values["paciente_cns"], values["medico_crm"], values["data_emissao_receita"])
	if err != nil {
		var dbErr *mysql.MySQLError
		if errors.As(err, &dbErr) && dbErr.Number == 1062 {
			dispensationIssues(w, 409, map[string]string{"protocolo": "Este protocolo já está registrado. Confira o histórico antes de registrar outra entrega."})
		} else {
			h.failure(w, err)
		}
		return
	}
	// Lock lots in a consistent order. Their balances are checked under the lock,
	// so simultaneous withdrawals cannot consume the same stock twice.
	sort.Slice(items, func(i, j int) bool { return strings.ToLower(items[i].lot) < strings.ToLower(items[j].lot) })
	canonicalLots := map[string]bool{}
	for _, item := range items {
		prefix := fmt.Sprintf("itens.%d.", item.index)
		var lot string
		var balance, lotUnit int64
		err = tx.QueryRowContext(ctx, "SELECT numero_lote,quantidade,ubs_codigo FROM LOTE WHERE numero_lote=? FOR UPDATE", item.lot).Scan(&lot, &balance, &lotUnit)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				dispensationIssues(w, 422, map[string]string{prefix + "lote_numero_lote": "O lote selecionado não existe."})
			} else {
				h.failure(w, err)
			}
			return
		}
		// MySQL may match differently spelled identifiers under its collation.
		if canonicalLots[lot] {
			dispensationIssues(w, 422, map[string]string{prefix + "lote_numero_lote": "Este lote já foi informado em outro item."})
			return
		}
		canonicalLots[lot] = true
		if lotUnit != unit {
			dispensationIssues(w, 422, map[string]string{prefix + "lote_numero_lote": "O lote deve pertencer à UBS do funcionário responsável."})
			return
		}
		if balance < item.quantity {
			dispensationIssues(w, 409, map[string]string{prefix + "quantidade_entregue": fmt.Sprintf("Saldo insuficiente no lote %s. Disponível: %d.", lot, balance)})
			return
		}
		result, err := tx.ExecContext(ctx, "UPDATE LOTE SET quantidade=quantidade-? WHERE numero_lote=? AND quantidade>=?", item.quantity, lot, item.quantity)
		if err != nil {
			h.failure(w, err)
			return
		}
		affected, err := result.RowsAffected()
		if err != nil {
			h.failure(w, err)
			return
		}
		if affected != 1 {
			dispensationIssues(w, 409, map[string]string{prefix + "quantidade_entregue": "O saldo do lote mudou. Consulte o estoque e tente novamente."})
			return
		}
		_, err = tx.ExecContext(ctx, "INSERT INTO ITEM_DISPENSACAO (dispensacao_protocolo,lote_numero_lote,quantidade_entregue) VALUES (?,?,?)", values["protocolo"], lot, item.quantity)
		if err != nil {
			h.failure(w, err)
			return
		}
	}
	if err = tx.Commit(); err != nil {
		h.failure(w, err)
		return
	}
	respond(w, 201, map[string]any{"id": values["protocolo"], "message": "Dispensação registrada e estoque atualizado com sucesso."})
}

func (h Handler) dispensationLotOptions(w http.ResponseWriter, r *http.Request) {
	staff, issue := validate(identifier("funcionario_cpf", 11), r.URL.Query().Get("funcionario_cpf"))
	if issue != "" {
		dispensationIssues(w, 422, map[string]string{"funcionario_cpf": issue})
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if utf8.RuneCountInString(q) > 150 {
		respond(w, 400, map[string]string{"error": "Pesquisa muito longa."})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	rows, err := h.db.QueryContext(ctx, `SELECT l.numero_lote AS value,
		CONCAT(s.nome,' · ',l.numero_lote,' · Saldo: ',l.quantidade,' · Validade: ',DATE_FORMAT(l.data_validade,'%d/%m/%Y')) AS label
		FROM LOTE l JOIN SUPRIMENTO s ON s.codigo=l.suprimento_codigo
		JOIN FUNCIONARIO f ON f.ubs_codigo=l.ubs_codigo
		WHERE f.cpf=? AND l.quantidade>0 AND CONCAT_WS(' ',l.numero_lote,s.nome,s.formato) LIKE ?
		ORDER BY s.nome,l.data_validade,l.numero_lote LIMIT 51`, staff, "%"+q+"%")
	if err != nil {
		h.failure(w, err)
		return
	}
	data, err := readRows(rows)
	if err != nil {
		h.failure(w, err)
		return
	}
	more := len(data) > 50
	if more {
		data = data[:50]
	}
	respond(w, 200, map[string]any{"data": data, "more": more})
}
