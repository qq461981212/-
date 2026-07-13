package httpapi

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"vip-system/internal/models"
)

// PublicPortalHandler 顾客端（H5）公共接口：门店展示/在线预约/会员中心/评价/裂变
type PublicPortalHandler struct {
	deps Dependencies
}

func NewPublicPortalHandler(deps Dependencies) *PublicPortalHandler {
	return &PublicPortalHandler{deps: deps}
}

func (h *PublicPortalHandler) StoreInfo(c *gin.Context) {
	storeHandler := NewStoreHandler(h.deps)
	storeHandler.Get(c)
}

func (h *PublicPortalHandler) ListServices(c *gin.Context) {
	var cats []models.ServiceCategory
	_ = h.deps.DB.Where("is_active = 1").Order("sort ASC, id ASC").Find(&cats).Error
	var items []models.ServiceItem
	_ = h.deps.DB.Where("is_active = 1").Order("category_id ASC, id ASC").Find(&items).Error
	OK(c, gin.H{"categories": cats, "items": items})
}

func (h *PublicPortalHandler) ListTechnicians(c *gin.Context) {
	var rows []models.Technician
	_ = h.deps.DB.Where("is_active = 1").Order("id ASC").Find(&rows).Error
	OK(c, rows)
}

type publicAvailabilitySlotResp struct {
	Time      string `json:"time"`
	At        string `json:"at"`
	Available bool   `json:"available"`
	Reason    string `json:"reason,omitempty"`
}

func (h *PublicPortalHandler) Availability(c *gin.Context) {
	technicianID, _ := strconv.ParseUint(strings.TrimSpace(c.Query("technician_id")), 10, 64)
	if technicianID == 0 {
		Fail(c, CodeBadRequest, "technician_id 参数错误")
		return
	}
	excludeAppointmentID, _ := strconv.ParseUint(strings.TrimSpace(c.Query("exclude_appointment_id")), 10, 64)
	dateStr := strings.TrimSpace(c.Query("date"))
	if dateStr == "" {
		Fail(c, CodeBadRequest, "date 不能为空")
		return
	}
	day, err := time.ParseInLocation("2006-01-02", dateStr, time.Local)
	if err != nil {
		Fail(c, CodeBadRequest, "date 格式错误")
		return
	}
	var tech models.Technician
	if err := h.deps.DB.Where("id = ? AND is_active = 1", technicianID).First(&tech).Error; err != nil {
		Fail(c, CodeBadRequest, "员工不存在或已停用")
		return
	}

	now := time.Now()
	slots := make([]publicAvailabilitySlotResp, 0, 23)
	for minuteOfDay := 10 * 60; minuteOfDay <= 21*60; minuteOfDay += 30 {
		hour := minuteOfDay / 60
		minute := minuteOfDay % 60
		at := time.Date(day.Year(), day.Month(), day.Day(), hour, minute, 0, 0, time.Local)
		slot := publicAvailabilitySlotResp{
			Time:      at.Format("15:04"),
			At:        at.Format(time.RFC3339),
			Available: true,
		}
		if at.Before(now) {
			slot.Available = false
			slot.Reason = "已过时段"
		} else if ok, reason, err := checkAppointmentStartAvailable(h.deps.DB, excludeAppointmentID, technicianID, at); err != nil {
			Fail(c, CodeInternal, "可用时段查询失败")
			return
		} else if !ok {
			slot.Available = false
			slot.Reason = reason
		}
		slots = append(slots, slot)
	}
	OK(c, gin.H{"date": dateStr, "technician_id": technicianID, "slots": slots})
}

func (h *PublicPortalHandler) ListStyles(c *gin.Context) {
	var cats []models.StyleCategory
	_ = h.deps.DB.Where("is_active = 1").Order("sort ASC, id ASC").Find(&cats).Error
	var styles []models.Style
	_ = h.deps.DB.Where("is_active = 1").Order("category_id ASC, id DESC").Limit(200).Find(&styles).Error
	styleIDs := make([]uint64, 0, len(styles))
	for _, s := range styles {
		styleIDs = append(styleIDs, s.ID)
	}
	var imgs []models.StyleImage
	if len(styleIDs) > 0 {
		_ = h.deps.DB.Where("style_id IN ?", styleIDs).Order("sort ASC, id ASC").Find(&imgs).Error
	}
	imgMap := map[uint64][]models.StyleImage{}
	for _, im := range imgs {
		imgMap[im.StyleID] = append(imgMap[im.StyleID], im)
	}
	out := make([]gin.H, 0, len(styles))
	for _, s := range styles {
		out = append(out, gin.H{
			"style":  s,
			"images": imgMap[s.ID],
		})
	}
	OK(c, gin.H{"categories": cats, "list": out})
}

func defaultMemberLevelID(tx *gorm.DB) uint64 {
	var level models.MemberLevel
	if err := tx.Where("is_default = 1 AND is_active = 1").First(&level).Error; err == nil {
		return level.ID
	}
	return 0
}

func ensureMemberByPhone(tx *gorm.DB, phone, name string) (models.Member, bool, error) {
	var m models.Member
	if err := tx.Where("phone = ?", phone).First(&m).Error; err == nil {
		return m, false, nil
	}
	if tx.Error != nil && tx.Error != gorm.ErrRecordNotFound {
		// noop
	}
	// create new member
	lid := defaultMemberLevelID(tx)
	if lid == 0 {
		return models.Member{}, false, gorm.ErrRecordNotFound
	}
	m = models.Member{
		Name:          strings.TrimSpace(name),
		Phone:         phone,
		Gender:        "unknown",
		MemberLevelID: lid,
		Source:        "customer_app",
		IsActive:      true,
	}
	if m.Name == "" {
		m.Name = "新顾客"
	}
	if err := tx.Create(&m).Error; err != nil {
		return models.Member{}, false, err
	}
	return m, true, nil
}

func randomCode() string {
	b := make([]byte, 5) // 10 hex chars
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// ===== 裂变拓客 =====

// InviteCode 获取/生成邀请码（用手机号作为轻量识别）
// GET /api/v1/public/invite_code?phone=138...
func (h *PublicPortalHandler) InviteCode(c *gin.Context) {
	phone := normalizePhone(c.Query("phone"))
	if phone == "" {
		Fail(c, CodeBadRequest, "phone 不能为空")
		return
	}
	if !requirePublicPhoneToken(c, h.deps.JWTSecret, phone) {
		return
	}
	var out models.MemberInvite
	err := h.deps.DB.Transaction(func(tx *gorm.DB) error {
		m, _, err := ensureMemberByPhone(tx, phone, "")
		if err != nil {
			return err
		}
		if err := tx.Where("member_id = ?", m.ID).First(&out).Error; err == nil {
			return nil
		}
		code := randomCode()
		out = models.MemberInvite{MemberID: m.ID, Code: code}
		return tx.Create(&out).Error
	})
	if err != nil {
		Fail(c, CodeInternal, "生成失败")
		return
	}
	var inviteCount int64
	_ = h.deps.DB.Model(&models.InviteRecord{}).Where("inviter_member_id = ?", out.MemberID).Count(&inviteCount).Error
	OK(c, gin.H{"member_id": out.MemberID, "code": out.Code, "invite_count": inviteCount})
}

// ===== 在线预约 =====

type publicAppointmentReq struct {
	Phone        string               `json:"phone"`
	Name         string               `json:"name"`
	TechnicianID uint64               `json:"technician_id"`
	StartAt      string               `json:"start_at"` // RFC3339
	EndAt        string               `json:"end_at"`   // 兼容旧前端；顾客端新流程不再要求填写
	Items        []appointmentItemReq `json:"items"`
	Note         string               `json:"note"`
	InviteCode   string               `json:"invite_code"`
}

type publicAppointmentListResp struct {
	models.Appointment
	Items          []appointmentListItemResp `json:"items"`
	TechnicianName string                    `json:"technician_name"`
}

type publicServiceRecordItemResp struct {
	ServiceItemID uint64 `json:"service_item_id"`
	Quantity      int32  `json:"quantity"`
	PayCents      int64  `json:"pay_cents"`
	ServiceName   string `json:"service_name"`
}

type publicServiceRecordResp struct {
	models.ServiceRecord
	Items          []publicServiceRecordItemResp `json:"items"`
	Images         []models.ServiceRecordImage   `json:"images"`
	TechnicianName string                        `json:"technician_name"`
}

// CreateAppointment 顾客端创建预约（手机号必填；若手机号未注册会员则自动创建会员）
// POST /api/v1/public/appointments
func (h *PublicPortalHandler) CreateAppointment(c *gin.Context) {
	var req publicAppointmentReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	phone := strings.TrimSpace(req.Phone)
	if phone == "" {
		Fail(c, CodeBadRequest, "手机号不能为空")
		return
	}
	if req.TechnicianID == 0 {
		Fail(c, CodeBadRequest, "技师不能为空")
		return
	}
	if strings.TrimSpace(req.StartAt) == "" {
		Fail(c, CodeBadRequest, "预约开始时间不能为空")
		return
	}
	startAt, err := time.Parse(time.RFC3339, strings.TrimSpace(req.StartAt))
	if err != nil {
		Fail(c, CodeBadRequest, "start_at 格式错误，应为 RFC3339")
		return
	}
	endAt := startAt
	if len(req.Items) == 0 {
		Fail(c, CodeBadRequest, "请选择至少一个预约项目")
		return
	}

	ok, reason, err := checkAppointmentStartAvailable(h.deps.DB, 0, req.TechnicianID, startAt)
	if err != nil {
		Fail(c, CodeInternal, "冲突检测失败")
		return
	}
	if !ok {
		Fail(c, CodeBadRequest, reason)
		return
	}

	var created models.Appointment
	var m models.Member
	createdByNewMember := false
	err = h.deps.DB.Transaction(func(tx *gorm.DB) error {
		var err error
		m, createdByNewMember, err = ensureMemberByPhone(tx, phone, req.Name)
		if err != nil {
			return err
		}

		// 定金：沿用规则配置默认值（顾客端不做线上支付，作为预约金记录）
		deposit := int64(0)
		rules, _ := GetRulesConfig(tx)
		if rules.DepositEnabled {
			deposit = rules.DefaultDepositCents
		}

		created = models.Appointment{
			MemberID:     &m.ID,
			GuestName:    m.Name,
			GuestPhone:   m.Phone,
			TechnicianID: req.TechnicianID,
			StartAt:      startAt,
			EndAt:        endAt,
			Status:       models.AppointmentStatusPending,
			DepositCents: deposit,
			Note:         strings.TrimSpace(req.Note),
		}
		if err := tx.Create(&created).Error; err != nil {
			return err
		}
		for _, it := range req.Items {
			if it.ServiceItemID == 0 {
				continue
			}
			qty := it.Quantity
			if qty <= 0 {
				qty = 1
			}
			if err := tx.Create(&models.AppointmentItem{AppointmentID: created.ID, ServiceItemID: it.ServiceItemID, Quantity: qty}).Error; err != nil {
				return err
			}
		}

		// 邀请绑定：仅在“新会员创建”时尝试绑定邀请码
		code := strings.TrimSpace(req.InviteCode)
		if createdByNewMember && code != "" {
			var inv models.MemberInvite
			if err := tx.Where("code = ?", code).First(&inv).Error; err == nil {
				if inv.MemberID != m.ID {
					var cnt int64
					_ = tx.Model(&models.InviteRecord{}).Where("invitee_member_id = ?", m.ID).Count(&cnt).Error
					if cnt == 0 {
						_ = tx.Create(&models.InviteRecord{InviterMemberID: inv.MemberID, InviteeMemberID: m.ID}).Error
					}
				}
			}
		}
		return nil
	})
	if err != nil {
		Fail(c, CodeInternal, "创建失败")
		return
	}
	notifyPendingAppointmentForStaff(h.deps.DB, created)
	OK(c, gin.H{"appointment": created, "member_id": m.ID})
}

// ListAppointmentsByPhone 顾客端：按手机号查看预约（含改期/取消）
// GET /api/v1/public/appointments?phone=...
func (h *PublicPortalHandler) ListAppointmentsByPhone(c *gin.Context) {
	phone := normalizePhone(c.Query("phone"))
	if phone == "" {
		Fail(c, CodeBadRequest, "phone 不能为空")
		return
	}
	if !requirePublicPhoneToken(c, h.deps.JWTSecret, phone) {
		return
	}
	// 先找 member_id
	var m models.Member
	_ = h.deps.DB.Where("phone = ?", phone).First(&m).Error
	q := h.deps.DB.Model(&models.Appointment{})
	if m.ID > 0 {
		q = q.Where("member_id = ?", m.ID)
	} else {
		q = q.Where("guest_phone = ?", phone)
	}
	var rows []models.Appointment
	_ = q.Order("start_at DESC").Limit(50).Find(&rows).Error
	OK(c, buildPublicAppointmentListResp(h.deps.DB, rows))
}

func buildPublicAppointmentListResp(db *gorm.DB, rows []models.Appointment) []publicAppointmentListResp {
	out := make([]publicAppointmentListResp, len(rows))
	if len(rows) == 0 {
		return out
	}
	appointmentIDs := make([]uint64, 0, len(rows))
	techIDs := make([]uint64, 0, len(rows))
	techSeen := map[uint64]bool{}
	for i, row := range rows {
		out[i] = publicAppointmentListResp{Appointment: row}
		appointmentIDs = append(appointmentIDs, row.ID)
		if row.TechnicianID > 0 && !techSeen[row.TechnicianID] {
			techSeen[row.TechnicianID] = true
			techIDs = append(techIDs, row.TechnicianID)
		}
	}

	var apptItems []models.AppointmentItem
	_ = db.Where("appointment_id IN ?", appointmentIDs).Order("id ASC").Find(&apptItems).Error
	serviceIDs := make([]uint64, 0, len(apptItems))
	serviceSeen := map[uint64]bool{}
	for _, item := range apptItems {
		if item.ServiceItemID > 0 && !serviceSeen[item.ServiceItemID] {
			serviceSeen[item.ServiceItemID] = true
			serviceIDs = append(serviceIDs, item.ServiceItemID)
		}
	}
	serviceNameByID := map[uint64]string{}
	if len(serviceIDs) > 0 {
		var services []models.ServiceItem
		_ = db.Where("id IN ?", serviceIDs).Find(&services).Error
		for _, service := range services {
			serviceNameByID[service.ID] = service.Name
		}
	}
	itemsByAppointment := map[uint64][]appointmentListItemResp{}
	for _, item := range apptItems {
		itemsByAppointment[item.AppointmentID] = append(itemsByAppointment[item.AppointmentID], appointmentListItemResp{
			ServiceItemID: item.ServiceItemID,
			Quantity:      item.Quantity,
			ServiceName:   serviceNameByID[item.ServiceItemID],
		})
	}

	techNameByID := map[uint64]string{}
	if len(techIDs) > 0 {
		var techs []models.Technician
		_ = db.Where("id IN ?", techIDs).Find(&techs).Error
		for _, tech := range techs {
			techNameByID[tech.ID] = tech.Name
		}
	}
	for i, row := range rows {
		out[i].Items = itemsByAppointment[row.ID]
		out[i].TechnicianName = techNameByID[row.TechnicianID]
	}
	return out
}

func buildPublicServiceRecordResp(db *gorm.DB, rows []models.ServiceRecord) []publicServiceRecordResp {
	out := make([]publicServiceRecordResp, len(rows))
	if len(rows) == 0 {
		return out
	}
	recordIDs := make([]uint64, 0, len(rows))
	techIDs := make([]uint64, 0, len(rows))
	techSeen := map[uint64]bool{}
	for i, row := range rows {
		out[i] = publicServiceRecordResp{ServiceRecord: row}
		recordIDs = append(recordIDs, row.ID)
		if row.TechnicianID > 0 && !techSeen[row.TechnicianID] {
			techSeen[row.TechnicianID] = true
			techIDs = append(techIDs, row.TechnicianID)
		}
	}

	var recordItems []models.ServiceRecordItem
	_ = db.Where("service_record_id IN ?", recordIDs).Order("id ASC").Find(&recordItems).Error
	serviceIDs := make([]uint64, 0, len(recordItems))
	serviceSeen := map[uint64]bool{}
	for _, item := range recordItems {
		if item.ServiceItemID > 0 && !serviceSeen[item.ServiceItemID] {
			serviceSeen[item.ServiceItemID] = true
			serviceIDs = append(serviceIDs, item.ServiceItemID)
		}
	}
	serviceNameByID := map[uint64]string{}
	if len(serviceIDs) > 0 {
		var services []models.ServiceItem
		_ = db.Where("id IN ?", serviceIDs).Find(&services).Error
		for _, service := range services {
			serviceNameByID[service.ID] = service.Name
		}
	}
	itemsByRecord := map[uint64][]publicServiceRecordItemResp{}
	for _, item := range recordItems {
		itemsByRecord[item.ServiceRecordID] = append(itemsByRecord[item.ServiceRecordID], publicServiceRecordItemResp{
			ServiceItemID: item.ServiceItemID,
			Quantity:      item.Quantity,
			PayCents:      item.PayCents,
			ServiceName:   serviceNameByID[item.ServiceItemID],
		})
	}

	var images []models.ServiceRecordImage
	_ = db.Where("service_record_id IN ?", recordIDs).Order("sort ASC, id ASC").Find(&images).Error
	imagesByRecord := map[uint64][]models.ServiceRecordImage{}
	for _, image := range images {
		imagesByRecord[image.ServiceRecordID] = append(imagesByRecord[image.ServiceRecordID], image)
	}

	techNameByID := map[uint64]string{}
	if len(techIDs) > 0 {
		var techs []models.Technician
		_ = db.Where("id IN ?", techIDs).Find(&techs).Error
		for _, tech := range techs {
			techNameByID[tech.ID] = tech.Name
		}
	}
	for i, row := range rows {
		out[i].Items = itemsByRecord[row.ID]
		out[i].Images = imagesByRecord[row.ID]
		out[i].TechnicianName = techNameByID[row.TechnicianID]
	}
	return out
}

type publicApptUpdateReq struct {
	Phone        string  `json:"phone"`
	TechnicianID *uint64 `json:"technician_id"`
	StartAt      *string `json:"start_at"`
	EndAt        *string `json:"end_at"`
}

func (h *PublicPortalHandler) ensureApptOwner(appt models.Appointment, phone string) bool {
	phone = strings.TrimSpace(phone)
	if phone == "" {
		return false
	}
	if appt.MemberID != nil && *appt.MemberID > 0 {
		var m models.Member
		if err := h.deps.DB.First(&m, *appt.MemberID).Error; err == nil {
			return m.Phone == phone
		}
	}
	return strings.TrimSpace(appt.GuestPhone) == phone
}

// CancelAppointment 顾客端取消预约
// POST /api/v1/public/appointments/:id/cancel
func (h *PublicPortalHandler) CancelAppointment(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var req publicApptUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	if !requirePublicPhoneToken(c, h.deps.JWTSecret, req.Phone) {
		return
	}
	var appt models.Appointment
	if err := h.deps.DB.First(&appt, id).Error; err != nil {
		Fail(c, CodeBadRequest, "预约不存在")
		return
	}
	if !h.ensureApptOwner(appt, req.Phone) {
		Fail(c, CodeBadRequest, "手机号不匹配")
		return
	}
	if !canCustomerChangeAppointment(appt.Status) {
		Fail(c, CodeBadRequest, "当前状态不支持取消")
		return
	}
	if err := h.deps.DB.Model(&models.Appointment{}).Where("id = ?", appt.ID).Updates(map[string]any{"status": models.AppointmentStatusCancelled}).Error; err != nil {
		Fail(c, CodeInternal, "取消失败")
		return
	}
	OK(c, gin.H{"ok": true})
}

// RescheduleAppointment 顾客端改期
// POST /api/v1/public/appointments/:id/reschedule
func (h *PublicPortalHandler) RescheduleAppointment(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var req publicApptUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	if !requirePublicPhoneToken(c, h.deps.JWTSecret, req.Phone) {
		return
	}
	var appt models.Appointment
	if err := h.deps.DB.First(&appt, id).Error; err != nil {
		Fail(c, CodeBadRequest, "预约不存在")
		return
	}
	if !h.ensureApptOwner(appt, req.Phone) {
		Fail(c, CodeBadRequest, "手机号不匹配")
		return
	}
	if !canCustomerChangeAppointment(appt.Status) {
		Fail(c, CodeBadRequest, "当前状态不支持改期")
		return
	}
	if req.StartAt == nil {
		Fail(c, CodeBadRequest, "改期需提供 start_at")
		return
	}
	startAt, err := time.Parse(time.RFC3339, strings.TrimSpace(*req.StartAt))
	if err != nil {
		Fail(c, CodeBadRequest, "start_at 格式错误")
		return
	}
	endAt := startAt
	newTechID := appt.TechnicianID
	if req.TechnicianID != nil && *req.TechnicianID > 0 {
		newTechID = *req.TechnicianID
	}

	ok, reason, err := checkAppointmentStartAvailable(h.deps.DB, appt.ID, newTechID, startAt)
	if err != nil {
		Fail(c, CodeInternal, "冲突检测失败")
		return
	}
	if !ok {
		Fail(c, CodeBadRequest, reason)
		return
	}

	updates := map[string]any{"start_at": startAt, "end_at": endAt, "technician_id": newTechID, "status": models.AppointmentStatusPending}
	if err := h.deps.DB.Model(&models.Appointment{}).Where("id = ?", appt.ID).Updates(updates).Error; err != nil {
		Fail(c, CodeInternal, "改期失败")
		return
	}
	OK(c, gin.H{"ok": true})
}

// RemindAppointment 顾客端：发送预约提醒（通过通知通道 webhook/短信网关）
// POST /api/v1/public/appointments/:id/remind
func (h *PublicPortalHandler) RemindAppointment(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var req publicApptUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	if !requirePublicPhoneToken(c, h.deps.JWTSecret, req.Phone) {
		return
	}
	var appt models.Appointment
	if err := h.deps.DB.First(&appt, id).Error; err != nil {
		Fail(c, CodeBadRequest, "预约不存在")
		return
	}
	if !h.ensureApptOwner(appt, req.Phone) {
		Fail(c, CodeBadRequest, "手机号不匹配")
		return
	}

	// 选一个启用通道
	var ch models.NotificationChannel
	var err error
	if ch, err = firstReadyNotificationChannel(h.deps.DB); err != nil {
		Fail(c, CodeBadRequest, "未配置通知通道")
		return
	}

	payload := gin.H{
		"appointment_id": appt.ID,
		"technician_id":  appt.TechnicianID,
		"start_at":       appt.StartAt,
		"end_at":         appt.EndAt,
		"status":         appt.Status,
	}

	// 写 outbox 并尝试发送
	out := models.NotificationOutbox{
		ChannelID:   ch.ID,
		Kind:        "appointment_remind",
		MemberID:    appt.MemberID,
		Target:      strings.TrimSpace(req.Phone),
		Title:       "预约提醒",
		PayloadJSON: func() string { b, _ := json.Marshal(payload); return string(b) }(),
		Status:      models.NotificationStatusPending,
		LastError:   "",
	}
	if err := h.deps.DB.Create(&out).Error; err != nil {
		Fail(c, CodeInternal, "写入失败")
		return
	}
	code, _, err := sendToChannel(c.Request.Context(), ch, gin.H{
		"kind":      out.Kind,
		"member_id": out.MemberID,
		"target":    out.Target,
		"title":     out.Title,
		"payload":   payload,
	})
	if err != nil || code < 200 || code >= 300 {
		msg := ""
		if err != nil {
			msg = err.Error()
		} else {
			msg = "http status not ok"
		}
		_ = h.deps.DB.Model(&models.NotificationOutbox{}).Where("id = ?", out.ID).Updates(map[string]any{
			"status":     models.NotificationStatusFailed,
			"last_error": msg,
		}).Error
		OK(c, gin.H{"ok": true, "status": "failed"})
		return
	}
	now := time.Now()
	_ = h.deps.DB.Model(&models.NotificationOutbox{}).Where("id = ?", out.ID).Updates(map[string]any{
		"status":  models.NotificationStatusSent,
		"sent_at": &now,
	}).Error
	OK(c, gin.H{"ok": true, "status": "sent"})
}

// ===== 会员中心 =====

// MemberCenter 按手机号查看会员资产（余额/赠送金/积分/套餐/卡券）
// GET /api/v1/public/member_center?phone=...
func (h *PublicPortalHandler) MemberCenter(c *gin.Context) {
	phone := normalizePhone(c.Query("phone"))
	if phone == "" {
		Fail(c, CodeBadRequest, "phone 不能为空")
		return
	}
	if !requirePublicPhoneToken(c, h.deps.JWTSecret, phone) {
		return
	}
	var m models.Member
	if err := h.deps.DB.Where("phone = ?", phone).First(&m).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			OK(c, gin.H{"member": nil})
			return
		}
		Fail(c, CodeInternal, "查询失败")
		return
	}
	// wallet
	var w models.MemberWallet
	_ = h.deps.DB.Where("member_id = ?", m.ID).First(&w).Error
	// points
	var pts models.MemberPoints
	_ = h.deps.DB.Where("member_id = ?", m.ID).First(&pts).Error
	// packages
	var pkgs []models.MemberPackage
	_ = h.deps.DB.Where("member_id = ?", m.ID).Order("id DESC").Find(&pkgs).Error
	pkgIDs := make([]uint64, 0, len(pkgs))
	for _, pkg := range pkgs {
		pkgIDs = append(pkgIDs, pkg.ProductID)
	}
	var products []models.PackageProduct
	if len(pkgIDs) > 0 {
		_ = h.deps.DB.Where("id IN ?", pkgIDs).Find(&products).Error
	}
	productMap := map[uint64]models.PackageProduct{}
	for _, product := range products {
		productMap[product.ID] = product
	}
	// coupons
	var cps []models.MemberCoupon
	_ = h.deps.DB.Where("member_id = ? AND status IN ?", m.ID, []models.CouponStatus{models.CouponStatusUnused, models.CouponStatusUsed}).Order("id DESC").Find(&cps).Error
	// templates
	tplIDs := make([]uint64, 0, len(cps))
	for _, cp := range cps {
		tplIDs = append(tplIDs, cp.TemplateID)
	}
	var tpls []models.CouponTemplate
	if len(tplIDs) > 0 {
		_ = h.deps.DB.Where("id IN ?", tplIDs).Find(&tpls).Error
	}
	tplMap := map[uint64]models.CouponTemplate{}
	for _, t := range tpls {
		tplMap[t.ID] = t
	}
	var serviceRecords []models.ServiceRecord
	_ = h.deps.DB.Where("member_id = ?", m.ID).
		Order("COALESCE(finished_at, started_at, created_at) DESC, id DESC").
		Limit(8).
		Find(&serviceRecords).Error
	OK(c, gin.H{
		"member":           m,
		"wallet":           w,
		"points":           pts.Points,
		"packages":         pkgs,
		"package_products": productMap,
		"coupons":          cps,
		"coupon_templates": tplMap,
		"service_records":  buildPublicServiceRecordResp(h.deps.DB, serviceRecords),
	})
}

// ===== 评价晒单 =====

type reviewCreateReq struct {
	Phone   string   `json:"phone"`
	OrderID *uint64  `json:"order_id"`
	Rating  int32    `json:"rating"`
	Content string   `json:"content"`
	Images  []string `json:"images"`
}

// CreateReview 提交评价（手机号校验：必须存在已支付订单）
// POST /api/v1/public/reviews
func (h *PublicPortalHandler) CreateReview(c *gin.Context) {
	var req reviewCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	phone := normalizePhone(req.Phone)
	if phone == "" {
		Fail(c, CodeBadRequest, "手机号不能为空")
		return
	}
	if !requirePublicPhoneToken(c, h.deps.JWTSecret, phone) {
		return
	}
	rating := req.Rating
	if rating <= 0 {
		rating = 5
	}
	if rating > 5 {
		rating = 5
	}
	content := strings.TrimSpace(req.Content)
	if content == "" {
		Fail(c, CodeBadRequest, "内容不能为空")
		return
	}

	var m models.Member
	_ = h.deps.DB.Where("phone = ?", phone).First(&m).Error

	// 校验：手机号必须有至少一笔已支付订单
	var cnt int64
	q := h.deps.DB.Model(&models.Order{}).Where("status = ? AND paid_at IS NOT NULL", models.OrderStatusPaid)
	if m.ID > 0 {
		q = q.Where("member_id = ?", m.ID)
	} else {
		q = q.Where("guest_phone = ?", phone)
	}
	_ = q.Count(&cnt).Error
	if cnt == 0 {
		Fail(c, CodeBadRequest, "该手机号暂无可评价的消费记录")
		return
	}

	imgs := make([]string, 0)
	for _, u := range req.Images {
		u = strings.TrimSpace(u)
		if u != "" {
			imgs = append(imgs, u)
		}
	}
	imagesCSV := strings.Join(imgs, ",")

	row := models.Review{
		MemberID:  nil,
		Phone:     phone,
		OrderID:   req.OrderID,
		Rating:    rating,
		Content:   content,
		ImagesCSV: imagesCSV,
		IsPublic:  true,
	}
	if m.ID > 0 {
		id := m.ID
		row.MemberID = &id
	}
	if err := h.deps.DB.Create(&row).Error; err != nil {
		Fail(c, CodeInternal, "提交失败")
		return
	}
	OK(c, row)
}

// ListReviews 展示评价墙
// GET /api/v1/public/reviews
func (h *PublicPortalHandler) ListReviews(c *gin.Context) {
	var rows []models.Review
	_ = h.deps.DB.Where("is_public = 1").Order("id DESC").Limit(50).Find(&rows).Error
	// 补齐会员名
	mids := make([]uint64, 0)
	for _, r := range rows {
		if r.MemberID != nil && *r.MemberID > 0 {
			mids = append(mids, *r.MemberID)
		}
	}
	var ms []models.Member
	if len(mids) > 0 {
		_ = h.deps.DB.Where("id IN ?", mids).Find(&ms).Error
	}
	mname := map[uint64]string{}
	for _, m := range ms {
		mname[m.ID] = m.Name
	}
	out := make([]gin.H, 0, len(rows))
	for _, r := range rows {
		images := []string{}
		if strings.TrimSpace(r.ImagesCSV) != "" {
			for _, p := range strings.Split(r.ImagesCSV, ",") {
				p = strings.TrimSpace(p)
				if p != "" {
					images = append(images, p)
				}
			}
		}
		name := ""
		if r.MemberID != nil {
			name = mname[*r.MemberID]
		}
		if name == "" {
			name = "顾客"
		}
		out = append(out, gin.H{
			"id":         r.ID,
			"name":       name,
			"rating":     r.Rating,
			"content":    r.Content,
			"images":     images,
			"created_at": r.CreatedAt,
		})
	}
	OK(c, gin.H{"list": out})
}
