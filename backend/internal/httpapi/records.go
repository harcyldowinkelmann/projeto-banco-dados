package httpapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/mail"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
)

func columns(cfg resource) string {
	parts := make([]string, 0, len(cfg.fields))
	for _, f := range cfg.fields {
		if f.kind != "password" {
			parts = append(parts, "t.`"+f.name+"`")
		}
	}
	return strings.Join(parts, ",") + cfg.extra
}

func readRows(rows *sql.Rows) ([]map[string]any, error) {
	defer rows.Close()
	names, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	result := make([]map[string]any, 0)
	for rows.Next() {
		values := make([]any, len(names))
		pointers := make([]any, len(names))
		for i := range values {
			pointers[i] = &values[i]
		}
		if err := rows.Scan(pointers...); err != nil {
			return nil, err
		}
		record := map[string]any{}
		for i, name := range names {
			switch v := values[i].(type) {
			case []byte:
				record[name] = string(v)
			case time.Time:
				if name == "data_hora" {
					record[name] = v.Format("2006-01-02T15:04:05")
				} else {
					record[name] = v.Format("2006-01-02")
				}
			default:
				record[name] = v
			}
		}
		result = append(result, record)
	}
	return result, rows.Err()
}

func (h Handler) resource(w http.ResponseWriter, r *http.Request) (resource, bool) {
	cfg, ok := resources[r.PathValue("resource")]
	if !ok {
		respond(w, 404, map[string]string{"error": "Cadastro não encontrado."})
	}
	return cfg, ok
}

func (h Handler) failure(w http.ResponseWriter, err error) {
	h.logger.Error("operação no banco", "error", err)
	var dbErr *mysql.MySQLError
	if errors.As(err, &dbErr) {
		switch dbErr.Number {
		case 1451:
			respond(w, 409, map[string]string{"error": "Não foi possível alterar ou excluir: este registro está vinculado a outros dados."})
			return
		case 1062:
			respond(w, 409, map[string]string{"error": "Já existe um registro com esse identificador, CPF ou login."})
			return
		case 1452:
			respond(w, 422, map[string]string{"error": "Um dos cadastros relacionados não existe. Confira os vínculos selecionados."})
			return
		}
	}
	respond(w, 503, map[string]string{"error": "Não foi possível acessar os dados. Tente novamente."})
}

func (h Handler) list(w http.ResponseWriter, r *http.Request) {
	cfg, ok := h.resource(w, r)
	if !ok {
		return
	}
	page := 1
	limit := 20
	for key, target := range map[string]*int{"page": &page, "limit": &limit} {
		if raw := r.URL.Query().Get(key); raw != "" {
			n, e := strconv.Atoi(raw)
			if e != nil || n < 1 || n > 1000000 {
				respond(w, 400, map[string]string{"error": "Paginação inválida."})
				return
			}
			*target = n
		}
	}
	if limit > 100 {
		limit = 100
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if utf8.RuneCountInString(q) > 150 {
		respond(w, 400, map[string]string{"error": "A pesquisa deve ter até 150 caracteres."})
		return
	}
	where := ""
	args := []any{}
	if q != "" {
		where = " WHERE CONCAT_WS(' '," + cfg.search + ") LIKE ?"
		args = append(args, "%"+q+"%")
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	var total int64
	if err := h.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM `"+cfg.table+"` t"+cfg.joins+where, args...).Scan(&total); err != nil {
		h.failure(w, err)
		return
	}
	args = append(args, limit, (page-1)*limit)
	order := "t.`" + cfg.label + "`,t.`" + cfg.key + "`"
	if cfg.readOnly {
		order = "t.data_hora DESC,t.protocolo DESC"
	}
	rows, err := h.db.QueryContext(ctx, "SELECT "+columns(cfg)+" FROM `"+cfg.table+"` t"+cfg.joins+where+" ORDER BY "+order+" LIMIT ? OFFSET ?", args...)
	if err != nil {
		h.failure(w, err)
		return
	}
	data, err := readRows(rows)
	if err != nil {
		h.failure(w, err)
		return
	}
	respond(w, 200, map[string]any{"data": data, "total": total, "page": page, "limit": limit})
}

func (h Handler) options(w http.ResponseWriter, r *http.Request) {
	if r.PathValue("resource") == "lotes" && r.URL.Query().Has("funcionario_cpf") {
		h.dispensationLotOptions(w, r)
		return
	}
	cfg, ok := h.resource(w, r)
	if !ok {
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if utf8.RuneCountInString(q) > 150 {
		respond(w, 400, map[string]string{"error": "Pesquisa muito longa."})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	rows, err := h.db.QueryContext(ctx, "SELECT t.`"+cfg.key+"` AS value, CONCAT(t.`"+cfg.label+"`, ' · ',t.`"+cfg.key+"`) AS label FROM `"+cfg.table+"` t WHERE CONCAT_WS(' ',t.`"+cfg.key+"`,t.`"+cfg.label+"`) LIKE ? ORDER BY t.`"+cfg.label+"`,t.`"+cfg.key+"` LIMIT 51", "%"+q+"%")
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

func (h Handler) detail(w http.ResponseWriter, r *http.Request) {
	cfg, ok := h.resource(w, r)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	rows, err := h.db.QueryContext(ctx, "SELECT "+columns(cfg)+" FROM `"+cfg.table+"` t"+cfg.joins+" WHERE t.`"+cfg.key+"`=?", r.PathValue("id"))
	if err != nil {
		h.failure(w, err)
		return
	}
	data, err := readRows(rows)
	if err != nil {
		h.failure(w, err)
		return
	}
	if len(data) == 0 {
		respond(w, 404, map[string]string{"error": "Registro não encontrado."})
		return
	}
	record := data[0]
	for _, c := range cfg.contacts {
		rows, err := h.db.QueryContext(ctx, "SELECT `"+c.column+"` AS value FROM `"+c.table+"` WHERE `"+c.owner+"`=? ORDER BY `"+c.column+"`", r.PathValue("id"))
		if err != nil {
			h.failure(w, err)
			return
		}
		contacts, err := readRows(rows)
		if err != nil {
			h.failure(w, err)
			return
		}
		values := make([]any, 0, len(contacts))
		for _, item := range contacts {
			values = append(values, item["value"])
		}
		record[c.key] = values
	}
	if cfg.readOnly {
		rows, err := h.db.QueryContext(ctx, `SELECT i.lote_numero_lote, i.quantidade_entregue, s.nome AS suprimento_nome, s.formato FROM ITEM_DISPENSACAO i JOIN LOTE l ON l.numero_lote=i.lote_numero_lote JOIN SUPRIMENTO s ON s.codigo=l.suprimento_codigo WHERE i.dispensacao_protocolo=? ORDER BY i.lote_numero_lote`, r.PathValue("id"))
		if err != nil {
			h.failure(w, err)
			return
		}
		items, err := readRows(rows)
		if err != nil {
			h.failure(w, err)
			return
		}
		record["itens"] = items
	}
	respond(w, 200, record)
}

func (h Handler) create(w http.ResponseWriter, r *http.Request) {
	h.save(w, r, false)
}

func (h Handler) update(w http.ResponseWriter, r *http.Request) {
	h.save(w, r, true)
}

func (h Handler) save(w http.ResponseWriter, r *http.Request, updating bool) {
	cfg, ok := h.resource(w, r)
	if !ok {
		return
	}
	if cfg.readOnly {
		message := "Use a operação de registro de dispensação para movimentar o estoque."
		if updating {
			message = "Esta operação não permite alterar dispensações registradas."
		}
		respond(w, 405, map[string]string{"error": message})
		return
	}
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
	allowed := map[string]bool{}
	for _, f := range cfg.fields {
		allowed[f.name] = true
		if updating && f.kind == "password" && (input[f.name] == nil || input[f.name] == "") {
			continue
		}
		v, issue := validate(f, input[f.name])
		if issue != "" {
			issues[f.name] = issue
		}
		values[f.name] = v
	}
	contactValues := map[string][]string{}
	for _, c := range cfg.contacts {
		allowed[c.key] = true
		list, issue := validateContact(c, input[c.key])
		if issue != "" {
			issues[c.key] = issue
		}
		contactValues[c.key] = list
	}
	for key := range input {
		if !allowed[key] {
			issues[key] = "Campo não permitido."
		}
	}
	if cfg.table == "LOTE" && len(issues) == 0 && values["data_fabricacao"].(string) > values["data_validade"].(string) {
		issues["data_validade"] = "A validade deve ser igual ou posterior à fabricação."
	}
	if cfg.table == "PACIENTE" && len(issues) == 0 && values["data_nascimento"].(string) > time.Now().Format("2006-01-02") {
		issues["data_nascimento"] = "A data de nascimento não pode estar no futuro."
	}
	if len(issues) > 0 {
		respond(w, 422, map[string]any{"error": "Confira os campos informados.", "fields": issues})
		return
	}
	if password, present := values["senha"]; cfg.table == "FUNCIONARIO" && present {
		hash, err := bcrypt.GenerateFromPassword([]byte(password.(string)), bcrypt.DefaultCost)
		if err != nil {
			h.failure(w, err)
			return
		}
		values["senha_hash"] = string(hash)
		delete(values, "senha")
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	tx, err := h.db.BeginTx(ctx, nil)
	if err != nil {
		h.failure(w, err)
		return
	}
	defer tx.Rollback()
	if updating {
		var existing any
		if err = tx.QueryRowContext(ctx, "SELECT `"+cfg.key+"` FROM `"+cfg.table+"` WHERE `"+cfg.key+"`=? FOR UPDATE", r.PathValue("id")).Scan(&existing); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				respond(w, 404, map[string]string{"error": "Registro não encontrado."})
			} else {
				h.failure(w, err)
			}
			return
		}
		// Replace only the record's own multivalued attributes. Other relationships
		// remain protected by the existing foreign keys (NO ACTION).
		for _, c := range cfg.contacts {
			if _, err = tx.ExecContext(ctx, "DELETE FROM `"+c.table+"` WHERE `"+c.owner+"`=?", r.PathValue("id")); err != nil {
				h.failure(w, err)
				return
			}
		}
	}
	names := []string{}
	markers := []string{}
	assignments := []string{}
	args := []any{}
	for _, f := range cfg.fields {
		name := f.name
		if f.kind == "password" {
			name = "senha_hash"
		}
		if _, present := values[name]; !present {
			continue
		}
		names = append(names, "`"+name+"`")
		markers = append(markers, "?")
		assignments = append(assignments, "`"+name+"`=?")
		args = append(args, values[name])
	}
	query := "INSERT INTO `" + cfg.table + "` (" + strings.Join(names, ",") + ") VALUES (" + strings.Join(markers, ",") + ")"
	if updating {
		query = "UPDATE `" + cfg.table + "` SET " + strings.Join(assignments, ",") + " WHERE `" + cfg.key + "`=?"
		args = append(args, r.PathValue("id"))
	}
	if _, err = tx.ExecContext(ctx, query, args...); err != nil {
		h.failure(w, err)
		return
	}
	for _, c := range cfg.contacts {
		for _, v := range contactValues[c.key] {
			if _, err = tx.ExecContext(ctx, "INSERT INTO `"+c.table+"` (`"+c.owner+"`,`"+c.column+"`) VALUES (?,?)", values[cfg.key], v); err != nil {
				h.failure(w, err)
				return
			}
		}
	}
	if err = tx.Commit(); err != nil {
		h.failure(w, err)
		return
	}
	if updating {
		respond(w, 200, map[string]any{"id": values[cfg.key], "message": "Cadastro atualizado com sucesso."})
	} else {
		respond(w, 201, map[string]any{"id": values[cfg.key], "message": "Cadastro realizado com sucesso."})
	}
}

func validate(f field, raw any) (any, string) {
	if raw == nil && f.optional {
		return nil, ""
	}
	if f.kind == "integer" || f.kind == "quantity" {
		n, ok := raw.(json.Number)
		if !ok {
			return nil, "Informe um número inteiro."
		}
		value, err := n.Int64()
		min := int64(1)
		if f.kind == "quantity" {
			min = 0
		}
		if err != nil || value < min || value > 2147483647 {
			return nil, fmt.Sprintf("Informe um inteiro entre %d e 2147483647.", min)
		}
		return value, ""
	}
	value, ok := raw.(string)
	if !ok {
		return nil, "Informe um texto válido."
	}
	if f.kind != "password" {
		value = strings.TrimSpace(value)
	}
	if value == "" {
		if f.optional {
			return nil, ""
		}
		return nil, "Campo obrigatório."
	}
	if f.kind == "digits" {
		value = strings.NewReplacer(".", "", "-", "", "/", "", " ", "").Replace(value)
		for _, r := range value {
			if r < '0' || r > '9' {
				return nil, "Informe apenas dígitos."
			}
		}
		if len(value) != f.max {
			return nil, fmt.Sprintf("Informe exatamente %d dígitos.", f.max)
		}
	}
	if f.max > 0 && utf8.RuneCountInString(value) > f.max {
		return nil, fmt.Sprintf("Use até %d caracteres.", f.max)
	}
	if f.kind == "date" {
		if _, err := time.Parse("2006-01-02", value); err != nil || len(value) != 10 {
			return nil, "Informe uma data válida."
		}
	}
	if f.kind == "state" {
		value = strings.ToUpper(value)
		valid := ",AC,AL,AP,AM,BA,CE,DF,ES,GO,MA,MT,MS,MG,PA,PB,PR,PE,PI,RJ,RN,RS,RO,RR,SC,SP,SE,TO,"
		if len(value) != 2 || !strings.Contains(valid, ","+value+",") {
			return nil, "Informe uma UF válida."
		}
	}
	if f.kind == "supplyType" && value != "Medicamento" && value != "Material" {
		return nil, "Selecione Medicamento ou Material."
	}
	if f.kind == "password" && (len(value) < 8 || len(value) > 72) {
		return nil, "A senha deve ter entre 8 e 72 bytes."
	}
	return value, ""
}

func validateContact(c contact, raw any) ([]string, string) {
	if raw == nil {
		return []string{}, ""
	}
	items, ok := raw.([]any)
	if !ok || len(items) > 50 {
		return nil, "Informe uma lista de até 50 valores."
	}
	values := []string{}
	seen := map[string]bool{}
	max := 20
	if c.column == "email" {
		max = 254
	}
	if c.column == "especialidade" {
		max = 100
	}
	for _, item := range items {
		v, ok := item.(string)
		if !ok {
			return nil, "Informe textos válidos."
		}
		v = strings.TrimSpace(v)
		if v == "" || utf8.RuneCountInString(v) > max {
			return nil, fmt.Sprintf("Cada valor deve ter entre 1 e %d caracteres.", max)
		}
		if c.column == "email" {
			parsed, err := mail.ParseAddress(v)
			if err != nil || parsed.Address != v {
				return nil, "Informe e-mails válidos, um por linha."
			}
			v = strings.ToLower(v)
		}
		if c.column == "telefone" {
			digits := strings.NewReplacer("+", "", "(", "", ")", "", "-", "", " ", "", ".", "").Replace(v)
			if len(digits) < 8 || len(digits) > 15 {
				return nil, "Informe telefones com 8 a 15 dígitos."
			}
			for _, ch := range digits {
				if ch < '0' || ch > '9' {
					return nil, "Informe telefones válidos."
				}
			}
			v = digits
		}
		if seen[v] {
			return nil, "Remova os valores repetidos."
		}
		seen[v] = true
		values = append(values, v)
	}
	return values, ""
}
