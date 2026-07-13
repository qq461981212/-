package httpapi

import (
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"vip-system/internal/models"
)

type ServiceRecordHandler struct {
	deps Dependencies
}

func NewServiceRecordHandler(deps Dependencies) *ServiceRecordHandler {
	return &ServiceRecordHandler{deps: deps}
}

type serviceRecordItemReq struct {
	ServiceItemID uint64 `json:"service_item_id"`
	Quantity      int32  `json:"quantity"`
	PayCents      int64  `json:"pay_cents"`
}

type serviceRecordReq struct {
	AppointmentID *uint64 `json:"appointment_id"`
	OrderID       *uint64 `json:"order_id"`
	MemberID      *uint64 `json:"member_id"`
	GuestName     string  `json:"guest_name"`
	GuestPhone    string  `json:"guest_phone"`
	TechnicianID  uint64  `json:"technician_id"`

	StartedAt  string `json:"started_at"`
	FinishedAt string `json:"finished_at"`

	ActualPayCents       *int64 `json:"actual_pay_cents"`
	PreferenceNote       string `json:"preference_note"`
	ContraindicationNote string `json:"contraindication_note"`
	NextSuggestion       string `json:"next_suggestion"`
	Note                 string `json:"note"`

	Items     []serviceRecordItemReq `json:"items"`
	ImageURLs []string               `json:"image_urls"`
}

func (h *ServiceRecordHandler) List(c *gin.Context) {
	q := h.deps.DB.Model(&models.ServiceRecord{})
	if v := strings.TrimSpace(c.Query("member_id")); v != "" {
		if id, _ := strconv.ParseUint(v, 10, 64); id > 0 {
			q = q.Where("member_id = ?", id)
		}
	}
	if v := strings.TrimSpace(c.Query("appointment_id")); v != "" {
		if id, _ := strconv.ParseUint(v, 10, 64); id > 0 {
			q = q.Where("appointment_id = ?", id)
		}
	}
	if v := strings.TrimSpace(c.Query("date")); v != "" {
		if d, err := time.Parse("2006-01-02", v); err == nil {
			q = q.Where("COALESCE(finished_at, started_at, created_at) >= ? AND COALESCE(finished_at, started_at, created_at) < ?", d, d.Add(24*time.Hour))
		}
	}
	var rows []models.ServiceRecord
	if err := q.Order("COALESCE(finished_at, started_at, created_at) DESC, id DESC").Limit(200).Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}
	OK(c, gin.H{"list": rows})
}

func (h *ServiceRecordHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var row models.ServiceRecord
	if err := h.deps.DB.First(&row, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			Fail(c, CodeBadRequest, "服务记录不存在")
			return
		}
		Fail(c, CodeInternal, "查询失败")
		return
	}
	items, images := h.loadRecordChildren(row.ID)
	OK(c, gin.H{"record": row, "items": items, "images": images})
}

func (h *ServiceRecordHandler) Create(c *gin.Context) {
	var req serviceRecordReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}

	var created models.ServiceRecord
	err := h.deps.DB.Transaction(func(tx *gorm.DB) error {
		row, items, images, err := h.buildRecordFromReq(tx, req, nil)
		if err != nil {
			return err
		}
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
		if err := replaceServiceRecordItems(tx, row.ID, row.ActualPayCents, items); err != nil {
			return err
		}
		if err := replaceServiceRecordImages(tx, row.ID, images); err != nil {
			return err
		}
		if row.AppointmentID != nil && *row.AppointmentID > 0 {
			if err := completeAppointmentFromServiceRecord(tx, *row.AppointmentID, row.StartedAt, row.FinishedAt); err != nil {
				return err
			}
		}
		if row.MemberID != nil && *row.MemberID > 0 {
			if err := applyServiceRecordToMember(tx, *row.MemberID, row); err != nil {
				return err
			}
			if err := recomputeMemberServiceStats(tx, *row.MemberID); err != nil {
				return err
			}
		}
		created = row
		return nil
	})
	if err != nil {
		if ae, ok := err.(*apiError); ok {
			Fail(c, CodeBadRequest, ae.msg)
			return
		}
		Fail(c, CodeInternal, "创建失败")
		return
	}

	OK(c, created)
}

func (h *ServiceRecordHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var req serviceRecordReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}

	var updated models.ServiceRecord
	var oldMemberID *uint64
	err = h.deps.DB.Transaction(func(tx *gorm.DB) error {
		var existing models.ServiceRecord
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&existing, id).Error; err != nil {
			return err
		}
		oldMemberID = existing.MemberID
		row, items, images, err := h.buildRecordFromReq(tx, req, &existing)
		if err != nil {
			return err
		}
		if err := tx.Model(&models.ServiceRecord{}).Where("id = ?", id).Updates(map[string]any{
			"appointment_id":        row.AppointmentID,
			"order_id":              row.OrderID,
			"member_id":             row.MemberID,
			"guest_name":            row.GuestName,
			"guest_phone":           row.GuestPhone,
			"technician_id":         row.TechnicianID,
			"started_at":            row.StartedAt,
			"finished_at":           row.FinishedAt,
			"duration_minutes":      row.DurationMinutes,
			"actual_pay_cents":      row.ActualPayCents,
			"preference_note":       row.PreferenceNote,
			"contraindication_note": row.ContraindicationNote,
			"next_suggestion":       row.NextSuggestion,
			"note":                  row.Note,
		}).Error; err != nil {
			return err
		}
		if req.Items != nil {
			if err := replaceServiceRecordItems(tx, id, row.ActualPayCents, items); err != nil {
				return err
			}
		}
		if req.ImageURLs != nil {
			if err := replaceServiceRecordImages(tx, id, images); err != nil {
				return err
			}
		}
		if row.AppointmentID != nil && *row.AppointmentID > 0 {
			if err := completeAppointmentFromServiceRecord(tx, *row.AppointmentID, row.StartedAt, row.FinishedAt); err != nil {
				return err
			}
		}
		if row.MemberID != nil && *row.MemberID > 0 {
			if err := applyServiceRecordToMember(tx, *row.MemberID, row); err != nil {
				return err
			}
			if err := recomputeMemberServiceStats(tx, *row.MemberID); err != nil {
				return err
			}
		}
		if oldMemberID != nil && (row.MemberID == nil || *oldMemberID != *row.MemberID) {
			if err := recomputeMemberServiceStats(tx, *oldMemberID); err != nil {
				return err
			}
		}
		return tx.First(&updated, id).Error
	})
	if err != nil {
		if ae, ok := err.(*apiError); ok {
			Fail(c, CodeBadRequest, ae.msg)
			return
		}
		Fail(c, CodeInternal, "更新失败")
		return
	}
	OK(c, updated)
}

func (h *ServiceRecordHandler) buildRecordFromReq(tx *gorm.DB, req serviceRecordReq, existing *models.ServiceRecord) (models.ServiceRecord, []serviceRecordItemReq, []string, error) {
	row := models.ServiceRecord{}
	if existing != nil {
		row = *existing
	}

	if req.AppointmentID != nil && *req.AppointmentID > 0 {
		var appt models.Appointment
		if err := tx.First(&appt, *req.AppointmentID).Error; err != nil {
			return row, nil, nil, &apiError{msg: "预约不存在"}
		}
		row.AppointmentID = req.AppointmentID
		if row.MemberID == nil || *row.MemberID == 0 {
			row.MemberID = appt.MemberID
		}
		if row.GuestName == "" {
			row.GuestName = appt.GuestName
		}
		if row.GuestPhone == "" {
			row.GuestPhone = appt.GuestPhone
		}
		if row.TechnicianID == 0 {
			row.TechnicianID = appt.TechnicianID
		}
		if row.StartedAt == nil {
			if appt.StartedAt != nil {
				row.StartedAt = appt.StartedAt
			} else {
				row.StartedAt = &appt.StartAt
			}
		}
	}

	if req.OrderID != nil && *req.OrderID > 0 {
		var order models.Order
		if err := tx.First(&order, *req.OrderID).Error; err != nil {
			return row, nil, nil, &apiError{msg: "订单不存在"}
		}
		row.OrderID = req.OrderID
		if row.MemberID == nil || *row.MemberID == 0 {
			row.MemberID = order.MemberID
		}
		if row.GuestName == "" {
			row.GuestName = order.GuestName
		}
		if row.GuestPhone == "" {
			row.GuestPhone = order.GuestPhone
		}
		if row.TechnicianID == 0 {
			row.TechnicianID = order.TechnicianID
		}
		if row.ActualPayCents == 0 {
			row.ActualPayCents = order.PayCents
		}
	}

	if req.MemberID != nil && *req.MemberID > 0 {
		row.MemberID = req.MemberID
	}
	if strings.TrimSpace(req.GuestName) != "" {
		row.GuestName = strings.TrimSpace(req.GuestName)
	}
	if strings.TrimSpace(req.GuestPhone) != "" {
		row.GuestPhone = strings.TrimSpace(req.GuestPhone)
	}
	if req.TechnicianID > 0 {
		row.TechnicianID = req.TechnicianID
	}
	if row.TechnicianID == 0 {
		return row, nil, nil, &apiError{msg: "员工不能为空"}
	}

	if strings.TrimSpace(req.StartedAt) != "" {
		t, err := time.Parse(time.RFC3339, strings.TrimSpace(req.StartedAt))
		if err != nil {
			return row, nil, nil, &apiError{msg: "started_at 格式错误，应为 RFC3339"}
		}
		row.StartedAt = &t
	}
	if strings.TrimSpace(req.FinishedAt) != "" {
		t, err := time.Parse(time.RFC3339, strings.TrimSpace(req.FinishedAt))
		if err != nil {
			return row, nil, nil, &apiError{msg: "finished_at 格式错误，应为 RFC3339"}
		}
		row.FinishedAt = &t
	}
	if row.FinishedAt == nil {
		now := time.Now()
		row.FinishedAt = &now
	}
	if row.StartedAt != nil && row.FinishedAt != nil {
		if row.FinishedAt.Before(*row.StartedAt) {
			return row, nil, nil, &apiError{msg: "结束时间不能早于开始时间"}
		}
		row.DurationMinutes = int32(row.FinishedAt.Sub(*row.StartedAt).Minutes())
	}

	if req.ActualPayCents != nil {
		row.ActualPayCents = max64(0, *req.ActualPayCents)
	}
	row.PreferenceNote = strings.TrimSpace(req.PreferenceNote)
	row.ContraindicationNote = strings.TrimSpace(req.ContraindicationNote)
	row.NextSuggestion = strings.TrimSpace(req.NextSuggestion)
	row.Note = strings.TrimSpace(req.Note)

	if (row.MemberID == nil || *row.MemberID == 0) && strings.TrimSpace(row.GuestPhone) != "" {
		m, _, err := ensureMemberByPhone(tx, normalizePhone(row.GuestPhone), row.GuestName)
		if err == nil && m.ID > 0 {
			row.MemberID = &m.ID
		}
	}

	items := req.Items
	if len(items) == 0 && row.AppointmentID != nil && *row.AppointmentID > 0 {
		var apptItems []models.AppointmentItem
		_ = tx.Where("appointment_id = ?", *row.AppointmentID).Find(&apptItems).Error
		for _, it := range apptItems {
			items = append(items, serviceRecordItemReq{ServiceItemID: it.ServiceItemID, Quantity: it.Quantity})
		}
	}
	if len(items) == 0 {
		return row, nil, nil, &apiError{msg: "请选择至少一个服务项目"}
	}
	if req.ActualPayCents == nil && row.ActualPayCents == 0 {
		row.ActualPayCents = estimateServiceRecordPayCents(tx, row.MemberID, items)
	}
	images := cleanImageURLs(req.ImageURLs)
	return row, items, images, nil
}

func estimateServiceRecordPayCents(tx *gorm.DB, memberID *uint64, items []serviceRecordItemReq) int64 {
	total := int64(0)
	missingPriceIDs := make([]uint64, 0)
	itemByID := map[uint64]serviceRecordItemReq{}
	for _, it := range items {
		if it.ServiceItemID == 0 {
			continue
		}
		qty := it.Quantity
		if qty <= 0 {
			qty = 1
		}
		if it.PayCents > 0 {
			total += it.PayCents
			continue
		}
		if _, ok := itemByID[it.ServiceItemID]; !ok {
			missingPriceIDs = append(missingPriceIDs, it.ServiceItemID)
		}
		itemByID[it.ServiceItemID] = serviceRecordItemReq{ServiceItemID: it.ServiceItemID, Quantity: qty}
	}
	if len(missingPriceIDs) == 0 {
		return total
	}

	hasMember := memberID != nil && *memberID > 0
	var serviceItems []models.ServiceItem
	if err := tx.Where("id IN ?", missingPriceIDs).Find(&serviceItems).Error; err != nil {
		return total
	}
	for _, svc := range serviceItems {
		qty := itemByID[svc.ID].Quantity
		if qty <= 0 {
			qty = 1
		}
		price := svc.PriceCents
		if hasMember && svc.MemberPriceCents > 0 {
			price = svc.MemberPriceCents
		}
		total += price * int64(qty)
	}
	return total
}

func replaceServiceRecordItems(tx *gorm.DB, recordID uint64, actualPayCents int64, items []serviceRecordItemReq) error {
	if err := tx.Where("service_record_id = ?", recordID).Delete(&models.ServiceRecordItem{}).Error; err != nil {
		return err
	}
	rows := make([]models.ServiceRecordItem, 0, len(items))
	totalQty := int64(0)
	hasItemPay := false
	for _, it := range items {
		if it.ServiceItemID == 0 {
			continue
		}
		qty := it.Quantity
		if qty <= 0 {
			qty = 1
		}
		payCents := max64(0, it.PayCents)
		if payCents > 0 {
			hasItemPay = true
		}
		totalQty += int64(qty)
		rows = append(rows, models.ServiceRecordItem{
			ServiceRecordID: recordID,
			ServiceItemID:   it.ServiceItemID,
			Quantity:        qty,
			PayCents:        payCents,
		})
	}
	if !hasItemPay && actualPayCents > 0 && totalQty > 0 {
		remaining := actualPayCents
		for i := range rows {
			if i == len(rows)-1 {
				rows[i].PayCents = remaining
				break
			}
			allocated := actualPayCents * int64(rows[i].Quantity) / totalQty
			rows[i].PayCents = allocated
			remaining -= allocated
		}
	}
	for _, row := range rows {
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
	}
	return nil
}

func replaceServiceRecordImages(tx *gorm.DB, recordID uint64, urls []string) error {
	if err := tx.Where("service_record_id = ?", recordID).Delete(&models.ServiceRecordImage{}).Error; err != nil {
		return err
	}
	for i, url := range urls {
		row := models.ServiceRecordImage{ServiceRecordID: recordID, URL: url, Sort: int32(i)}
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
	}
	return nil
}

func completeAppointmentFromServiceRecord(tx *gorm.DB, appointmentID uint64, startedAt, finishedAt *time.Time) error {
	updates := map[string]any{"status": models.AppointmentStatusCompleted}
	if startedAt != nil {
		updates["started_at"] = startedAt
		updates["arrived_at"] = startedAt
	}
	if finishedAt != nil {
		updates["finished_at"] = finishedAt
		updates["end_at"] = finishedAt
	}
	return tx.Model(&models.Appointment{}).Where("id = ?", appointmentID).Updates(updates).Error
}

func applyServiceRecordToMember(tx *gorm.DB, memberID uint64, row models.ServiceRecord) error {
	var member models.Member
	if err := tx.First(&member, memberID).Error; err != nil {
		return err
	}
	updates := map[string]any{}
	if row.PreferenceNote != "" {
		updates["preferences"] = mergeCRMText(member.Preferences, row.PreferenceNote, 255)
	}
	if row.ContraindicationNote != "" {
		updates["contraindications"] = mergeCRMText(member.Contraindications, row.ContraindicationNote, 255)
	}
	if row.NextSuggestion != "" {
		updates["note"] = mergeCRMText(member.Note, "下次建议："+row.NextSuggestion, 255)
	}
	if len(updates) == 0 {
		return nil
	}
	return tx.Model(&models.Member{}).Where("id = ?", memberID).Updates(updates).Error
}

func recomputeMemberServiceStats(tx *gorm.DB, memberID uint64) error {
	var count int64
	if err := tx.Model(&models.ServiceRecord{}).Where("member_id = ?", memberID).Count(&count).Error; err != nil {
		return err
	}
	var total int64
	if err := tx.Model(&models.ServiceRecord{}).
		Where("member_id = ?", memberID).
		Select("COALESCE(SUM(actual_pay_cents),0)").
		Scan(&total).Error; err != nil {
		return err
	}
	var last models.ServiceRecord
	var lastAt *time.Time
	if err := tx.Where("member_id = ?", memberID).
		Order("COALESCE(finished_at, started_at, created_at) DESC, id DESC").
		First(&last).Error; err == nil {
		lastAt = serviceRecordEventTime(last)
	} else if err != gorm.ErrRecordNotFound {
		return err
	}
	return tx.Model(&models.Member{}).Where("id = ?", memberID).Updates(map[string]any{
		"service_count":     count,
		"total_spend_cents": total,
		"last_visit_at":     lastAt,
	}).Error
}

func serviceRecordEventTime(row models.ServiceRecord) *time.Time {
	if row.FinishedAt != nil {
		return row.FinishedAt
	}
	if row.StartedAt != nil {
		return row.StartedAt
	}
	return &row.CreatedAt
}

func (h *ServiceRecordHandler) loadRecordChildren(recordID uint64) ([]models.ServiceRecordItem, []models.ServiceRecordImage) {
	var items []models.ServiceRecordItem
	var images []models.ServiceRecordImage
	_ = h.deps.DB.Where("service_record_id = ?", recordID).Order("id ASC").Find(&items).Error
	_ = h.deps.DB.Where("service_record_id = ?", recordID).Order("sort ASC, id ASC").Find(&images).Error
	return items, images
}

func cleanImageURLs(urls []string) []string {
	out := make([]string, 0, len(urls))
	seen := map[string]bool{}
	for _, url := range urls {
		url = strings.TrimSpace(url)
		if url == "" || seen[url] {
			continue
		}
		seen[url] = true
		out = append(out, url)
	}
	return out
}

func mergeCRMText(existing, addition string, maxLen int) string {
	existing = strings.TrimSpace(existing)
	addition = strings.TrimSpace(addition)
	if addition == "" {
		return truncateRunes(existing, maxLen)
	}
	if existing == "" {
		return truncateRunes(addition, maxLen)
	}
	if strings.Contains(existing, addition) {
		return truncateRunes(existing, maxLen)
	}
	return truncateRunes(existing+"；"+addition, maxLen)
}

func truncateRunes(s string, maxLen int) string {
	if maxLen <= 0 {
		return ""
	}
	r := []rune(s)
	if len(r) <= maxLen {
		return s
	}
	return string(r[:maxLen])
}
