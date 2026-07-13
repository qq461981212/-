package httpapi

import (
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"vip-system/internal/models"
)

// SchedulingHandler 排班/工位/班次模板
type SchedulingHandler struct {
	deps Dependencies
}

func NewSchedulingHandler(deps Dependencies) *SchedulingHandler {
	return &SchedulingHandler{deps: deps}
}

// ---------- 工位 ----------

func (h *SchedulingHandler) ListWorkstations(c *gin.Context) {
	var rows []models.Workstation
	if err := h.deps.DB.Order("id DESC").Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}
	OK(c, gin.H{"list": rows})
}

type workstationReq struct {
	Name     string `json:"name"`
	Room     string `json:"room"`
	IsActive *bool  `json:"is_active"`
}

func (h *SchedulingHandler) CreateWorkstation(c *gin.Context) {
	var req workstationReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		Fail(c, CodeBadRequest, "name 不能为空")
		return
	}
	row := models.Workstation{Name: strings.TrimSpace(req.Name), Room: strings.TrimSpace(req.Room), IsActive: true}
	if req.IsActive != nil {
		row.IsActive = *req.IsActive
	}
	if err := h.deps.DB.Create(&row).Error; err != nil {
		Fail(c, CodeInternal, "创建失败")
		return
	}
	OK(c, row)
}

func (h *SchedulingHandler) UpdateWorkstation(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var req workstationReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	updates := map[string]any{}
	if strings.TrimSpace(req.Name) != "" {
		updates["name"] = strings.TrimSpace(req.Name)
	}
	updates["room"] = strings.TrimSpace(req.Room)
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	if err := h.deps.DB.Model(&models.Workstation{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		Fail(c, CodeInternal, "更新失败")
		return
	}
	OK(c, gin.H{"ok": true})
}

// ---------- 班次模板 ----------

func (h *SchedulingHandler) ListShiftTemplates(c *gin.Context) {
	var rows []models.ShiftTemplate
	if err := h.deps.DB.Order("id DESC").Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}
	OK(c, gin.H{"list": rows})
}

type shiftTemplateReq struct {
	Name      string `json:"name"`
	StartTime string `json:"start_time"` // HH:MM
	EndTime   string `json:"end_time"`   // HH:MM
	IsActive  *bool  `json:"is_active"`
}

func (h *SchedulingHandler) CreateShiftTemplate(c *gin.Context) {
	var req shiftTemplateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		Fail(c, CodeBadRequest, "name 不能为空")
		return
	}
	row := models.ShiftTemplate{
		Name:      strings.TrimSpace(req.Name),
		StartTime: strings.TrimSpace(req.StartTime),
		EndTime:   strings.TrimSpace(req.EndTime),
		IsActive:  true,
	}
	if row.StartTime == "" {
		row.StartTime = "10:00"
	}
	if row.EndTime == "" {
		row.EndTime = "22:00"
	}
	if req.IsActive != nil {
		row.IsActive = *req.IsActive
	}
	if err := h.deps.DB.Create(&row).Error; err != nil {
		Fail(c, CodeInternal, "创建失败")
		return
	}
	OK(c, row)
}

func (h *SchedulingHandler) UpdateShiftTemplate(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var req shiftTemplateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	updates := map[string]any{}
	if strings.TrimSpace(req.Name) != "" {
		updates["name"] = strings.TrimSpace(req.Name)
	}
	if strings.TrimSpace(req.StartTime) != "" {
		updates["start_time"] = strings.TrimSpace(req.StartTime)
	}
	if strings.TrimSpace(req.EndTime) != "" {
		updates["end_time"] = strings.TrimSpace(req.EndTime)
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	if err := h.deps.DB.Model(&models.ShiftTemplate{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		Fail(c, CodeInternal, "更新失败")
		return
	}
	OK(c, gin.H{"ok": true})
}

// ---------- 排班 ----------

func (h *SchedulingHandler) ListSchedules(c *gin.Context) {
	dateStr := strings.TrimSpace(c.Query("date"))
	q := h.deps.DB.Model(&models.TechnicianSchedule{})
	if dateStr != "" {
		d, err := time.Parse("2006-01-02", dateStr)
		if err == nil {
			start := d
			end := d.Add(24 * time.Hour)
			q = q.Where("start_at >= ? AND start_at < ?", start, end)
		}
	}
	var rows []models.TechnicianSchedule
	if err := q.Order("start_at ASC, id ASC").Limit(500).Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}
	OK(c, gin.H{"list": rows})
}

type scheduleReq struct {
	TechnicianID    uint64  `json:"technician_id"`
	StartAt         string  `json:"start_at"` // RFC3339
	EndAt           string  `json:"end_at"`   // RFC3339
	WorkstationID   *uint64 `json:"workstation_id"`
	ShiftTemplateID *uint64 `json:"shift_template_id"`
	Note            string  `json:"note"`
}

func (h *SchedulingHandler) CreateSchedule(c *gin.Context) {
	var req scheduleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	if req.TechnicianID == 0 {
		Fail(c, CodeBadRequest, "technician_id 不能为空")
		return
	}
	startAt, err := time.Parse(time.RFC3339, strings.TrimSpace(req.StartAt))
	if err != nil {
		Fail(c, CodeBadRequest, "start_at 格式错误（RFC3339）")
		return
	}
	endAt, err := time.Parse(time.RFC3339, strings.TrimSpace(req.EndAt))
	if err != nil {
		Fail(c, CodeBadRequest, "end_at 格式错误（RFC3339）")
		return
	}
	if !endAt.After(startAt) {
		Fail(c, CodeBadRequest, "end_at 必须晚于 start_at")
		return
	}

	// 冲突检测：同技师排班不重叠
	var cnt int64
	if err := h.deps.DB.Model(&models.TechnicianSchedule{}).
		Where("technician_id = ? AND NOT (end_at <= ? OR start_at >= ?)", req.TechnicianID, startAt, endAt).
		Count(&cnt).Error; err != nil {
		Fail(c, CodeInternal, "冲突检测失败")
		return
	}
	if cnt > 0 {
		Fail(c, CodeBadRequest, "该技师排班时间段冲突")
		return
	}

	row := models.TechnicianSchedule{
		TechnicianID:    req.TechnicianID,
		WorkstationID:   req.WorkstationID,
		ShiftTemplateID: req.ShiftTemplateID,
		StartAt:         startAt,
		EndAt:           endAt,
		Note:            strings.TrimSpace(req.Note),
	}
	if err := h.deps.DB.Create(&row).Error; err != nil {
		Fail(c, CodeInternal, "创建失败")
		return
	}
	OK(c, row)
}

func (h *SchedulingHandler) UpdateSchedule(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var req scheduleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	updates := map[string]any{}
	if req.TechnicianID > 0 {
		updates["technician_id"] = req.TechnicianID
	}
	if strings.TrimSpace(req.StartAt) != "" {
		t, err := time.Parse(time.RFC3339, strings.TrimSpace(req.StartAt))
		if err != nil {
			Fail(c, CodeBadRequest, "start_at 格式错误（RFC3339）")
			return
		}
		updates["start_at"] = t
	}
	if strings.TrimSpace(req.EndAt) != "" {
		t, err := time.Parse(time.RFC3339, strings.TrimSpace(req.EndAt))
		if err != nil {
			Fail(c, CodeBadRequest, "end_at 格式错误（RFC3339）")
			return
		}
		updates["end_at"] = t
	}
	if req.WorkstationID != nil {
		updates["workstation_id"] = req.WorkstationID
	}
	if req.ShiftTemplateID != nil {
		updates["shift_template_id"] = req.ShiftTemplateID
	}
	updates["note"] = strings.TrimSpace(req.Note)

	// 读取合并后的区间做冲突检测
	var cur models.TechnicianSchedule
	if err := h.deps.DB.First(&cur, id).Error; err != nil {
		Fail(c, CodeBadRequest, "排班不存在")
		return
	}
	techID := cur.TechnicianID
	startAt := cur.StartAt
	endAt := cur.EndAt
	if v, ok := updates["technician_id"].(uint64); ok {
		techID = v
	}
	if v, ok := updates["start_at"].(time.Time); ok {
		startAt = v
	}
	if v, ok := updates["end_at"].(time.Time); ok {
		endAt = v
	}
	if !endAt.After(startAt) {
		Fail(c, CodeBadRequest, "end_at 必须晚于 start_at")
		return
	}
	var cnt int64
	if err := h.deps.DB.Model(&models.TechnicianSchedule{}).
		Where("id <> ? AND technician_id = ? AND NOT (end_at <= ? OR start_at >= ?)", id, techID, startAt, endAt).
		Count(&cnt).Error; err != nil {
		Fail(c, CodeInternal, "冲突检测失败")
		return
	}
	if cnt > 0 {
		Fail(c, CodeBadRequest, "该技师排班时间段冲突")
		return
	}

	if err := h.deps.DB.Model(&models.TechnicianSchedule{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		Fail(c, CodeInternal, "更新失败")
		return
	}
	OK(c, gin.H{"ok": true})
}

// ---------- 请假 ----------

func (h *SchedulingHandler) ListLeaves(c *gin.Context) {
	dateStr := strings.TrimSpace(c.Query("date"))
	q := h.deps.DB.Model(&models.TechnicianLeave{}).Where("status = 'approved'")
	if dateStr != "" {
		d, err := time.Parse("2006-01-02", dateStr)
		if err == nil {
			start := d
			end := d.Add(24 * time.Hour)
			q = q.Where("NOT (end_at <= ? OR start_at >= ?)", start, end)
		}
	}
	var rows []models.TechnicianLeave
	if err := q.Order("start_at ASC, id ASC").Limit(500).Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}
	OK(c, gin.H{"list": rows})
}

type leaveReq struct {
	TechnicianID uint64 `json:"technician_id"`
	StartAt      string `json:"start_at"`
	EndAt        string `json:"end_at"`
	Reason       string `json:"reason"`
}

func (h *SchedulingHandler) CreateLeave(c *gin.Context) {
	var req leaveReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	if req.TechnicianID == 0 {
		Fail(c, CodeBadRequest, "technician_id 不能为空")
		return
	}
	startAt, err := time.Parse(time.RFC3339, strings.TrimSpace(req.StartAt))
	if err != nil {
		Fail(c, CodeBadRequest, "start_at 格式错误（RFC3339）")
		return
	}
	endAt, err := time.Parse(time.RFC3339, strings.TrimSpace(req.EndAt))
	if err != nil {
		Fail(c, CodeBadRequest, "end_at 格式错误（RFC3339）")
		return
	}
	if !endAt.After(startAt) {
		Fail(c, CodeBadRequest, "end_at 必须晚于 start_at")
		return
	}
	row := models.TechnicianLeave{
		TechnicianID: req.TechnicianID,
		StartAt:      startAt,
		EndAt:        endAt,
		Reason:       strings.TrimSpace(req.Reason),
		Status:       "approved",
	}
	if err := h.deps.DB.Create(&row).Error; err != nil {
		Fail(c, CodeInternal, "创建失败")
		return
	}
	OK(c, row)
}

func (h *SchedulingHandler) CancelLeave(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	if err := h.deps.DB.Model(&models.TechnicianLeave{}).Where("id = ?", id).Update("status", "cancelled").Error; err != nil {
		Fail(c, CodeInternal, "取消失败")
		return
	}
	OK(c, gin.H{"ok": true})
}

// Availability 技师可用性（用于预约/开单前检查）
// GET /api/v1/scheduling/availability?technician_id=1&start_at=...&end_at=...
func (h *SchedulingHandler) Availability(c *gin.Context) {
	techID, _ := strconv.ParseUint(strings.TrimSpace(c.Query("technician_id")), 10, 64)
	if techID == 0 {
		Fail(c, CodeBadRequest, "technician_id 参数错误")
		return
	}
	startAt, err := time.Parse(time.RFC3339, strings.TrimSpace(c.Query("start_at")))
	if err != nil {
		Fail(c, CodeBadRequest, "start_at 格式错误（RFC3339）")
		return
	}
	endAt, err := time.Parse(time.RFC3339, strings.TrimSpace(c.Query("end_at")))
	if err != nil {
		Fail(c, CodeBadRequest, "end_at 格式错误（RFC3339）")
		return
	}
	if !endAt.After(startAt) {
		Fail(c, CodeBadRequest, "end_at 必须晚于 start_at")
		return
	}

	// 请假冲突
	var leaveCnt int64
	_ = h.deps.DB.Model(&models.TechnicianLeave{}).
		Where("technician_id = ? AND status = 'approved' AND NOT (end_at <= ? OR start_at >= ?)", techID, startAt, endAt).
		Count(&leaveCnt).Error
	if leaveCnt > 0 {
		OK(c, gin.H{"ok": false, "reason": "技师请假/休息"})
		return
	}

	// 若当日有排班记录，则必须包含在某段排班内
	dayStart := time.Date(startAt.Year(), startAt.Month(), startAt.Day(), 0, 0, 0, 0, startAt.Location())
	dayEnd := dayStart.Add(24 * time.Hour)
	var dayScheduleCnt int64
	_ = h.deps.DB.Model(&models.TechnicianSchedule{}).
		Where("technician_id = ? AND start_at >= ? AND start_at < ?", techID, dayStart, dayEnd).
		Count(&dayScheduleCnt).Error
	if dayScheduleCnt > 0 {
		var coverCnt int64
		_ = h.deps.DB.Model(&models.TechnicianSchedule{}).
			Where("technician_id = ? AND start_at <= ? AND end_at >= ?", techID, startAt, endAt).
			Count(&coverCnt).Error
		if coverCnt == 0 {
			OK(c, gin.H{"ok": false, "reason": "不在排班时间内"})
			return
		}
	}

	// 预约冲突
	var apptCnt int64
	_ = h.deps.DB.Model(&models.Appointment{}).
		Where("technician_id = ? AND status IN ? AND (NOT (end_at <= ? OR start_at >= ?) OR (start_at = end_at AND start_at >= ? AND start_at < ?))",
			techID, appointmentBlockingStatuses(),
			startAt, endAt, startAt, endAt).
		Count(&apptCnt).Error
	if apptCnt > 0 {
		OK(c, gin.H{"ok": false, "reason": "该时间段已有预约"})
		return
	}

	OK(c, gin.H{"ok": true})
}

// --- helpers used by appointment handler ---
func schedulingCheckOrAllow(tx *gorm.DB, technicianID uint64, startAt, endAt time.Time) (bool, string) {
	// leave
	var leaveCnt int64
	_ = tx.Model(&models.TechnicianLeave{}).
		Where("technician_id = ? AND status = 'approved' AND NOT (end_at <= ? OR start_at >= ?)", technicianID, startAt, endAt).
		Count(&leaveCnt).Error
	if leaveCnt > 0 {
		return false, "技师请假/休息"
	}

	dayStart := time.Date(startAt.Year(), startAt.Month(), startAt.Day(), 0, 0, 0, 0, startAt.Location())
	dayEnd := dayStart.Add(24 * time.Hour)
	var dayScheduleCnt int64
	_ = tx.Model(&models.TechnicianSchedule{}).
		Where("technician_id = ? AND start_at >= ? AND start_at < ?", technicianID, dayStart, dayEnd).
		Count(&dayScheduleCnt).Error
	if dayScheduleCnt > 0 {
		var coverCnt int64
		_ = tx.Model(&models.TechnicianSchedule{}).
			Where("technician_id = ? AND start_at <= ? AND end_at >= ?", technicianID, startAt, endAt).
			Count(&coverCnt).Error
		if coverCnt == 0 {
			return false, "不在排班时间内"
		}
	}
	return true, ""
}

func schedulingStartCheckOrAllow(tx *gorm.DB, technicianID uint64, startAt time.Time) (bool, string) {
	var leaveCnt int64
	_ = tx.Model(&models.TechnicianLeave{}).
		Where("technician_id = ? AND status = 'approved' AND start_at <= ? AND end_at > ?", technicianID, startAt, startAt).
		Count(&leaveCnt).Error
	if leaveCnt > 0 {
		return false, "技师请假/休息"
	}

	dayStart := time.Date(startAt.Year(), startAt.Month(), startAt.Day(), 0, 0, 0, 0, startAt.Location())
	dayEnd := dayStart.Add(24 * time.Hour)
	var dayScheduleCnt int64
	_ = tx.Model(&models.TechnicianSchedule{}).
		Where("technician_id = ? AND start_at >= ? AND start_at < ?", technicianID, dayStart, dayEnd).
		Count(&dayScheduleCnt).Error
	if dayScheduleCnt > 0 {
		var coverCnt int64
		_ = tx.Model(&models.TechnicianSchedule{}).
			Where("technician_id = ? AND start_at <= ? AND end_at > ?", technicianID, startAt, startAt).
			Count(&coverCnt).Error
		if coverCnt == 0 {
			return false, "不在排班时间内"
		}
	}
	return true, ""
}
