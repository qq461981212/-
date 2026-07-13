package httpapi

import (
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"vip-system/internal/models"
)

type RechargeCampaignHandler struct {
	deps Dependencies
}

func NewRechargeCampaignHandler(deps Dependencies) *RechargeCampaignHandler {
	return &RechargeCampaignHandler{deps: deps}
}

func (h *RechargeCampaignHandler) List(c *gin.Context) {
	var rows []models.RechargeCampaign
	_ = h.deps.DB.Order("is_active DESC, id DESC").Find(&rows).Error
	OK(c, gin.H{"list": rows})
}

type campaignUpsertReq struct {
	Name        string `json:"name"`
	StartAt     string `json:"start_at"` // RFC3339 可空
	EndAt       string `json:"end_at"`
	WeekdaysCSV string `json:"weekdays_csv"`
	DayOfMonth  int32  `json:"day_of_month"`
	IsActive    *bool  `json:"is_active"`
	Note        string `json:"note"`
}

func parseOptionalTime(s string) (*time.Time, error) {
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

func (h *RechargeCampaignHandler) Create(c *gin.Context) {
	var req campaignUpsertReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		Fail(c, CodeBadRequest, "名称不能为空")
		return
	}
	startAt, err := parseOptionalTime(req.StartAt)
	if err != nil {
		Fail(c, CodeBadRequest, "start_at 格式错误（RFC3339）")
		return
	}
	endAt, err := parseOptionalTime(req.EndAt)
	if err != nil {
		Fail(c, CodeBadRequest, "end_at 格式错误（RFC3339）")
		return
	}
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	row := models.RechargeCampaign{
		Name:        name,
		StartAt:     startAt,
		EndAt:       endAt,
		WeekdaysCSV: strings.TrimSpace(req.WeekdaysCSV),
		DayOfMonth:  req.DayOfMonth,
		IsActive:    active,
		Note:        strings.TrimSpace(req.Note),
	}
	if err := h.deps.DB.Create(&row).Error; err != nil {
		Fail(c, CodeInternal, "创建失败")
		return
	}
	OK(c, row)
}

func (h *RechargeCampaignHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var req campaignUpsertReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	updates := map[string]any{}
	if strings.TrimSpace(req.Name) != "" {
		updates["name"] = strings.TrimSpace(req.Name)
	}
	if req.StartAt != "" {
		t, err := parseOptionalTime(req.StartAt)
		if err != nil {
			Fail(c, CodeBadRequest, "start_at 格式错误（RFC3339）")
			return
		}
		updates["start_at"] = t
	}
	if req.EndAt != "" {
		t, err := parseOptionalTime(req.EndAt)
		if err != nil {
			Fail(c, CodeBadRequest, "end_at 格式错误（RFC3339）")
			return
		}
		updates["end_at"] = t
	}
	updates["weekdays_csv"] = strings.TrimSpace(req.WeekdaysCSV)
	updates["day_of_month"] = req.DayOfMonth
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	updates["note"] = strings.TrimSpace(req.Note)

	if err := h.deps.DB.Model(&models.RechargeCampaign{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		Fail(c, CodeInternal, "更新失败")
		return
	}
	OK(c, gin.H{"ok": true})
}

func (h *RechargeCampaignHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	err = h.deps.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("campaign_id = ?", id).Delete(&models.RechargeCampaignTier{}).Error; err != nil {
			return err
		}
		return tx.Where("id = ?", id).Delete(&models.RechargeCampaign{}).Error
	})
	if err != nil {
		Fail(c, CodeInternal, "删除失败")
		return
	}
	OK(c, gin.H{"ok": true})
}

// SetTiers 覆盖式设置阶梯
// PUT /api/v1/recharge_campaigns/:id/tiers
func (h *RechargeCampaignHandler) SetTiers(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var req []models.RechargeCampaignTier
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	err = h.deps.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("campaign_id = ?", id).Delete(&models.RechargeCampaignTier{}).Error; err != nil {
			return err
		}
		for _, r := range req {
			if r.PayCentsThreshold <= 0 || r.GiftCents < 0 {
				continue
			}
			row := models.RechargeCampaignTier{
				CampaignID:        id,
				PayCentsThreshold: r.PayCentsThreshold,
				GiftCents:         r.GiftCents,
			}
			if err := tx.Create(&row).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		Fail(c, CodeInternal, "保存失败")
		return
	}
	OK(c, gin.H{"ok": true})
}

// Quote 计算某金额在当前活动下可赠送多少
// GET /api/v1/recharge_campaigns/quote?pay_cents=20000
func (h *RechargeCampaignHandler) Quote(c *gin.Context) {
	pay, _ := strconv.ParseInt(strings.TrimSpace(c.Query("pay_cents")), 10, 64)
	if pay <= 0 {
		OK(c, gin.H{"gift_cents": 0})
		return
	}
	gift, campID, campName := calcRechargeGift(h.deps.DB, time.Now(), pay)
	OK(c, gin.H{"gift_cents": gift, "campaign_id": campID, "campaign_name": campName})
}
