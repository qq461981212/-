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

// PointsHandler 积分体系（查询、明细、手工调整）
type PointsHandler struct {
	deps Dependencies
}

func NewPointsHandler(deps Dependencies) *PointsHandler {
	return &PointsHandler{deps: deps}
}

// GetPoints 获取会员积分账户
// GET /api/v1/members/:id/points
func (h *PointsHandler) GetPoints(c *gin.Context) {
	memberID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || memberID == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}

	// 会员必须存在
	var m models.Member
	if err := h.deps.DB.First(&m, memberID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			Fail(c, CodeBadRequest, "会员不存在")
			return
		}
		Fail(c, CodeInternal, "查询失败")
		return
	}

	var p models.MemberPoints
	if err := h.deps.DB.Where("member_id = ?", memberID).First(&p).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			OK(c, models.MemberPoints{MemberID: memberID, Points: 0})
			return
		}
		Fail(c, CodeInternal, "查询失败")
		return
	}
	OK(c, p)
}

// ListPointsTransactions 积分明细
// GET /api/v1/members/:id/points_transactions?page=1&page_size=50
func (h *PointsHandler) ListPointsTransactions(c *gin.Context) {
	memberID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || memberID == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 200 {
		pageSize = 50
	}

	q := h.deps.DB.Model(&models.PointsTransaction{}).Where("member_id = ?", memberID)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}
	var rows []models.PointsTransaction
	if err := q.Order("occurred_at DESC, id DESC").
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

type pointsAdjustReq struct {
	Delta int64  `json:"delta"` // 正数=增加，负数=扣减
	Note  string `json:"note"`
}

// AdjustPoints 手工调整积分（用于补录/纠错）
// POST /api/v1/members/:id/points_adjust
func (h *PointsHandler) AdjustPoints(c *gin.Context) {
	memberID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || memberID == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}

	var req pointsAdjustReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	if req.Delta == 0 {
		Fail(c, CodeBadRequest, "delta 不能为 0")
		return
	}

	// 会员必须存在
	var m models.Member
	if err := h.deps.DB.First(&m, memberID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			Fail(c, CodeBadRequest, "会员不存在")
			return
		}
		Fail(c, CodeInternal, "查询失败")
		return
	}

	now := time.Now()
	note := strings.TrimSpace(req.Note)
	if note == "" {
		note = "手工调整积分"
	}

	var after int64
	err = h.deps.DB.Transaction(func(tx *gorm.DB) error {
		var p models.MemberPoints
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("member_id = ?", memberID).First(&p).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				p = models.MemberPoints{MemberID: memberID, Points: 0}
				if err := tx.Create(&p).Error; err != nil {
					return err
				}
			} else {
				return err
			}
		}

		after = p.Points + req.Delta
		if after < 0 {
			after = 0
		}
		if err := tx.Model(&models.MemberPoints{}).Where("id = ?", p.ID).Update("points", after).Error; err != nil {
			return err
		}

		txnType := models.PointsTxnTypeAdjust
		if req.Delta < 0 {
			txnType = models.PointsTxnTypeSpend
		} else {
			txnType = models.PointsTxnTypeAdjust
		}
		pt := models.PointsTransaction{
			MemberID:   memberID,
			Type:       txnType,
			Delta:      req.Delta,
			After:      after,
			Note:       note,
			OccurredAt: now,
		}
		return tx.Create(&pt).Error
	})
	if err != nil {
		Fail(c, CodeInternal, "调整失败")
		return
	}

	OK(c, gin.H{
		"member_id": memberID,
		"points":    after,
	})
}
