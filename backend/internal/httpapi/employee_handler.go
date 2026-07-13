package httpapi

import (
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"vip-system/internal/models"
)

type EmployeeHandler struct {
	deps Dependencies
}

func NewEmployeeHandler(deps Dependencies) *EmployeeHandler { return &EmployeeHandler{deps: deps} }

func (h *EmployeeHandler) List(c *gin.Context) {
	var rows []models.Employee
	_ = h.deps.DB.Order("is_active DESC, id DESC").Find(&rows).Error
	OK(c, gin.H{"list": rows})
}

type employeeUpsertReq struct {
	Name         string  `json:"name"`
	Phone        string  `json:"phone"`
	Position     string  `json:"position"`
	JoinedAt     string  `json:"joined_at"` // RFC3339 可空
	UserID       *uint64 `json:"user_id"`
	TechnicianID *uint64 `json:"technician_id"`
	IsActive     *bool   `json:"is_active"`
	Note         string  `json:"note"`
}

func parseOptionalRFC3339(s string) (*time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (h *EmployeeHandler) Create(c *gin.Context) {
	var req employeeUpsertReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		Fail(c, CodeBadRequest, "name 不能为空")
		return
	}
	joinedAt, err := parseOptionalRFC3339(req.JoinedAt)
	if err != nil {
		Fail(c, CodeBadRequest, "joined_at 格式错误（RFC3339）")
		return
	}
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	row := models.Employee{
		Name:         name,
		Phone:        strings.TrimSpace(req.Phone),
		Position:     strings.TrimSpace(req.Position),
		JoinedAt:     joinedAt,
		UserID:       req.UserID,
		TechnicianID: req.TechnicianID,
		IsActive:     active,
		Note:         strings.TrimSpace(req.Note),
	}
	if err := h.deps.DB.Create(&row).Error; err != nil {
		Fail(c, CodeInternal, "创建失败")
		return
	}
	OK(c, row)
}

func (h *EmployeeHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var req employeeUpsertReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	updates := map[string]any{}
	if strings.TrimSpace(req.Name) != "" {
		updates["name"] = strings.TrimSpace(req.Name)
	}
	updates["phone"] = strings.TrimSpace(req.Phone)
	updates["position"] = strings.TrimSpace(req.Position)
	if req.JoinedAt != "" {
		t, err := parseOptionalRFC3339(req.JoinedAt)
		if err != nil {
			Fail(c, CodeBadRequest, "joined_at 格式错误（RFC3339）")
			return
		}
		updates["joined_at"] = t
	}
	if req.UserID != nil {
		updates["user_id"] = req.UserID
	}
	if req.TechnicianID != nil {
		updates["technician_id"] = req.TechnicianID
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	updates["note"] = strings.TrimSpace(req.Note)
	if err := h.deps.DB.Model(&models.Employee{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		Fail(c, CodeInternal, "更新失败")
		return
	}
	OK(c, gin.H{"ok": true})
}
