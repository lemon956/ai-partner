package companion

import (
	"context"
	"database/sql"
	"net/http"
)

type clientMessageKey struct{}

// 通过客户端消息标识找回已接收的轮次，帮助客户端区分网络断线与服务端从未收到消息。
func (s *Server) messageReceipt(w http.ResponseWriter, r *http.Request) error {
	if e := s.requireConversation(r.Context(), r.PathValue("id")); e != nil {
		return e
	}
	var id string
	e := s.Store.db.QueryRowContext(r.Context(), "SELECT message_id FROM client_message_receipts WHERE conversation_id=$1 AND client_id=$2", r.PathValue("id"), r.PathValue("client")).Scan(&id)
	if e == sql.ErrNoRows {
		return httpError{404, "尚无消息接收记录"}
	}
	if e != nil {
		return e
	}
	writeJSON(w, 200, map[string]any{"accepted": true, "message_id": id})
	return nil
}
func withClientMessage(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, clientMessageKey{}, id)
}
