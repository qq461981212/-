package httpapi

import (
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"vip-system/internal/models"
)

// AppointmentHandler 预约管理（基础 CRUD）
type AppointmentHandler struct {
	deps Dependencies
}

func NewAppointmentHandler(deps Dependencies) *AppointmentHandler {
	return &AppointmentHandler{deps: deps}
}

type appointmentItemReq struct {
	ServiceItemID uint64 `json:"service_item_id"`
	Quantity      int32  `json:"quantity"`
}

type appointmentCreateReq struct {
	MemberID     *uint64              `json:"member_id"`
	GuestName    string               `json:"guest_name"`
	GuestPhone   string               `json:"guest_phone"`
	StyleID      *uint64              `json:"style_id"`
	TechnicianID uint64               `json:"technician_id"`
	StartAt      string               `json:"start_at"` // ISO8601 / RFC3339
	EndAt        string               `json:"end_at"`   // ISO8601 / RFC3339；为空则创建待确认预约
	DepositCents int64                `json:"deposit_cents"`
	Note         string               `json:"note"`
	Items        []appointmentItemReq `json:"items"`
}

type appointmentListItemResp struct {
	ServiceItemID uint64 `json:"service_item_id"`
	Quantity      int32  `json:"quantity"`
	ServiceName   string `json:"service_name"`
}

type appointmentMemberBriefResp struct {
	ID                uint64     `json:"id"`
	Name              string     `json:"name"`
	Phone             string     `json:"phone"`
	Preferences       string     `json:"preferences"`
	Contraindications string     `json:"contraindications"`
	Note              string     `json:"note"`
	ServiceCount      int64      `json:"service_count"`
	TotalSpendCents   int64      `json:"total_spend_cents"`
	LastVisitAt       *time.Time `json:"last_visit_at"`
}

type appointmentLastServiceResp struct {
	ID                   uint64     `json:"id"`
	FinishedAt           *time.Time `json:"finished_at"`
	DurationMinutes      int32      `json:"duration_minutes"`
	ActualPayCents       int64      `json:"actual_pay_cents"`
	PreferenceNote       string     `json:"preference_note"`
	ContraindicationNote string     `json:"contraindication_note"`
	NextSuggestion       string     `json:"next_suggestion"`
	Note                 string     `json:"note"`
}

type appointmentListResp struct {
	models.Appointment
	Items       []appointmentListItemResp   `json:"items"`
	Member      *appointmentMemberBriefResp `json:"member,omitempty"`
	LastService *appointmentLastServiceResp `json:"last_service,omitempty"`
}

func appointmentBlockingStatuses() []models.AppointmentStatus {
	return []models.AppointmentStatus{
		models.AppointmentStatusPending,
		models.AppointmentStatusConfirmed,
		models.AppointmentStatusBooked,
		models.AppointmentStatusArrived,
		models.AppointmentStatusInService,
	}
}

func isBlockingAppointmentStatus(status models.AppointmentStatus) bool {
	for _, s := range appointmentBlockingStatuses() {
		if status == s {
			return true
		}
	}
	return false
}

func canCustomerChangeAppointment(status models.AppointmentStatus) bool {
	return status == models.AppointmentStatusPending ||
		status == models.AppointmentStatusConfirmed ||
		status == models.AppointmentStatusBooked
}

func checkAppointmentStartAvailable(tx *gorm.DB, appointmentID uint64, technicianID uint64, startAt time.Time) (bool, string, error) {
	if ok, reason := schedulingStartCheckOrAllow(tx, technicianID, startAt); !ok {
		return false, reason, nil
	}
	var conflictCnt int64
	err := tx.Model(&models.Appointment{}).
		Where("id <> ? AND technician_id = ? AND status IN ? AND ((start_at <= ? AND end_at > ?) OR (start_at <= ? AND end_at >= ? AND start_at = end_at))",
			appointmentID, technicianID, appointmentBlockingStatuses(), startAt, startAt, startAt, startAt).
		Count(&conflictCnt).Error
	if err != nil {
		return false, "", err
	}
	if conflictCnt > 0 {
		return false, "该技师在该时间点已有预约", nil
	}
	return true, "", nil
}

func checkAppointmentRangeAvailable(tx *gorm.DB, appointmentID uint64, technicianID uint64, startAt, endAt time.Time) (bool, string, error) {
	if ok, reason := schedulingCheckOrAllow(tx, technicianID, startAt, endAt); !ok {
		return false, reason, nil
	}
	var conflictCnt int64
	err := tx.Model(&models.Appointment{}).
		Where("id <> ? AND technician_id = ? AND status IN ? AND (NOT (end_at <= ? OR start_at >= ?) OR (start_at = end_at AND start_at >= ? AND start_at < ?))",
			appointmentID, technicianID, appointmentBlockingStatuses(), startAt, endAt, startAt, endAt).
		Count(&conflictCnt).Error
	if err != nil {
		return false, "", err
	}
	if conflictCnt > 0 {
		return false, "该技师在该时间段已有预约", nil
	}
	return true, "", nil
}

// List 预约列表（按时间倒序）
// GET /api/v1/appointments?date=2026-04-20（可选）
func (h *AppointmentHandler) List(c *gin.Context) {
	dateStr := strings.TrimSpace(c.Query("date"))
	q := h.deps.DB.Model(&models.Appointment{})
	if dateStr != "" {
		// 按天过滤：当天 00:00:00 ~ 次日 00:00:00
		d, err := time.Parse("2006-01-02", dateStr)
		if err == nil {
			start := d
			end := d.Add(24 * time.Hour)
			q = q.Where("start_at >= ? AND start_at < ?", start, end)
		}
	}

	var rows []models.Appointment
	if err := q.Order("start_at DESC").Limit(200).Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}
	OK(c, buildAppointmentListResp(h.deps.DB, rows))
}

func buildAppointmentListResp(db *gorm.DB, rows []models.Appointment) []appointmentListResp {
	out := make([]appointmentListResp, len(rows))
	if len(rows) == 0 {
		return out
	}

	appointmentIDs := make([]uint64, 0, len(rows))
	memberIDs := make([]uint64, 0, len(rows))
	phones := make([]string, 0, len(rows))
	memberIDSeen := map[uint64]bool{}
	phoneSeen := map[string]bool{}
	for i, row := range rows {
		out[i] = appointmentListResp{Appointment: row}
		appointmentIDs = append(appointmentIDs, row.ID)
		if row.MemberID != nil && *row.MemberID > 0 && !memberIDSeen[*row.MemberID] {
			memberIDSeen[*row.MemberID] = true
			memberIDs = append(memberIDs, *row.MemberID)
		}
		phone := strings.TrimSpace(row.GuestPhone)
		if phone != "" && !phoneSeen[phone] {
			phoneSeen[phone] = true
			phones = append(phones, phone)
		}
	}

	itemsByAppointment := map[uint64][]appointmentListItemResp{}
	var appointmentItems []models.AppointmentItem
	_ = db.Where("appointment_id IN ?", appointmentIDs).Order("id ASC").Find(&appointmentItems).Error
	serviceIDs := make([]uint64, 0, len(appointmentItems))
	serviceIDSeen := map[uint64]bool{}
	for _, item := range appointmentItems {
		if item.ServiceItemID > 0 && !serviceIDSeen[item.ServiceItemID] {
			serviceIDSeen[item.ServiceItemID] = true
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
	for _, item := range appointmentItems {
		itemsByAppointment[item.AppointmentID] = append(itemsByAppointment[item.AppointmentID], appointmentListItemResp{
			ServiceItemID: item.ServiceItemID,
			Quantity:      item.Quantity,
			ServiceName:   serviceNameByID[item.ServiceItemID],
		})
	}

	membersByID := map[uint64]models.Member{}
	membersByPhone := map[string]models.Member{}
	memberQuery := db.Model(&models.Member{})
	hasMemberFilter := false
	if len(memberIDs) > 0 {
		memberQuery = memberQuery.Where("id IN ?", memberIDs)
		hasMemberFilter = true
	}
	if len(phones) > 0 {
		if hasMemberFilter {
			memberQuery = memberQuery.Or("phone IN ?", phones)
		} else {
			memberQuery = memberQuery.Where("phone IN ?", phones)
			hasMemberFilter = true
		}
	}
	if hasMemberFilter {
		var members []models.Member
		_ = memberQuery.Find(&members).Error
		for _, member := range members {
			membersByID[member.ID] = member
			if strings.TrimSpace(member.Phone) != "" {
				membersByPhone[member.Phone] = member
			}
			if !memberIDSeen[member.ID] {
				memberIDSeen[member.ID] = true
				memberIDs = append(memberIDs, member.ID)
			}
		}
	}

	lastServiceByMemberID := map[uint64]models.ServiceRecord{}
	lastServiceByPhone := map[string]models.ServiceRecord{}
	serviceQuery := db.Model(&models.ServiceRecord{})
	hasServiceFilter := false
	if len(memberIDs) > 0 {
		serviceQuery = serviceQuery.Where("member_id IN ?", memberIDs)
		hasServiceFilter = true
	}
	if len(phones) > 0 {
		if hasServiceFilter {
			serviceQuery = serviceQuery.Or("guest_phone IN ?", phones)
		} else {
			serviceQuery = serviceQuery.Where("guest_phone IN ?", phones)
			hasServiceFilter = true
		}
	}
	if hasServiceFilter {
		var services []models.ServiceRecord
		_ = serviceQuery.Order("COALESCE(finished_at, started_at, created_at) DESC, id DESC").Limit(1000).Find(&services).Error
		for _, service := range services {
			if service.MemberID != nil && *service.MemberID > 0 {
				if _, ok := lastServiceByMemberID[*service.MemberID]; !ok {
					lastServiceByMemberID[*service.MemberID] = service
				}
			}
			if strings.TrimSpace(service.GuestPhone) != "" {
				if _, ok := lastServiceByPhone[service.GuestPhone]; !ok {
					lastServiceByPhone[service.GuestPhone] = service
				}
			}
		}
	}

	for i, row := range rows {
		out[i].Items = itemsByAppointment[row.ID]
		var member *models.Member
		if row.MemberID != nil && *row.MemberID > 0 {
			if m, ok := membersByID[*row.MemberID]; ok {
				member = &m
			}
		}
		if member == nil && strings.TrimSpace(row.GuestPhone) != "" {
			if m, ok := membersByPhone[row.GuestPhone]; ok {
				member = &m
			}
		}
		if member != nil {
			out[i].Member = &appointmentMemberBriefResp{
				ID:                member.ID,
				Name:              member.Name,
				Phone:             member.Phone,
				Preferences:       member.Preferences,
				Contraindications: member.Contraindications,
				Note:              member.Note,
				ServiceCount:      member.ServiceCount,
				TotalSpendCents:   member.TotalSpendCents,
				LastVisitAt:       member.LastVisitAt,
			}
		}
		var last *models.ServiceRecord
		if row.MemberID != nil && *row.MemberID > 0 {
			if service, ok := lastServiceByMemberID[*row.MemberID]; ok {
				last = &service
			}
		}
		if last == nil && strings.TrimSpace(row.GuestPhone) != "" {
			if service, ok := lastServiceByPhone[row.GuestPhone]; ok {
				last = &service
			}
		}
		if last != nil {
			out[i].LastService = &appointmentLastServiceResp{
				ID:                   last.ID,
				FinishedAt:           last.FinishedAt,
				DurationMinutes:      last.DurationMinutes,
				ActualPayCents:       last.ActualPayCents,
				PreferenceNote:       last.PreferenceNote,
				ContraindicationNote: last.ContraindicationNote,
				NextSuggestion:       last.NextSuggestion,
				Note:                 last.Note,
			}
		}
	}
	return out
}

// Create 创建预约（不做线上支付，仅记账 deposit_cents）
func (h *AppointmentHandler) Create(c *gin.Context) {
	var req appointmentCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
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
	startAt, err := time.Parse(time.RFC3339, req.StartAt)
	if err != nil {
		Fail(c, CodeBadRequest, "start_at 格式错误，应为 RFC3339")
		return
	}
	endAt := startAt
	status := models.AppointmentStatusPending
	if strings.TrimSpace(req.EndAt) != "" {
		parsedEndAt, err := time.Parse(time.RFC3339, req.EndAt)
		if err != nil {
			Fail(c, CodeBadRequest, "end_at 格式错误，应为 RFC3339")
			return
		}
		if !parsedEndAt.After(startAt) {
			Fail(c, CodeBadRequest, "结束时间必须晚于开始时间")
			return
		}
		endAt = parsedEndAt
		status = models.AppointmentStatusConfirmed
	}

	// 会员/散客校验：member_id 不填则要求 guest_phone
	if req.MemberID == nil || *req.MemberID == 0 {
		if strings.TrimSpace(req.GuestPhone) == "" {
			Fail(c, CodeBadRequest, "散客预约请填写手机号")
			return
		}
	}

	// 至少一个项目
	if len(req.Items) == 0 {
		Fail(c, CodeBadRequest, "请选择至少一个预约项目")
		return
	}

	if status == models.AppointmentStatusConfirmed {
		ok, reason, err := checkAppointmentRangeAvailable(h.deps.DB, 0, req.TechnicianID, startAt, endAt)
		if err != nil {
			Fail(c, CodeInternal, "冲突检测失败")
			return
		}
		if !ok {
			Fail(c, CodeBadRequest, reason)
			return
		}
	} else {
		ok, reason, err := checkAppointmentStartAvailable(h.deps.DB, 0, req.TechnicianID, startAt)
		if err != nil {
			Fail(c, CodeInternal, "冲突检测失败")
			return
		}
		if !ok {
			Fail(c, CodeBadRequest, reason)
			return
		}
	}

	// 事务创建预约与明细
	var created models.Appointment
	err = h.deps.DB.Transaction(func(tx *gorm.DB) error {
		// 定金规则：若开启且未传定金，则按默认定金/比例计算
		deposit := req.DepositCents
		if deposit == 0 {
			rules, _ := GetRulesConfig(tx)
			if rules.DepositEnabled {
				// 优先用比例（若提供），否则使用固定默认
				if rules.DefaultDepositRate > 0 && rules.DefaultDepositRate <= 1 {
					// 这里按“预约项目原价合计”粗略估算（当前预约不存价格），退化为固定默认
					deposit = rules.DefaultDepositCents
				} else {
					deposit = rules.DefaultDepositCents
				}
			}
		}
		created = models.Appointment{
			MemberID:     req.MemberID,
			GuestName:    strings.TrimSpace(req.GuestName),
			GuestPhone:   normalizePhone(req.GuestPhone),
			StyleID:      req.StyleID,
			TechnicianID: req.TechnicianID,
			StartAt:      startAt,
			EndAt:        endAt,
			Status:       status,
			DepositCents: deposit,
			Note:         strings.TrimSpace(req.Note),
		}
		bindAppointmentMemberByPhone(tx, &created)
		fillAppointmentCustomerSnapshot(tx, &created)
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
			item := models.AppointmentItem{
				AppointmentID: created.ID,
				ServiceItemID: it.ServiceItemID,
				Quantity:      qty,
			}
			if err := tx.Create(&item).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		Fail(c, CodeInternal, "创建失败")
		return
	}

	if created.Status == models.AppointmentStatusPending {
		notifyPendingAppointmentForStaff(h.deps.DB, created)
	} else if isConfirmedAppointmentStatus(created.Status) {
		notifyConfirmedAppointmentForCustomer(h.deps.DB, created)
	}

	OK(c, created)
}

func bindAppointmentMemberByPhone(tx *gorm.DB, appt *models.Appointment) {
	if appt == nil || (appt.MemberID != nil && *appt.MemberID > 0) {
		return
	}
	phone := normalizePhone(appt.GuestPhone)
	if phone == "" {
		return
	}
	m, _, err := ensureMemberByPhone(tx, phone, appt.GuestName)
	if err == nil && m.ID > 0 {
		appt.MemberID = &m.ID
		appt.GuestName = m.Name
		appt.GuestPhone = m.Phone
	}
}

func (h *AppointmentHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}

	var appt models.Appointment
	if err := h.deps.DB.First(&appt, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			Fail(c, CodeBadRequest, "预约不存在")
			return
		}
		Fail(c, CodeInternal, "查询失败")
		return
	}

	var items []models.AppointmentItem
	_ = h.deps.DB.Where("appointment_id = ?", appt.ID).Find(&items).Error

	// 补齐服务项信息（用于前端展示名称/时长）
	serviceItemIDs := make([]uint64, 0, len(items))
	for _, it := range items {
		serviceItemIDs = append(serviceItemIDs, it.ServiceItemID)
	}
	var serviceItems []models.ServiceItem
	if len(serviceItemIDs) > 0 {
		_ = h.deps.DB.Where("id IN ?", serviceItemIDs).Find(&serviceItems).Error
	}

	// 技师信息
	var tech models.Technician
	_ = h.deps.DB.First(&tech, appt.TechnicianID).Error

	OK(c, gin.H{
		"appointment":   appt,
		"items":         items,
		"service_items": serviceItems,
		"technician":    tech,
	})
}

type appointmentUpdateReq struct {
	// 改期：前端传 start_at / end_at（RFC3339），并可选 technician_id
	TechnicianID *uint64 `json:"technician_id"`
	StartAt      *string `json:"start_at"`
	EndAt        *string `json:"end_at"`

	// 状态流转：cancelled / arrived / in_service / completed / no_show
	Status *models.AppointmentStatus `json:"status"`

	DepositCents *int64  `json:"deposit_cents"`
	Note         *string `json:"note"`
	StyleID      *uint64 `json:"style_id"`
}

// Update 更新预约（改期/取消/到店/完成）
func (h *AppointmentHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}

	var req appointmentUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}

	var appt models.Appointment
	if err := h.deps.DB.First(&appt, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			Fail(c, CodeBadRequest, "预约不存在")
			return
		}
		Fail(c, CodeInternal, "查询失败")
		return
	}
	oldStatus := appt.Status

	updates := map[string]any{}

	// 技师
	newTechID := appt.TechnicianID
	if req.TechnicianID != nil && *req.TechnicianID > 0 {
		newTechID = *req.TechnicianID
		updates["technician_id"] = newTechID
	}

	// 时间（改期/确认）
	var newStartAt = appt.StartAt
	var newEndAt = appt.EndAt
	if req.StartAt != nil {
		startAt, err := time.Parse(time.RFC3339, strings.TrimSpace(*req.StartAt))
		if err != nil {
			Fail(c, CodeBadRequest, "start_at 格式错误，应为 RFC3339")
			return
		}
		newStartAt = startAt
		updates["start_at"] = newStartAt
		if req.EndAt == nil && !newEndAt.After(newStartAt) {
			newEndAt = newStartAt
			updates["end_at"] = newEndAt
		}
	}
	if req.EndAt != nil {
		endAt, err := time.Parse(time.RFC3339, strings.TrimSpace(*req.EndAt))
		if err != nil {
			Fail(c, CodeBadRequest, "end_at 格式错误，应为 RFC3339")
			return
		}
		if !endAt.After(newStartAt) {
			Fail(c, CodeBadRequest, "结束时间必须晚于开始时间")
			return
		}
		newEndAt = endAt
		updates["end_at"] = newEndAt
	}

	// 状态
	newStatus := appt.Status
	if req.Status != nil {
		newStatus = *req.Status
		updates["status"] = newStatus
	}
	if newStatus != models.AppointmentStatusPending && isBlockingAppointmentStatus(newStatus) && !newEndAt.After(newStartAt) {
		Fail(c, CodeBadRequest, "锁定预约时必须填写结束时间")
		return
	}
	if newStatus == models.AppointmentStatusPending {
		newEndAt = newStartAt
		updates["end_at"] = newEndAt
	}
	// 状态时间点（仅在状态推进时写入）
	now := time.Now()
	if req.Status != nil {
		// confirmed/booked -> arrived
		if newStatus == models.AppointmentStatusArrived && appt.ArrivedAt == nil {
			updates["arrived_at"] = &now
		}
		// arrived -> in_service
		if newStatus == models.AppointmentStatusInService && appt.StartedAt == nil {
			updates["started_at"] = &now
			// 若未到店，顺手补 arrived_at
			if appt.ArrivedAt == nil {
				updates["arrived_at"] = &now
			}
		}
		// -> completed
		if newStatus == models.AppointmentStatusCompleted && appt.FinishedAt == nil {
			updates["finished_at"] = &now
			if appt.StartedAt == nil {
				updates["started_at"] = &now
			}
			if appt.ArrivedAt == nil {
				updates["arrived_at"] = &now
			}
		}
	}

	// 线下定金/备注
	if req.DepositCents != nil {
		updates["deposit_cents"] = *req.DepositCents
	}
	if req.Note != nil {
		updates["note"] = strings.TrimSpace(*req.Note)
	}
	if req.StyleID != nil {
		updates["style_id"] = req.StyleID
	}

	if len(updates) == 0 {
		Fail(c, CodeBadRequest, "没有可更新字段")
		return
	}

	// 冲突校验：
	// - 待确认预约只校验开始时间是否落在排班内、是否踩进已锁定区间
	// - 已确认/到店/服务中预约会锁定完整时间段
	needAvailabilityCheck := false
	if _, ok := updates["technician_id"]; ok {
		needAvailabilityCheck = true
	}
	if _, ok := updates["start_at"]; ok {
		needAvailabilityCheck = true
	}
	if _, ok := updates["end_at"]; ok {
		needAvailabilityCheck = true
	}
	if req.Status != nil {
		needAvailabilityCheck = true
	}

	if needAvailabilityCheck {
		if newStatus == models.AppointmentStatusPending {
			ok, reason, err := checkAppointmentStartAvailable(h.deps.DB, appt.ID, newTechID, newStartAt)
			if err != nil {
				Fail(c, CodeInternal, "冲突检测失败")
				return
			}
			if !ok {
				Fail(c, CodeBadRequest, reason)
				return
			}
		} else if isBlockingAppointmentStatus(newStatus) {
			ok, reason, err := checkAppointmentRangeAvailable(h.deps.DB, appt.ID, newTechID, newStartAt, newEndAt)
			if err != nil {
				Fail(c, CodeInternal, "冲突检测失败")
				return
			}
			if !ok {
				Fail(c, CodeBadRequest, reason)
				return
			}
		}
	}

	if err := h.deps.DB.Model(&models.Appointment{}).Where("id = ?", appt.ID).Updates(updates).Error; err != nil {
		Fail(c, CodeInternal, "更新失败")
		return
	}

	_ = h.deps.DB.First(&appt, appt.ID).Error
	if !isConfirmedAppointmentStatus(oldStatus) && isConfirmedAppointmentStatus(appt.Status) {
		notifyConfirmedAppointmentForCustomer(h.deps.DB, appt)
	}
	OK(c, appt)
}
