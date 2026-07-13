package httpapi

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"vip-system/internal/models"
)

type MarketingCampaignHandler struct {
	deps Dependencies
}

func NewMarketingCampaignHandler(deps Dependencies) *MarketingCampaignHandler {
	return &MarketingCampaignHandler{deps: deps}
}

type marketingCampaignReq struct {
	Name          string                         `json:"name"`
	Goal          string                         `json:"goal"`
	OfferText     string                         `json:"offer_text"`
	Status        models.MarketingCampaignStatus `json:"status"`
	StartAt       string                         `json:"start_at"`
	EndAt         string                         `json:"end_at"`
	Keyword       string                         `json:"keyword"`
	TagsCSV       string                         `json:"tags_csv"`
	DormantDays   int32                          `json:"dormant_days"`
	MinServiceCnt int64                          `json:"min_service_count"`
	MaxServiceCnt int64                          `json:"max_service_count"`
	MinSpendCents int64                          `json:"min_spend_cents"`
	MaxSpendCents int64                          `json:"max_spend_cents"`
	ServiceItemID *uint64                        `json:"service_item_id"`
	BirthdayMonth bool                           `json:"birthday_month"`
	Note          string                         `json:"note"`
}

func (h *MarketingCampaignHandler) List(c *gin.Context) {
	var rows []models.MarketingCampaign
	if err := h.deps.DB.Order("id DESC").Limit(200).Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}
	OK(c, gin.H{"list": rows})
}

func (h *MarketingCampaignHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var row models.MarketingCampaign
	if err := h.deps.DB.First(&row, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			Fail(c, CodeBadRequest, "活动不存在")
			return
		}
		Fail(c, CodeInternal, "查询失败")
		return
	}
	OK(c, row)
}

func (h *MarketingCampaignHandler) Create(c *gin.Context) {
	var req marketingCampaignReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	row, err := campaignFromReq(req, nil)
	if err != nil {
		Fail(c, CodeBadRequest, err.Error())
		return
	}
	if err := h.deps.DB.Create(&row).Error; err != nil {
		Fail(c, CodeInternal, "创建失败")
		return
	}
	OK(c, row)
}

func (h *MarketingCampaignHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var existing models.MarketingCampaign
	if err := h.deps.DB.First(&existing, id).Error; err != nil {
		Fail(c, CodeBadRequest, "活动不存在")
		return
	}
	var req marketingCampaignReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	row, err := campaignFromReq(req, &existing)
	if err != nil {
		Fail(c, CodeBadRequest, err.Error())
		return
	}
	if err := h.deps.DB.Model(&models.MarketingCampaign{}).Where("id = ?", id).Updates(map[string]any{
		"name":              row.Name,
		"goal":              row.Goal,
		"offer_text":        row.OfferText,
		"status":            row.Status,
		"start_at":          row.StartAt,
		"end_at":            row.EndAt,
		"keyword":           row.Keyword,
		"tags_csv":          row.TagsCSV,
		"dormant_days":      row.DormantDays,
		"min_service_count": row.MinServiceCnt,
		"max_service_count": row.MaxServiceCnt,
		"min_spend_cents":   row.MinSpendCents,
		"max_spend_cents":   row.MaxSpendCents,
		"service_item_id":   row.ServiceItemID,
		"birthday_month":    row.BirthdayMonth,
		"note":              row.Note,
	}).Error; err != nil {
		Fail(c, CodeInternal, "更新失败")
		return
	}
	OK(c, gin.H{"ok": true})
}

func (h *MarketingCampaignHandler) Customers(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var rows []models.CampaignCustomer
	if err := h.deps.DB.Where("campaign_id = ?", id).Order("status ASC, id DESC").Limit(2000).Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}
	OK(c, gin.H{"list": rows})
}

func (h *MarketingCampaignHandler) RefreshCustomers(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var campaign models.MarketingCampaign
	if err := h.deps.DB.First(&campaign, id).Error; err != nil {
		Fail(c, CodeBadRequest, "活动不存在")
		return
	}
	targets, err := h.selectCampaignMembers(campaign)
	if err != nil {
		Fail(c, CodeInternal, "筛选失败")
		return
	}
	err = h.deps.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("campaign_id = ?", campaign.ID).Delete(&models.CampaignCustomer{}).Error; err != nil {
			return err
		}
		for _, target := range targets {
			snapshot := target.snapshot
			row := models.CampaignCustomer{
				CampaignID:                 campaign.ID,
				MemberID:                   target.member.ID,
				Name:                       target.member.Name,
				Phone:                      target.member.Phone,
				Birthday:                   snapshot.Birthday,
				ServiceCount:               snapshot.ServiceCount,
				TotalSpendCents:            snapshot.TotalSpendCents,
				LastVisitAt:                snapshot.LastVisitAt,
				Preferences:                snapshot.Preferences,
				Contraindications:          snapshot.Contraindications,
				LastServiceAt:              snapshot.LastServiceAt,
				LastServiceSummary:         snapshot.LastServiceSummary,
				LastServiceDurationMinutes: snapshot.LastServiceDurationMinutes,
				LastServicePayCents:        snapshot.LastServicePayCents,
				Reason:                     strings.Join(target.reasons, " / "),
				Status:                     models.CampaignCustomerStatusTargeted,
			}
			if err := tx.Create(&row).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		Fail(c, CodeInternal, "生成名单失败")
		return
	}
	OK(c, gin.H{"count": len(targets)})
}

type campaignSendNotificationsReq struct {
	Status  models.CampaignCustomerStatus `json:"status"` // 空=targeted；all=待联系+已联系
	Title   string                        `json:"title"`
	Message string                        `json:"message"`
}

func (h *MarketingCampaignHandler) SendNotifications(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var req campaignSendNotificationsReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	var campaign models.MarketingCampaign
	if err := h.deps.DB.First(&campaign, id).Error; err != nil {
		Fail(c, CodeBadRequest, "活动不存在")
		return
	}
	var ch models.NotificationChannel
	if ch, err = firstReadyNotificationChannel(h.deps.DB); err != nil {
		Fail(c, CodeBadRequest, "没有可用通知通道")
		return
	}
	status := req.Status
	if status == "" {
		status = models.CampaignCustomerStatusTargeted
	}
	q := h.deps.DB.Where("campaign_id = ?", campaign.ID)
	if status == "all" {
		q = q.Where("status IN ?", []models.CampaignCustomerStatus{models.CampaignCustomerStatusTargeted, models.CampaignCustomerStatusContacted})
	} else {
		switch status {
		case models.CampaignCustomerStatusTargeted, models.CampaignCustomerStatusContacted, models.CampaignCustomerStatusConverted, models.CampaignCustomerStatusExcluded:
			q = q.Where("status = ?", status)
		default:
			Fail(c, CodeBadRequest, "status 参数错误")
			return
		}
	}
	var rows []models.CampaignCustomer
	if err := q.Order("id ASC").Limit(1000).Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "查询名单失败")
		return
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = campaign.Name
	}
	message := strings.TrimSpace(req.Message)
	if message == "" {
		message = campaign.OfferText
	}
	sentCount := 0
	failedCount := 0
	skippedCount := 0
	for _, customer := range rows {
		target := strings.TrimSpace(customer.Phone)
		if target == "" {
			skippedCount++
			continue
		}
		payload := gin.H{
			"campaign_id": campaign.ID,
			"member_id":   customer.MemberID,
			"name":        customer.Name,
			"phone":       customer.Phone,
			"title":       title,
			"message":     message,
			"offer_text":  campaign.OfferText,
			"reason":      customer.Reason,
		}
		payloadJSON, _ := json.Marshal(payload)
		out := models.NotificationOutbox{
			ChannelID:   ch.ID,
			Kind:        "marketing_campaign",
			MemberID:    &customer.MemberID,
			Target:      target,
			Title:       title,
			PayloadJSON: string(payloadJSON),
			Status:      models.NotificationStatusPending,
		}
		if err := h.deps.DB.Create(&out).Error; err != nil {
			failedCount++
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		code, _, sendErr := sendToChannel(ctx, ch, gin.H{
			"kind":      out.Kind,
			"member_id": out.MemberID,
			"target":    out.Target,
			"title":     out.Title,
			"payload":   payload,
		})
		cancel()
		if sendErr != nil || code < 200 || code >= 300 {
			msg := "http status not ok"
			if sendErr != nil {
				msg = sendErr.Error()
			}
			_ = h.deps.DB.Model(&models.NotificationOutbox{}).Where("id = ?", out.ID).Updates(map[string]any{
				"status":     models.NotificationStatusFailed,
				"last_error": msg,
			}).Error
			failedCount++
			continue
		}
		now := time.Now()
		_ = h.deps.DB.Model(&models.NotificationOutbox{}).Where("id = ?", out.ID).Updates(map[string]any{
			"status":  models.NotificationStatusSent,
			"sent_at": &now,
		}).Error
		_ = h.deps.DB.Model(&models.CampaignCustomer{}).
			Where("campaign_id = ? AND member_id = ? AND status = ?", campaign.ID, customer.MemberID, models.CampaignCustomerStatusTargeted).
			Updates(map[string]any{"status": models.CampaignCustomerStatusContacted}).Error
		sentCount++
	}
	OK(c, gin.H{"total": len(rows), "sent": sentCount, "failed": failedCount, "skipped": skippedCount})
}

type campaignCustomerStatusReq struct {
	Status models.CampaignCustomerStatus `json:"status"`
	Note   string                        `json:"note"`
}

func (h *MarketingCampaignHandler) UpdateCustomerStatus(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	memberID, err := strconv.ParseUint(c.Param("member_id"), 10, 64)
	if err != nil || memberID == 0 {
		Fail(c, CodeBadRequest, "member_id 参数错误")
		return
	}
	var req campaignCustomerStatusReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	if req.Status == "" {
		req.Status = models.CampaignCustomerStatusTargeted
	}
	if err := h.deps.DB.Model(&models.CampaignCustomer{}).
		Where("campaign_id = ? AND member_id = ?", id, memberID).
		Updates(map[string]any{"status": req.Status, "note": strings.TrimSpace(req.Note)}).Error; err != nil {
		Fail(c, CodeInternal, "更新失败")
		return
	}
	OK(c, gin.H{"ok": true})
}

type campaignTarget struct {
	member   models.Member
	snapshot campaignCustomerSnapshot
	reasons  []string
}

type campaignCustomerSnapshot struct {
	Birthday                   *time.Time
	ServiceCount               int64
	TotalSpendCents            int64
	LastVisitAt                *time.Time
	Preferences                string
	Contraindications          string
	LastServiceAt              *time.Time
	LastServiceSummary         string
	LastServiceDurationMinutes int32
	LastServicePayCents        int64
}

type campaignServiceItemRow struct {
	ServiceRecordID uint64 `gorm:"column:service_record_id"`
	Name            string `gorm:"column:name"`
	Quantity        int32  `gorm:"column:quantity"`
}

func (h *MarketingCampaignHandler) selectCampaignMembers(campaign models.MarketingCampaign) ([]campaignTarget, error) {
	q := h.deps.DB.Model(&models.Member{}).Where("members.is_active = 1")
	if campaign.Keyword != "" {
		like := "%" + campaign.Keyword + "%"
		q = q.Where("members.name LIKE ? OR members.phone LIKE ?", like, like)
	}
	if campaign.MinServiceCnt > 0 {
		q = q.Where("members.service_count >= ?", campaign.MinServiceCnt)
	}
	if campaign.MaxServiceCnt > 0 {
		q = q.Where("members.service_count <= ?", campaign.MaxServiceCnt)
	}
	if campaign.MinSpendCents > 0 {
		q = q.Where("members.total_spend_cents >= ?", campaign.MinSpendCents)
	}
	if campaign.MaxSpendCents > 0 {
		q = q.Where("members.total_spend_cents <= ?", campaign.MaxSpendCents)
	}
	if campaign.DormantDays > 0 {
		threshold := time.Now().AddDate(0, 0, -int(campaign.DormantDays))
		q = q.Where("COALESCE(members.last_visit_at, members.created_at) <= ?", threshold)
	}
	tagNames := splitNames(campaign.TagsCSV)
	if len(tagNames) > 0 {
		q = q.Joins("JOIN member_tag_relations mtr_campaign ON mtr_campaign.member_id = members.id").
			Joins("JOIN customer_tags ct_campaign ON ct_campaign.id = mtr_campaign.tag_id").
			Where("ct_campaign.name IN ?", tagNames).
			Group("members.id")
	}
	if campaign.ServiceItemID != nil && *campaign.ServiceItemID > 0 {
		sub := h.deps.DB.Table("service_records sr").
			Select("sr.member_id").
			Joins("JOIN service_record_items sri ON sri.service_record_id = sr.id").
			Where("sri.service_item_id = ? AND sr.member_id IS NOT NULL", *campaign.ServiceItemID)
		q = q.Where("members.id IN (?)", sub)
	}

	var rows []models.Member
	if err := q.Order("members.last_visit_at ASC, members.total_spend_cents DESC, members.id DESC").Limit(1000).Find(&rows).Error; err != nil {
		return nil, err
	}
	snapshots, err := h.buildCampaignCustomerSnapshots(rows)
	if err != nil {
		return nil, err
	}

	serviceName := ""
	if campaign.ServiceItemID != nil && *campaign.ServiceItemID > 0 {
		var item models.ServiceItem
		if err := h.deps.DB.First(&item, *campaign.ServiceItemID).Error; err == nil {
			serviceName = item.Name
		}
	}

	out := make([]campaignTarget, 0, len(rows))
	now := time.Now()
	for _, m := range rows {
		if campaign.BirthdayMonth {
			if m.Birthday == nil || m.Birthday.Month() != now.Month() {
				continue
			}
		}
		reasons := campaignReasons(campaign, m, tagNames, serviceName)
		out = append(out, campaignTarget{member: m, snapshot: snapshots[m.ID], reasons: reasons})
	}
	return out, nil
}

func (h *MarketingCampaignHandler) buildCampaignCustomerSnapshots(members []models.Member) (map[uint64]campaignCustomerSnapshot, error) {
	out := make(map[uint64]campaignCustomerSnapshot, len(members))
	ids := make([]uint64, 0, len(members))
	for _, m := range members {
		ids = append(ids, m.ID)
		out[m.ID] = campaignCustomerSnapshot{
			Birthday:          m.Birthday,
			ServiceCount:      m.ServiceCount,
			TotalSpendCents:   m.TotalSpendCents,
			LastVisitAt:       m.LastVisitAt,
			Preferences:       m.Preferences,
			Contraindications: m.Contraindications,
		}
	}
	if len(ids) == 0 {
		return out, nil
	}

	var records []models.ServiceRecord
	if err := h.deps.DB.
		Where("member_id IN ?", ids).
		Order("member_id ASC, COALESCE(finished_at, started_at, created_at) DESC, id DESC").
		Find(&records).Error; err != nil {
		return nil, err
	}
	lastRecordByMember := map[uint64]models.ServiceRecord{}
	recordIDs := make([]uint64, 0)
	for _, record := range records {
		if record.MemberID == nil || *record.MemberID == 0 {
			continue
		}
		memberID := *record.MemberID
		if _, ok := lastRecordByMember[memberID]; ok {
			continue
		}
		lastRecordByMember[memberID] = record
		recordIDs = append(recordIDs, record.ID)
	}

	itemsByRecord := map[uint64][]campaignServiceItemRow{}
	if len(recordIDs) > 0 {
		var itemRows []campaignServiceItemRow
		if err := h.deps.DB.Table("service_record_items sri").
			Select("sri.service_record_id AS service_record_id, si.name AS name, sri.quantity AS quantity").
			Joins("JOIN service_items si ON si.id = sri.service_item_id").
			Where("sri.service_record_id IN ?", recordIDs).
			Order("sri.id ASC").
			Scan(&itemRows).Error; err != nil {
			return nil, err
		}
		for _, row := range itemRows {
			itemsByRecord[row.ServiceRecordID] = append(itemsByRecord[row.ServiceRecordID], row)
		}
	}

	for memberID, record := range lastRecordByMember {
		snapshot := out[memberID]
		snapshot.LastServiceAt = serviceRecordEventTime(record)
		snapshot.LastServiceDurationMinutes = record.DurationMinutes
		snapshot.LastServicePayCents = record.ActualPayCents
		snapshot.LastServiceSummary = formatCampaignServiceSummary(itemsByRecord[record.ID], record)
		out[memberID] = snapshot
	}
	return out, nil
}

func formatCampaignServiceSummary(items []campaignServiceItemRow, record models.ServiceRecord) string {
	parts := make([]string, 0, len(items))
	for _, item := range items {
		name := strings.TrimSpace(item.Name)
		if name == "" {
			continue
		}
		if item.Quantity > 1 {
			name += "x" + strconv.Itoa(int(item.Quantity))
		}
		parts = append(parts, name)
	}
	if len(parts) > 0 {
		return truncateRunes(strings.Join(parts, "、"), 255)
	}
	for _, text := range []string{record.Note, record.PreferenceNote, record.NextSuggestion} {
		text = strings.TrimSpace(text)
		if text != "" {
			return truncateRunes(text, 255)
		}
	}
	return "未记录项目"
}

func campaignFromReq(req marketingCampaignReq, existing *models.MarketingCampaign) (models.MarketingCampaign, error) {
	row := models.MarketingCampaign{}
	if existing != nil {
		row = *existing
	}
	if strings.TrimSpace(req.Name) != "" {
		row.Name = strings.TrimSpace(req.Name)
	}
	if row.Name == "" {
		return row, &apiError{msg: "活动名称不能为空"}
	}
	row.Goal = strings.TrimSpace(req.Goal)
	row.OfferText = strings.TrimSpace(req.OfferText)
	row.Status = req.Status
	if row.Status == "" {
		row.Status = models.MarketingCampaignStatusDraft
	}
	row.Keyword = strings.TrimSpace(req.Keyword)
	row.TagsCSV = strings.Join(splitNames(req.TagsCSV), ",")
	row.DormantDays = req.DormantDays
	row.MinServiceCnt = max64(0, req.MinServiceCnt)
	row.MaxServiceCnt = max64(0, req.MaxServiceCnt)
	row.MinSpendCents = max64(0, req.MinSpendCents)
	row.MaxSpendCents = max64(0, req.MaxSpendCents)
	row.ServiceItemID = req.ServiceItemID
	row.BirthdayMonth = req.BirthdayMonth
	row.Note = strings.TrimSpace(req.Note)
	startAt, err := parseOptionalRFC3339(req.StartAt)
	if err != nil {
		return row, &apiError{msg: "start_at 格式错误，应为 RFC3339"}
	}
	endAt, err := parseOptionalRFC3339(req.EndAt)
	if err != nil {
		return row, &apiError{msg: "end_at 格式错误，应为 RFC3339"}
	}
	row.StartAt = startAt
	row.EndAt = endAt
	return row, nil
}

func campaignReasons(c models.MarketingCampaign, m models.Member, tagNames []string, serviceName string) []string {
	reasons := make([]string, 0)
	if c.DormantDays > 0 {
		reasons = append(reasons, strconv.Itoa(int(c.DormantDays))+" 天未到店")
	}
	if c.MinSpendCents > 0 {
		reasons = append(reasons, "累计消费 ≥ ¥"+strconv.FormatInt(c.MinSpendCents/100, 10))
	}
	if c.MinServiceCnt > 0 {
		reasons = append(reasons, "服务次数 ≥ "+strconv.FormatInt(c.MinServiceCnt, 10))
	}
	if len(tagNames) > 0 {
		reasons = append(reasons, "标签："+strings.Join(tagNames, "、"))
	}
	if c.ServiceItemID != nil && *c.ServiceItemID > 0 {
		if serviceName == "" {
			serviceName = "指定项目"
		}
		reasons = append(reasons, "做过："+serviceName)
	}
	if c.BirthdayMonth && m.Birthday != nil {
		reasons = append(reasons, "生日月")
	}
	if len(reasons) == 0 {
		reasons = append(reasons, "符合活动筛选条件")
	}
	return reasons
}

func splitNames(csv string) []string {
	parts := strings.Split(csv, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
