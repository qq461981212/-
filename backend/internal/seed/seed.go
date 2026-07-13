package seed

import (
	"errors"

	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"vip-system/internal/logger"
	"vip-system/internal/models"
)

// InitAdminIfEmpty 若 users 表为空，则创建默认管理员与老板角色
func InitAdminIfEmpty(db *gorm.DB, username, password string, log *zap.Logger) error {
	var cnt int64
	if err := db.Model(&models.User{}).Count(&cnt).Error; err != nil {
		return err
	}
	if cnt > 0 {
		// 已有账号时也要补齐后续版本新增的默认配置/权限点。
		_ = initDefaultCommissionRule(db)
		_ = initDefaultLedgerCategories(db)
		_ = initDefaultStore(db)
		_ = initDefaultRulesConfig(db)
		_ = initDefaultPermissions(db)
		return nil
	}

	ownerRole := models.Role{
		Name:        "老板",
		Code:        "owner",
		Description: "门店老板（最高权限）",
	}
	if err := db.Create(&ownerRole).Error; err != nil {
		return err
	}

	// 预置常用角色（店长/前台/技师），后续可做角色管理界面
	_ = db.Create(&models.Role{Name: "店长", Code: "manager", Description: "门店店长"}).Error
	_ = db.Create(&models.Role{Name: "前台", Code: "reception", Description: "门店前台"}).Error
	_ = db.Create(&models.Role{Name: "技师", Code: "technician", Description: "技师（后续可限制权限）"}).Error

	if username == "" || password == "" {
		return errors.New("init admin username/password is empty")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	admin := models.User{
		Username:     username,
		PasswordHash: string(hash),
		Name:         "管理员",
		RoleID:       ownerRole.ID,
		IsActive:     true,
	}
	if err := db.Create(&admin).Error; err != nil {
		return err
	}

	// 默认会员等级：普通会员
	defaultLevel := models.MemberLevel{
		Name:         "普通会员",
		DiscountRate: 1.0,
		PointsRate:   0,
		IsDefault:    true,
		IsActive:     true,
	}
	_ = db.Create(&defaultLevel).Error

	// 默认提成规则（可配置）：技师月业绩阶梯
	//
	// 说明：
	// - 你已确认“阶梯档位要可配置”，所以这里只是给一个默认示例，后续可在后台调整
	// - 目前采用“月累计实付金额（分）”命中最大档位
	_ = initDefaultCommissionRule(db)

	// 默认台账分类（可配置）
	_ = initDefaultLedgerCategories(db)

	// 默认门店信息（可配置）
	_ = initDefaultStore(db)

	// 默认规则配置（可配置）
	_ = initDefaultRulesConfig(db)

	// 默认权限点 + 角色授权（可配置）
	_ = initDefaultPermissions(db)

	log.Info("seed admin created",
		logger.String("username", username),
	)
	return nil
}

func initDefaultCommissionRule(db *gorm.DB) error {
	// 若已存在启用规则，则不重复创建
	var activeCnt int64
	if err := db.Model(&models.CommissionRule{}).
		Where("type = ? AND is_active = 1", models.CommissionRuleTypeTechnicianMonthly).
		Count(&activeCnt).Error; err != nil {
		return err
	}
	if activeCnt > 0 {
		return nil
	}

	// 若没有任何规则，也给一条默认规则
	rule := models.CommissionRule{
		Name:     "默认提成规则（示例）",
		Type:     models.CommissionRuleTypeTechnicianMonthly,
		IsActive: true,
	}
	if err := db.Create(&rule).Error; err != nil {
		return err
	}

	// 随便给一组合理的示例档位（金额单位：分）
	// 0 元起：20%
	// 10000 元起：25%
	// 30000 元起：30%
	tiers := []models.CommissionRuleTier{
		{RuleID: rule.ID, MinAmountCents: 0, Rate: 0.2000},
		{RuleID: rule.ID, MinAmountCents: 10000 * 100, Rate: 0.2500},
		{RuleID: rule.ID, MinAmountCents: 30000 * 100, Rate: 0.3000},
	}
	for _, t := range tiers {
		if err := db.Create(&t).Error; err != nil {
			return err
		}
	}
	return nil
}

func initDefaultLedgerCategories(db *gorm.DB) error {
	// 仅当没有任何分类时才初始化
	var cnt int64
	if err := db.Model(&models.LedgerCategory{}).Count(&cnt).Error; err != nil {
		return err
	}
	if cnt > 0 {
		return nil
	}

	// 收入分类
	incomes := []string{"收银收入", "充值收入", "次卡/套餐收入", "其他收入"}
	for i, name := range incomes {
		_ = db.Create(&models.LedgerCategory{
			Type:     models.LedgerTypeIncome,
			Name:     name,
			Sort:     int32(100 - i),
			IsActive: true,
		}).Error
	}
	// 支出分类
	expenses := []string{"耗材采购", "房租水电", "工资支出", "营销费用", "其他支出"}
	for i, name := range expenses {
		_ = db.Create(&models.LedgerCategory{
			Type:     models.LedgerTypeExpense,
			Name:     name,
			Sort:     int32(100 - i),
			IsActive: true,
		}).Error
	}
	return nil
}

func initDefaultStore(db *gorm.DB) error {
	var cnt int64
	if err := db.Model(&models.Store{}).Count(&cnt).Error; err != nil {
		return err
	}
	if cnt > 0 {
		return nil
	}
	s := models.Store{
		Name:          "我的美甲美睫店",
		Phone:         "",
		Address:       "",
		BusinessHours: "10:00-22:00",
		Notice:        "欢迎光临～可提前预约，避免排队。",
		LogoURL:       "",
	}
	return db.Create(&s).Error
}

func initDefaultRulesConfig(db *gorm.DB) error {
	var cnt int64
	if err := db.Model(&models.SystemSetting{}).Where("`key` = ?", "rules_config").Count(&cnt).Error; err != nil {
		return err
	}
	if cnt > 0 {
		return nil
	}

	// 默认规则配置（后续可在后台修改）
	valueJSON := `{"allow_manual_discount":true,"rounding_rule":"none","deposit_enabled":false,"default_deposit_cents":0,"default_deposit_rate":0,"refund_enabled":false,"refund_fee_rate":0,"refund_max_days":0}`
	row := models.SystemSetting{Key: "rules_config", ValueJSON: valueJSON}
	return db.Create(&row).Error
}

func initDefaultPermissions(db *gorm.DB) error {
	// 说明：
	// - 早期版本是“permissions 表非空则不再 seed”，会导致后续新增权限点无法自动补齐
	// - 这里改为“按 code 补齐缺失权限点 + 缺失授权”，不删除已有数据

	// 基础权限点（一期先覆盖现有模块，后续可扩展；新增权限请追加到这里）
	perms := []models.Permission{
		{Code: "settings.store", Name: "门店信息配置", Group: "系统设置", IsActive: true},
		{Code: "settings.rules", Name: "规则配置", Group: "系统设置", IsActive: true},
		{Code: "settings.rbac", Name: "权限与角色管理", Group: "系统设置", IsActive: true},
		{Code: "dashboard.view", Name: "经营看板查看", Group: "看板", IsActive: true},
		{Code: "alarms.view", Name: "报警中心查看", Group: "看板", IsActive: true},
		{Code: "analytics.view", Name: "经营分析查看", Group: "报表", IsActive: true},
		{Code: "base.manage", Name: "基础资料管理", Group: "基础资料", IsActive: true},
		{Code: "scheduling.manage", Name: "排班管理", Group: "预约", IsActive: true},
		{Code: "members.manage", Name: "会员管理", Group: "会员", IsActive: true},
		{Code: "appointments.manage", Name: "预约管理", Group: "预约", IsActive: true},
		{Code: "orders.manage", Name: "收银订单", Group: "收银", IsActive: true},
		{Code: "wallet.manage", Name: "储值/充值管理", Group: "会员", IsActive: true},
		{Code: "points.manage", Name: "积分管理", Group: "会员", IsActive: true},
		{Code: "packages.manage", Name: "次卡/套餐管理", Group: "会员", IsActive: true},
		{Code: "coupons.manage", Name: "卡券管理", Group: "会员", IsActive: true},
		{Code: "inventory.manage", Name: "库存管理", Group: "库存", IsActive: true},
		{Code: "styles.manage", Name: "款式库管理", Group: "款式", IsActive: true},
		{Code: "commissions.manage", Name: "提成规则管理", Group: "提成", IsActive: true},
		{Code: "reports.view", Name: "报表查看", Group: "报表", IsActive: true},
		{Code: "ledger.manage", Name: "台账管理", Group: "财务", IsActive: true},
		{Code: "shifts.manage", Name: "日结/交班", Group: "财务", IsActive: true},
		{Code: "reconcile.view", Name: "对账中心查看", Group: "财务", IsActive: true},
		{Code: "payroll.manage", Name: "工资结算管理", Group: "财务", IsActive: true},
		{Code: "employees.manage", Name: "员工档案管理", Group: "员工", IsActive: true},
		{Code: "marketing.manage", Name: "营销活动管理", Group: "营销", IsActive: true},
		{Code: "notifications.manage", Name: "通知通道管理", Group: "通知", IsActive: true},
		{Code: "audit.view", Name: "审计日志查看", Group: "审计", IsActive: true},
	}

	ensurePerm := func(p models.Permission) {
		var existing models.Permission
		err := db.Where("code = ?", p.Code).First(&existing).Error
		if err == nil {
			return
		}
		if err == gorm.ErrRecordNotFound {
			_ = db.Create(&p).Error
		}
	}
	for _, p := range perms {
		ensurePerm(p)
	}

	// 给 owner 角色默认全开；manager 次之；reception 基础操作；technician 只读（后续再细分）
	var roles []models.Role
	_ = db.Find(&roles).Error

	allCodes := make([]string, 0, len(perms))
	for _, p := range perms {
		allCodes = append(allCodes, p.Code)
	}

	ensureRolePerm := func(roleID uint64, code string) {
		var rp models.RolePermission
		err := db.Where("role_id = ? AND permission_code = ?", roleID, code).First(&rp).Error
		if err == nil {
			return
		}
		if err == gorm.ErrRecordNotFound {
			_ = db.Create(&models.RolePermission{RoleID: roleID, PermissionCode: code}).Error
		}
	}
	assign := func(roleID uint64, codes []string) {
		for _, c := range codes {
			ensureRolePerm(roleID, c)
		}
	}

	for _, r := range roles {
		switch r.Code {
		case "owner":
			assign(r.ID, allCodes)
		case "manager":
			assign(r.ID, allCodes)
		case "reception":
			assign(r.ID, []string{
				"dashboard.view",
				"members.manage", "appointments.manage", "orders.manage",
				"wallet.manage", "points.manage",
				"packages.manage", "coupons.manage",
				"inventory.manage", "styles.manage", "ledger.manage", "shifts.manage",
				"base.manage", "scheduling.manage",
			})
		case "technician":
			assign(r.ID, []string{
				"appointments.manage", "styles.manage", "alarms.view",
			})
		}
	}

	return nil
}
