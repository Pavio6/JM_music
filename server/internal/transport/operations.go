package transport

import (
	"github.com/gin-gonic/gin"
	"time"
)

func (h handler) Operations(c *gin.Context, p OperationsParams) {
	rows, total, e := h.ops.Page(c.Request.Context(), p.Section, p.Page)
	out := OperationPage{AsOf: time.Now().UTC().Format(time.RFC3339), Total: total, Rows: make([]OperationRow, len(rows))}
	for i, x := range rows {
		out.Rows[i] = OperationRow{Id: x.ID, Title: x.Title, Detail: x.Detail, Status: x.Status}
	}
	respond(c, 200, out, e)
}
func (h handler) AdminAction(c *gin.Context) {
	var x OperationInput
	if bind(c, &x) {
		respond(c, 204, nil, h.ops.Apply(c.Request.Context(), actor(c).ID, string(x.Action), x.Text, x.Ids))
	}
}
