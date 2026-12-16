package yellowcard

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/artsgoz/artsgoz-backend/internal/audit"
	"github.com/artsgoz/artsgoz-backend/internal/server"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service  *Service
	auditSvc *audit.Service
}

func NewHandler(service *Service, auditSvc ...*audit.Service) *Handler {
	var a *audit.Service
	if len(auditSvc) > 0 {
		a = auditSvc[0]
	}
	return &Handler{service: service, auditSvc: a}
}

// --- Student handlers ---

func (h *Handler) Prefill(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	res, err := h.service.PrefillFromTracking(c.Request.Context(), actor.UserID, c.DefaultQuery("card_type", CardTypeYellow))
	if err != nil {
		writeServiceError(c, err, "failed to prefill yellow card")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": res})
}

func (h *Handler) ListMine(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	page, limit := parsePaging(c)
	res, err := h.service.ListMyRequests(c.Request.Context(), actor.UserID, page, limit)
	if err != nil {
		writeServiceError(c, err, "failed to list yellow card requests")
		return
	}
	writePagedJSON(c, res.Items, nil, res.Page, res.Limit, res.Total, res.TotalPages)
}

func (h *Handler) GetMine(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	res, err := h.service.GetMyRequest(c.Request.Context(), actor.UserID, c.Param("id"))
	if err != nil {
		writeServiceError(c, err, "failed to load yellow card request")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": res})
}

func (h *Handler) Create(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	var req CreateRequestInput
	if err := c.ShouldBindJSON(&req); err != nil {
		server.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid request payload")
		return
	}
	item, err := h.service.CreateRequest(c.Request.Context(), actor, req)
	if err != nil {
		writeServiceError(c, err, "failed to create yellow card request")
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "data": item})
}

func (h *Handler) UpdateMine(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	var req UpdateRequestInput
	if err := c.ShouldBindJSON(&req); err != nil {
		server.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid request payload")
		return
	}
	item, err := h.service.UpdateMyRequest(c.Request.Context(), actor.UserID, c.Param("id"), req)
	if err != nil {
		writeServiceError(c, err, "failed to update yellow card request")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": item})
}

func (h *Handler) SubmitMine(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	item, err := h.service.SubmitMyRequest(c.Request.Context(), actor, c.Param("id"))
	if err != nil {
		writeServiceError(c, err, "failed to submit yellow card request")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": item})
}

// --- Admin handlers ---

func (h *Handler) ListAdmin(c *gin.Context) {
	page, limit := parsePaging(c)
	res, err := h.service.ListAdminRequests(c.Request.Context(), ListFilter{
		Tab:          c.DefaultQuery("tab", "pending"),
		Status:       c.Query("status"),
		CardType:     c.Query("card_type"),
		DepartmentID: c.Query("department_id"),
		Query:        c.Query("q"),
		Sort:         c.DefaultQuery("sort", "newest"),
		Page:         page,
		Limit:        limit,
	})
	if err != nil {
		writeServiceError(c, err, "failed to list yellow card requests")
		return
	}
	writePagedJSON(c, res.Items, res.Counts, res.Page, res.Limit, res.Total, res.TotalPages)
}

func (h *Handler) GetAdmin(c *gin.Context) {
	res, err := h.service.GetAdminRequest(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeServiceError(c, err, "failed to load yellow card request")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": res})
}

func (h *Handler) ApproveAdmin(c *gin.Context) {
	item, err := h.service.ApproveRequest(c.Request.Context(), c.Param("id"), actorFromContext(c))
	if err != nil {
		writeServiceError(c, err, "failed to approve yellow card request")
		return
	}
	audit.RecordFromContext(
		c, h.auditSvc,
		fmt.Sprintf("อนุมัติใบ%sคำขอที่ %d", cardTypeThai(item.CardType), item.RequestNo),
		"yellow_card", item.ID, item.StudentSnapshot.Name, "approved",
	)
	c.JSON(http.StatusOK, gin.H{"success": true, "data": item})
}

func (h *Handler) RejectAdmin(c *gin.Context) {
	var req RejectInput
	if err := c.ShouldBindJSON(&req); err != nil {
		server.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid request payload")
		return
	}
	item, err := h.service.RejectRequest(c.Request.Context(), c.Param("id"), actorFromContext(c), req)
	if err != nil {
		writeServiceError(c, err, "failed to reject yellow card request")
		return
	}
	audit.RecordFromContext(
		c, h.auditSvc,
		fmt.Sprintf("ส่งกลับแก้ไขใบ%sคำขอที่ %d", cardTypeThai(item.CardType), item.RequestNo),
		"yellow_card", item.ID, formatRejectionDetail(item), "denied",
	)
	c.JSON(http.StatusOK, gin.H{"success": true, "data": item})
}

func (h *Handler) UpdateRejectionAdmin(c *gin.Context) {
	var req RejectInput
	if err := c.ShouldBindJSON(&req); err != nil {
		server.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid request payload")
		return
	}
	item, err := h.service.UpdateRejection(c.Request.Context(), c.Param("id"), actorFromContext(c), req)
	if err != nil {
		writeServiceError(c, err, "failed to update rejection reason")
		return
	}
	audit.RecordFromContext(
		c, h.auditSvc,
		fmt.Sprintf("แก้ไขเหตุผลไม่อนุมัติใบ%sคำขอที่ %d", cardTypeThai(item.CardType), item.RequestNo),
		"yellow_card", item.ID, formatRejectionDetail(item), "denied",
	)
	c.JSON(http.StatusOK, gin.H{"success": true, "data": item})
}

func (h *Handler) ListAdminLogs(c *gin.Context) {
	page, limit := parsePaging(c)
	res, err := h.service.ListLogs(c.Request.Context(), c.Query("request_id"), page, limit)
	if err != nil {
		writeServiceError(c, err, "failed to list yellow card logs")
		return
	}
	writePagedJSON(c, res.Items, nil, res.Page, res.Limit, res.Total, res.TotalPages)
}

// --- Advisor handlers ---

func (h *Handler) ListAdvisor(c *gin.Context) {
	page, limit := parsePaging(c)
	res, err := h.service.ListAdvisorRequests(c.Request.Context(), actorFromContext(c), ListFilter{
		Status:   c.Query("status"),
		CardType: c.Query("card_type"),
		Query:    c.Query("q"),
		Sort:     c.DefaultQuery("sort", "newest"),
		Page:     page,
		Limit:    limit,
	})
	if err != nil {
		writeServiceError(c, err, "failed to list advisor yellow card requests")
		return
	}
	writePagedJSON(c, res.Items, res.Counts, res.Page, res.Limit, res.Total, res.TotalPages)
}

func (h *Handler) ApproveAdvisor(c *gin.Context) {
	item, err := h.service.AdvisorApprove(c.Request.Context(), actorFromContext(c), c.Param("id"))
	if err != nil {
		writeServiceError(c, err, "failed to approve yellow card request as advisor")
		return
	}
	audit.RecordFromContext(
		c, h.auditSvc,
		fmt.Sprintf("อาจารย์ที่ปรึกษาอนุมัติใบ%sคำขอที่ %d", cardTypeThai(item.CardType), item.RequestNo),
		"yellow_card", item.ID, item.StudentSnapshot.Name, "approved",
	)
	c.JSON(http.StatusOK, gin.H{"success": true, "data": item})
}

func (h *Handler) ApproveAdvisorBatch(c *gin.Context) {
	var req BatchApproveInput
	if err := c.ShouldBindJSON(&req); err != nil {
		server.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid request payload")
		return
	}
	res, err := h.service.AdvisorApproveBatch(c.Request.Context(), actorFromContext(c), req.IDs)
	if err != nil {
		writeServiceError(c, err, "failed to batch approve yellow card requests")
		return
	}
	if len(res.ApprovedIDs) > 0 {
		audit.RecordFromContext(
			c, h.auditSvc,
			fmt.Sprintf("อาจารย์ที่ปรึกษาอนุมัติคำขอแบบกลุ่ม (%d รายการ)", len(res.ApprovedIDs)),
			"yellow_card", fmt.Sprintf("batch:%d", len(res.ApprovedIDs)), strings.Join(res.ApprovedIDs, ","), "approved",
		)
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": res})
}

// --- Shared handler helpers ---

func requireActor(c *gin.Context) (ActorInfo, bool) {
	actor := actorFromContext(c)
	if actor.UserID == "" {
		server.WriteError(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return actor, false
	}
	return actor, true
}

func actorFromContext(c *gin.Context) ActorInfo {
	role := strings.TrimSpace(c.GetString("user_role"))
	if role == "" {
		role = strings.TrimSpace(c.GetString("role"))
	}
	return ActorInfo{
		UserID: server.UserID(c),
		Name:   strings.TrimSpace(c.GetString("username")),
		Role:   role,
	}
}

func parsePaging(c *gin.Context) (int, int) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	return page, limit
}

func writePagedJSON(c *gin.Context, data any, counts *TabCounts, page, limit int, total int64, totalPages int) {
	body := gin.H{
		"success": true,
		"data":    data,
		"meta": gin.H{
			"page":        page,
			"limit":       limit,
			"total":       total,
			"total_pages": totalPages,
		},
	}
	if counts != nil {
		body["counts"] = counts
	}
	c.JSON(http.StatusOK, body)
}

func formatRejectionDetail(item *YellowCardRequest) string {
	detail := strings.Join(item.RejectionTags, ", ")
	if item.RejectionNote != "" {
		if detail != "" {
			detail += ": "
		}
		detail += item.RejectionNote
	}
	return detail
}

func cardTypeThai(cardType string) string {
	if cardType == CardTypeBlue {
		return "ฟ้า"
	}
	return "เหลือง"
}

func writeServiceError(c *gin.Context, err error, fallback string) {
	switch {
	case errors.Is(err, ErrValidation):
		server.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", err.Error())
	case errors.Is(err, ErrForbidden):
		server.WriteError(c, http.StatusForbidden, "FORBIDDEN", err.Error())
	case errors.Is(err, ErrNotFound):
		server.WriteError(c, http.StatusNotFound, "NOT_FOUND", err.Error())
	case errors.Is(err, ErrInvalidState):
		server.WriteError(c, http.StatusConflict, "CONFLICT", err.Error())
	default:
		server.WriteError(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", fallback)
	}
}
