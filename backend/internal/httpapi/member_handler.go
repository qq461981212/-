package httpapi

import (
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"vip-system/internal/models"
)

// MemberHandler 会员管理（基础 CRUD）
type MemberHandler struct {
	deps Dependencies
}

func NewMemberHandler(deps Dependencies) *MemberHandler {
	return &MemberHandler{deps: deps}
}

type memberCreateReq struct {
	Name              string   `json:"name"`
	Phone             string   `json:"phone"`
	AvatarURL         string   `json:"avatar_url"`
	Gender            string   `json:"gender"` // female/male/unknown
	Birthday          string   `json:"birthday"`
	MemberLevelID     uint64   `json:"member_level_id"`
	Source            string   `json:"source"`
	Note              string   `json:"note"`
	Preferences       string   `json:"preferences"`
	Contraindications string   `json:"contraindications"`
	Tags              []string `json:"tags"`
}

type memberUpdateReq struct {
	Name              *string  `json:"name"`
	AvatarURL         *string  `json:"avatar_url"`
	Gender            *string  `json:"gender"`
	Birthday          *string  `json:"birthday"`
	MemberLevelID     *uint64  `json:"member_level_id"`
	Source            *string  `json:"source"`
	Note              *string  `json:"note"`
	Preferences       *string  `json:"preferences"`
	Contraindications *string  `json:"contraindications"`
	Tags              []string `json:"tags"` // 覆盖式
	IsActive          *bool    `json:"is_active"`
}

// List 会员列表（支持分页与简单搜索）
// GET /api/v1/members?page=1&page_size=20&keyword=xxx
func (h *MemberHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	keyword := strings.TrimSpace(c.Query("keyword"))
	tag := strings.TrimSpace(c.Query("tag"))
	tagsCSV := strings.TrimSpace(c.Query("tags")) // 逗号分隔，任一命中
	segmentIDStr := strings.TrimSpace(c.Query("segment_id"))
	minServiceCnt, _ := strconv.ParseInt(strings.TrimSpace(c.Query("min_service_count")), 10, 64)
	maxServiceCnt, _ := strconv.ParseInt(strings.TrimSpace(c.Query("max_service_count")), 10, 64)
	minSpendCents, _ := strconv.ParseInt(strings.TrimSpace(c.Query("min_spend_cents")), 10, 64)
	maxSpendCents, _ := strconv.ParseInt(strings.TrimSpace(c.Query("max_spend_cents")), 10, 64)
	dormantDays, _ := strconv.Atoi(strings.TrimSpace(c.Query("dormant_days")))

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}

	q := h.deps.DB.Model(&models.Member{})
	// 分组（保存筛选）优先于显式参数：segment_id 可复用 keyword/tags
	if segmentIDStr != "" {
		if sid, _ := strconv.ParseUint(segmentIDStr, 10, 64); sid > 0 {
			var seg models.MemberSegment
			if err := h.deps.DB.First(&seg, sid).Error; err == nil {
				if strings.TrimSpace(seg.Keyword) != "" && keyword == "" {
					keyword = strings.TrimSpace(seg.Keyword)
				}
				if strings.TrimSpace(seg.TagsCSV) != "" && tagsCSV == "" && tag == "" {
					tagsCSV = strings.TrimSpace(seg.TagsCSV)
				}
				if minServiceCnt <= 0 {
					minServiceCnt = seg.MinServiceCnt
				}
				if maxServiceCnt <= 0 {
					maxServiceCnt = seg.MaxServiceCnt
				}
				if minSpendCents <= 0 {
					minSpendCents = seg.MinSpendCents
				}
				if maxSpendCents <= 0 {
					maxSpendCents = seg.MaxSpendCents
				}
				if dormantDays <= 0 {
					dormantDays = int(seg.DormantDays)
				}
			}
		}
	}
	if keyword != "" {
		like := "%" + keyword + "%"
		q = q.Where("members.phone LIKE ? OR members.name LIKE ?", like, like)
	}
	if minServiceCnt > 0 {
		q = q.Where("members.service_count >= ?", minServiceCnt)
	}
	if maxServiceCnt > 0 {
		q = q.Where("members.service_count <= ?", maxServiceCnt)
	}
	if minSpendCents > 0 {
		q = q.Where("members.total_spend_cents >= ?", minSpendCents)
	}
	if maxSpendCents > 0 {
		q = q.Where("members.total_spend_cents <= ?", maxSpendCents)
	}
	if dormantDays > 0 {
		threshold := time.Now().AddDate(0, 0, -dormantDays)
		q = q.Where("COALESCE(members.last_visit_at, members.created_at) <= ?", threshold)
	}
	if tag != "" {
		// 通过标签名过滤（join member_tag_relations + customer_tags）
		q = q.Joins("JOIN member_tag_relations mtr ON mtr.member_id = members.id").
			Joins("JOIN customer_tags ct ON ct.id = mtr.tag_id").
			Where("ct.name = ?", tag).
			Group("members.id")
	}
	if tagsCSV != "" {
		names := make([]string, 0)
		for _, n := range strings.Split(tagsCSV, ",") {
			n = strings.TrimSpace(n)
			if n != "" {
				names = append(names, n)
			}
		}
		if len(names) > 0 {
			q = q.Joins("JOIN member_tag_relations mtr2 ON mtr2.member_id = members.id").
				Joins("JOIN customer_tags ct2 ON ct2.id = mtr2.tag_id").
				Where("ct2.name IN ?", names).
				Group("members.id")
		}
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}

	var rows []models.Member
	if err := q.Order("id DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}

	OK(c, gin.H{
		"list":      rows,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

type memberBatchTagsReq struct {
	MemberIDs  []uint64 `json:"member_ids"`
	AddTags    []string `json:"add_tags"`
	RemoveTags []string `json:"remove_tags"`
}

// BatchTags 批量打标/去标
// POST /api/v1/members/batch_tags
func (h *MemberHandler) BatchTags(c *gin.Context) {
	var req memberBatchTagsReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	if len(req.MemberIDs) == 0 {
		Fail(c, CodeBadRequest, "member_ids 不能为空")
		return
	}
	add := make([]string, 0)
	for _, t := range req.AddTags {
		t = strings.TrimSpace(t)
		if t != "" {
			add = append(add, t)
		}
	}
	rem := make([]string, 0)
	for _, t := range req.RemoveTags {
		t = strings.TrimSpace(t)
		if t != "" {
			rem = append(rem, t)
		}
	}
	if len(add) == 0 && len(rem) == 0 {
		Fail(c, CodeBadRequest, "add_tags/remove_tags 至少一个不为空")
		return
	}

	err := h.deps.DB.Transaction(func(tx *gorm.DB) error {
		// 确保标签存在
		tagIDByName := map[string]uint64{}
		ensure := func(name string) (uint64, error) {
			if id, ok := tagIDByName[name]; ok {
				return id, nil
			}
			var tag models.CustomerTag
			if err := tx.Where("name = ?", name).First(&tag).Error; err != nil {
				if err == gorm.ErrRecordNotFound {
					tag = models.CustomerTag{Name: name}
					if err := tx.Create(&tag).Error; err != nil {
						return 0, err
					}
				} else {
					return 0, err
				}
			}
			tagIDByName[name] = tag.ID
			return tag.ID, nil
		}

		for _, mid := range req.MemberIDs {
			if mid == 0 {
				continue
			}
			for _, n := range add {
				tid, err := ensure(n)
				if err != nil {
					return err
				}
				var cnt int64
				_ = tx.Model(&models.MemberTagRelation{}).Where("member_id = ? AND tag_id = ?", mid, tid).Count(&cnt).Error
				if cnt == 0 {
					if err := tx.Create(&models.MemberTagRelation{MemberID: mid, TagID: tid}).Error; err != nil {
						return err
					}
				}
			}
			for _, n := range rem {
				tid, err := ensure(n)
				if err != nil {
					return err
				}
				if err := tx.Where("member_id = ? AND tag_id = ?", mid, tid).Delete(&models.MemberTagRelation{}).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		Fail(c, CodeInternal, "操作失败")
		return
	}

	WriteAuditLog(h.deps.DB, h.deps.Logger, c, "member_batch_tags", "member", 0,
		gin.H{"member_ids": req.MemberIDs},
		gin.H{"add_tags": add, "remove_tags": rem},
		"批量打标/去标",
	)
	OK(c, gin.H{"ok": true})
}

// Create 新增会员
func (h *MemberHandler) Create(c *gin.Context) {
	var req memberCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	if strings.TrimSpace(req.Phone) == "" {
		Fail(c, CodeBadRequest, "手机号不能为空")
		return
	}
	if req.MemberLevelID == 0 {
		// 允许前端不传：使用默认等级
		var level models.MemberLevel
		if err := h.deps.DB.Where("is_default = 1 AND is_active = 1").First(&level).Error; err == nil {
			req.MemberLevelID = level.ID
		}
	}
	if req.MemberLevelID == 0 {
		Fail(c, CodeBadRequest, "会员等级不能为空")
		return
	}

	var birthdayPtr *time.Time
	if strings.TrimSpace(req.Birthday) != "" {
		// 统一用 YYYY-MM-DD
		t, err := time.Parse("2006-01-02", req.Birthday)
		if err != nil {
			Fail(c, CodeBadRequest, "生日格式错误，应为 YYYY-MM-DD")
			return
		}
		birthdayPtr = &t
	}

	m := models.Member{
		Name:              strings.TrimSpace(req.Name),
		Phone:             strings.TrimSpace(req.Phone),
		AvatarURL:         strings.TrimSpace(req.AvatarURL),
		Gender:            strings.TrimSpace(req.Gender),
		Birthday:          birthdayPtr,
		MemberLevelID:     req.MemberLevelID,
		Source:            strings.TrimSpace(req.Source),
		Note:              strings.TrimSpace(req.Note),
		Preferences:       strings.TrimSpace(req.Preferences),
		Contraindications: strings.TrimSpace(req.Contraindications),
		IsActive:          true,
	}
	if m.Gender == "" {
		m.Gender = "unknown"
	}

	err := h.deps.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&m).Error; err != nil {
			return err
		}
		return replaceMemberTags(tx, m.ID, req.Tags)
	})
	if err != nil {
		Fail(c, CodeBadRequest, "创建失败（可能手机号已存在）")
		return
	}
	OK(c, gin.H{"member": m, "tags": req.Tags})
}

// Get 获取会员详情
func (h *MemberHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}

	var m models.Member
	if err := h.deps.DB.First(&m, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			Fail(c, CodeBadRequest, "会员不存在")
			return
		}
		Fail(c, CodeInternal, "查询失败")
		return
	}
	tags, _ := getMemberTags(h.deps.DB, m.ID)
	OK(c, gin.H{"member": m, "tags": tags})
}

// Records 客户记录聚合视图（到店/消费/退款/挂账）
// GET /api/v1/members/:id/records
func (h *MemberHandler) Records(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}

	// 订单（消费/挂账）
	var orders []models.Order
	_ = h.deps.DB.Where("member_id = ?", id).
		Order("COALESCE(paid_at, created_at) DESC, id DESC").
		Limit(100).
		Find(&orders).Error

	// 退款明细：按订单 id 过滤
	orderIDs := make([]uint64, 0, len(orders))
	for _, o := range orders {
		orderIDs = append(orderIDs, o.ID)
	}
	var refunds []models.OrderRefund
	if len(orderIDs) > 0 {
		_ = h.deps.DB.Where("order_id IN ?", orderIDs).Order("occurred_at DESC, id DESC").Limit(200).Find(&refunds).Error
	}

	// 预约/到店记录
	var appts []models.Appointment
	_ = h.deps.DB.Where("member_id = ?", id).Order("start_at DESC, id DESC").Limit(100).Find(&appts).Error

	// 服务履约记录（客户偏好/图片/下次建议）
	var serviceRecords []models.ServiceRecord
	_ = h.deps.DB.Where("member_id = ?", id).
		Order("COALESCE(finished_at, started_at, created_at) DESC, id DESC").
		Limit(100).
		Find(&serviceRecords).Error
	serviceRecordIDs := make([]uint64, 0, len(serviceRecords))
	for _, r := range serviceRecords {
		serviceRecordIDs = append(serviceRecordIDs, r.ID)
	}
	var serviceRecordItems []models.ServiceRecordItem
	var serviceRecordImages []models.ServiceRecordImage
	if len(serviceRecordIDs) > 0 {
		_ = h.deps.DB.Where("service_record_id IN ?", serviceRecordIDs).Order("id ASC").Find(&serviceRecordItems).Error
		_ = h.deps.DB.Where("service_record_id IN ?", serviceRecordIDs).Order("sort ASC, id ASC").Find(&serviceRecordImages).Error
	}

	// 钱包流水
	var wtx []models.WalletTransaction
	_ = h.deps.DB.Where("member_id = ?", id).Order("occurred_at DESC, id DESC").Limit(200).Find(&wtx).Error

	// 积分流水
	var ptx []models.PointsTransaction
	_ = h.deps.DB.Where("member_id = ?", id).Order("occurred_at DESC, id DESC").Limit(200).Find(&ptx).Error

	// 套餐消耗记录
	var pkgConsume []models.PackageConsumeRecord
	_ = h.deps.DB.Where("member_id = ?", id).Order("occurred_at DESC, id DESC").Limit(200).Find(&pkgConsume).Error

	OK(c, gin.H{
		"orders":                orders,
		"refunds":               refunds,
		"appointments":          appts,
		"service_records":       serviceRecords,
		"service_record_items":  serviceRecordItems,
		"service_record_images": serviceRecordImages,
		"wallet_txns":           wtx,
		"points_txns":           ptx,
		"package_consumes":      pkgConsume,
	})
}

// Update 更新会员
func (h *MemberHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}

	// 业务级审计：更新前快照
	var before models.Member
	_ = h.deps.DB.First(&before, id).Error

	var req memberUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}

	updates := map[string]any{}
	if req.Name != nil {
		updates["name"] = strings.TrimSpace(*req.Name)
	}
	if req.AvatarURL != nil {
		updates["avatar_url"] = strings.TrimSpace(*req.AvatarURL)
	}
	if req.Gender != nil {
		g := strings.TrimSpace(*req.Gender)
		if g == "" {
			g = "unknown"
		}
		updates["gender"] = g
	}
	if req.Birthday != nil {
		bs := strings.TrimSpace(*req.Birthday)
		if bs == "" {
			updates["birthday"] = nil
		} else {
			t, err := time.Parse("2006-01-02", bs)
			if err != nil {
				Fail(c, CodeBadRequest, "生日格式错误，应为 YYYY-MM-DD")
				return
			}
			updates["birthday"] = &t
		}
	}
	if req.MemberLevelID != nil && *req.MemberLevelID > 0 {
		updates["member_level_id"] = *req.MemberLevelID
	}
	if req.Source != nil {
		updates["source"] = strings.TrimSpace(*req.Source)
	}
	if req.Note != nil {
		updates["note"] = strings.TrimSpace(*req.Note)
	}
	if req.Preferences != nil {
		updates["preferences"] = strings.TrimSpace(*req.Preferences)
	}
	if req.Contraindications != nil {
		updates["contraindications"] = strings.TrimSpace(*req.Contraindications)
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}

	if len(updates) == 0 && req.Tags == nil {
		Fail(c, CodeBadRequest, "没有可更新字段")
		return
	}

	err = h.deps.DB.Transaction(func(tx *gorm.DB) error {
		if len(updates) > 0 {
			if err := tx.Model(&models.Member{}).Where("id = ?", id).Updates(updates).Error; err != nil {
				return err
			}
		}
		if req.Tags != nil {
			if err := replaceMemberTags(tx, id, req.Tags); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		Fail(c, CodeInternal, "更新失败")
		return
	}

	var m models.Member
	_ = h.deps.DB.First(&m, id).Error
	tags, _ := getMemberTags(h.deps.DB, m.ID)
	// 业务级审计：会员档案变更（偏好/禁忌/等级等）
	WriteAuditLog(h.deps.DB, h.deps.Logger, c, "member_update", "member", id, before, gin.H{"member": m, "tags": tags}, "更新会员档案")
	OK(c, gin.H{"member": m, "tags": tags})
}

func getMemberTags(db *gorm.DB, memberID uint64) ([]string, error) {
	var rels []models.MemberTagRelation
	if err := db.Where("member_id = ?", memberID).Find(&rels).Error; err != nil {
		return nil, err
	}
	tagIDs := make([]uint64, 0, len(rels))
	for _, r := range rels {
		tagIDs = append(tagIDs, r.TagID)
	}
	if len(tagIDs) == 0 {
		return []string{}, nil
	}
	var tags []models.CustomerTag
	if err := db.Where("id IN ?", tagIDs).Find(&tags).Error; err != nil {
		return nil, err
	}
	out := make([]string, 0, len(tags))
	for _, t := range tags {
		out = append(out, t.Name)
	}
	return out, nil
}

func replaceMemberTags(tx *gorm.DB, memberID uint64, names []string) error {
	if err := tx.Where("member_id = ?", memberID).Delete(&models.MemberTagRelation{}).Error; err != nil {
		return err
	}
	for _, n := range names {
		n = strings.TrimSpace(n)
		if n == "" {
			continue
		}
		var tag models.CustomerTag
		if err := tx.Where("name = ?", n).First(&tag).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				tag = models.CustomerTag{Name: n}
				if err := tx.Create(&tag).Error; err != nil {
					return err
				}
			} else {
				return err
			}
		}
		rel := models.MemberTagRelation{MemberID: memberID, TagID: tag.ID}
		if err := tx.Create(&rel).Error; err != nil {
			return err
		}
	}
	return nil
}

// Delete 删除会员（软删：is_active=0）
func (h *MemberHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}

	if err := h.deps.DB.Model(&models.Member{}).Where("id = ?", id).Update("is_active", false).Error; err != nil {
		Fail(c, CodeInternal, "删除失败")
		return
	}
	OK(c, gin.H{"ok": true})
}
