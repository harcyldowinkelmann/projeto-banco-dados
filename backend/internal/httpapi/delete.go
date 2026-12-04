package httpapi

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"time"
)

func (h Handler) remove(w http.ResponseWriter, r *http.Request) {
	cfg, ok := h.resource(w, r)
	if !ok {
		return
	}
	if cfg.readOnly {
		respond(w, 405, map[string]string{"error": "Esta operação não permite excluir dispensações registradas."})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	tx, err := h.db.BeginTx(ctx, nil)
	if err != nil {
		h.failure(w, err)
		return
	}
	defer tx.Rollback()
	var existing any
	if err = tx.QueryRowContext(ctx, "SELECT `"+cfg.key+"` FROM `"+cfg.table+"` WHERE `"+cfg.key+"`=? FOR UPDATE", r.PathValue("id")).Scan(&existing); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			respond(w, 404, map[string]string{"error": "Registro não encontrado."})
		} else {
			h.failure(w, err)
		}
		return
	}
	for _, c := range cfg.contacts {
		if _, err = tx.ExecContext(ctx, "DELETE FROM `"+c.table+"` WHERE `"+c.owner+"`=?", r.PathValue("id")); err != nil {
			h.failure(w, err)
			return
		}
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM `"+cfg.table+"` WHERE `"+cfg.key+"`=?", r.PathValue("id")); err != nil {
		h.failure(w, err)
		return
	}
	if err = tx.Commit(); err != nil {
		h.failure(w, err)
		return
	}
	respond(w, 200, map[string]string{"message": "Cadastro excluído com sucesso."})
}
