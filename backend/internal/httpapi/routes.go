package httpapi

import "github.com/gin-gonic/gin"

// RegisterRoutes 注册 API 路由
func RegisterRoutes(r *gin.Engine, deps Dependencies) {
	api := r.Group("/api/v1")

	// 登录
	authHandler := NewAuthHandler(deps)
	api.POST("/auth/login", authHandler.Login)

	// 顾客端（H5）公共接口（无需登录）
	publicPortal := NewPublicPortalHandler(deps)
	pub := api.Group("/public")
	pub.GET("/store", publicPortal.StoreInfo)
	pub.GET("/services", publicPortal.ListServices)
	pub.GET("/technicians", publicPortal.ListTechnicians)
	pub.GET("/styles", publicPortal.ListStyles)
	pub.GET("/availability", publicPortal.Availability)
	publicAuth := NewPublicAuthHandler(deps)
	pub.POST("/auth_codes", publicAuth.SendCode)
	pub.POST("/auth_verify", publicAuth.VerifyCode)
	pub.GET("/invite_code", publicPortal.InviteCode)
	pub.POST("/appointments", publicPortal.CreateAppointment)
	pub.GET("/appointments", publicPortal.ListAppointmentsByPhone)
	pub.POST("/appointments/:id/cancel", publicPortal.CancelAppointment)
	pub.POST("/appointments/:id/reschedule", publicPortal.RescheduleAppointment)
	pub.POST("/appointments/:id/remind", publicPortal.RemindAppointment)
	pub.GET("/member_center", publicPortal.MemberCenter)
	pub.POST("/reviews", publicPortal.CreateReview)
	pub.GET("/reviews", publicPortal.ListReviews)
	alarmHandler := NewAlarmHandler(deps)
	pub.GET("/alarms", alarmHandler.PublicList)

	// 需要登录的接口
	authed := api.Group("")
	authed.Use(AuthMiddleware(deps.JWTSecret))

	memberHandler := NewMemberHandler(deps)
	// 会员管理：老板/店长/前台 可操作（技师只读或不可见，后续再细化）
	members := authed.Group("/members")
	members.Use(RequirePermissions("members.manage"))
	members.GET("", memberHandler.List)
	members.POST("", memberHandler.Create)
	members.POST("/batch_tags", memberHandler.BatchTags)
	members.GET("/:id", memberHandler.Get)
	members.GET("/:id/records", memberHandler.Records)
	members.PUT("/:id", memberHandler.Update)
	members.DELETE("/:id", memberHandler.Delete)

	// 会员储值/积分（一期：门店侧后台操作）
	walletHandler := NewWalletHandler(deps)
	members.GET("/:id/wallet", walletHandler.GetWallet)
	members.GET("/:id/wallet_transactions", walletHandler.ListWalletTransactions)
	members.GET("/:id/recharge_orders", walletHandler.ListRechargeOrders)
	members.POST("/:id/recharge_orders", walletHandler.CreateRecharge)

	pointsHandler := NewPointsHandler(deps)
	members.GET("/:id/points", pointsHandler.GetPoints)
	members.GET("/:id/points_transactions", pointsHandler.ListPointsTransactions)
	members.POST("/:id/points_adjust", pointsHandler.AdjustPoints)

	// 次卡/套餐 & 卡券（会员资产）
	pkgHandler := NewPackageHandler(deps)
	members.GET("/:id/packages", pkgHandler.ListMemberPackages)
	members.POST("/:id/package_orders", pkgHandler.BuyPackage)
	members.POST("/:id/packages/:package_id/consume", pkgHandler.ConsumePackage)

	couponHandler := NewCouponHandler(deps)
	members.GET("/:id/coupons", couponHandler.ListMemberCoupons)
	members.POST("/:id/coupons/issue", couponHandler.IssueCoupon)
	members.POST("/:id/coupons/:coupon_id/void", couponHandler.VoidCoupon)

	// 充值活动（营销配置）
	rechargeCampaignHandler := NewRechargeCampaignHandler(deps)
	rechargeCampaigns := authed.Group("/recharge_campaigns")
	rechargeCampaigns.Use(RequirePermissions("marketing.manage"))
	rechargeCampaigns.GET("", rechargeCampaignHandler.List)
	rechargeCampaigns.POST("", rechargeCampaignHandler.Create)
	rechargeCampaigns.PUT("/:id", rechargeCampaignHandler.Update)
	rechargeCampaigns.DELETE("/:id", rechargeCampaignHandler.Delete)
	rechargeCampaigns.PUT("/:id/tiers", rechargeCampaignHandler.SetTiers)
	rechargeCampaigns.GET("/quote", rechargeCampaignHandler.Quote)

	marketingHandler := NewMarketingCampaignHandler(deps)
	marketingCampaigns := authed.Group("/marketing_campaigns")
	marketingCampaigns.Use(RequirePermissions("marketing.manage"))
	marketingCampaigns.GET("", marketingHandler.List)
	marketingCampaigns.POST("", marketingHandler.Create)
	marketingCampaigns.GET("/:id", marketingHandler.Get)
	marketingCampaigns.PUT("/:id", marketingHandler.Update)
	marketingCampaigns.POST("/:id/refresh_customers", marketingHandler.RefreshCustomers)
	marketingCampaigns.POST("/:id/send_notifications", marketingHandler.SendNotifications)
	marketingCampaigns.GET("/:id/customers", marketingHandler.Customers)
	marketingCampaigns.PUT("/:id/customers/:member_id", marketingHandler.UpdateCustomerStatus)

	// 会员等级
	memberLevelHandler := NewMemberLevelHandler(deps)
	levels := authed.Group("/member_levels")
	levels.Use(RequirePermissions("members.manage"))
	levels.GET("", memberLevelHandler.List)
	levels.POST("", memberLevelHandler.Create)
	levels.PUT("/:id", memberLevelHandler.Update)

	// 会员分组（保存筛选）
	segmentHandler := NewMemberSegmentHandler(deps)
	segments := authed.Group("/member_segments")
	segments.Use(RequirePermissions("members.manage"))
	segments.GET("", segmentHandler.List)
	segments.POST("", segmentHandler.Create)
	segments.PUT("/:id", segmentHandler.Update)
	segments.DELETE("/:id", segmentHandler.Delete)

	// 会员关怀配置（久未到店等）
	careHandler := NewCareConfigHandler(deps)
	care := authed.Group("/care")
	care.Use(RequirePermissions("members.manage"))
	care.GET("/config", careHandler.Get)
	care.PUT("/config", careHandler.Update)

	// 员工档案
	employeeHandler := NewEmployeeHandler(deps)
	employees := authed.Group("/employees")
	employees.Use(RequirePermissions("employees.manage"))
	employees.GET("", employeeHandler.List)
	employees.POST("", employeeHandler.Create)
	employees.PUT("/:id", employeeHandler.Update)

	// 排班/工位/班次模板
	schedulingHandler := NewSchedulingHandler(deps)
	scheduling := authed.Group("/scheduling")
	scheduling.Use(RequirePermissions("scheduling.manage"))
	scheduling.GET("/workstations", schedulingHandler.ListWorkstations)
	scheduling.POST("/workstations", schedulingHandler.CreateWorkstation)
	scheduling.PUT("/workstations/:id", schedulingHandler.UpdateWorkstation)
	scheduling.GET("/shift_templates", schedulingHandler.ListShiftTemplates)
	scheduling.POST("/shift_templates", schedulingHandler.CreateShiftTemplate)
	scheduling.PUT("/shift_templates/:id", schedulingHandler.UpdateShiftTemplate)
	scheduling.GET("/schedules", schedulingHandler.ListSchedules)
	scheduling.POST("/schedules", schedulingHandler.CreateSchedule)
	scheduling.PUT("/schedules/:id", schedulingHandler.UpdateSchedule)
	scheduling.GET("/leaves", schedulingHandler.ListLeaves)
	scheduling.POST("/leaves", schedulingHandler.CreateLeave)
	scheduling.PUT("/leaves/:id/cancel", schedulingHandler.CancelLeave)
	scheduling.GET("/availability", schedulingHandler.Availability)

	// 项目/技师/预约：同样先开放给老板/店长/前台
	serviceHandler := NewServiceHandler(deps)
	services := authed.Group("/services")
	services.Use(RequirePermissions("base.manage"))
	services.GET("/categories", serviceHandler.ListCategories)
	services.POST("/categories", serviceHandler.CreateCategory)
	services.PUT("/categories/:id", serviceHandler.UpdateCategory)
	services.GET("/items", serviceHandler.ListItems)
	services.POST("/items", serviceHandler.CreateItem)
	services.GET("/items/:id", serviceHandler.GetItem)
	services.PUT("/items/:id", serviceHandler.UpdateItem)

	technicianHandler := NewTechnicianHandler(deps)
	techs := authed.Group("/technicians")
	techs.Use(RequirePermissions("base.manage"))
	techs.GET("", technicianHandler.List)
	techs.POST("", technicianHandler.Create)
	techs.GET("/:id", technicianHandler.Get)
	techs.PUT("/:id", technicianHandler.Update)

	appointmentHandler := NewAppointmentHandler(deps)
	appts := authed.Group("/appointments")
	appts.Use(RequirePermissions("appointments.manage"))
	appts.GET("", appointmentHandler.List)
	appts.POST("", appointmentHandler.Create)
	appts.GET("/:id", appointmentHandler.Get)
	appts.PUT("/:id", appointmentHandler.Update)

	serviceRecordHandler := NewServiceRecordHandler(deps)
	serviceRecords := authed.Group("/service_records")
	serviceRecords.Use(RequirePermissions("appointments.manage", "members.manage"))
	serviceRecords.GET("", serviceRecordHandler.List)
	serviceRecords.POST("", serviceRecordHandler.Create)
	serviceRecords.GET("/:id", serviceRecordHandler.Get)
	serviceRecords.PUT("/:id", serviceRecordHandler.Update)

	// 收银订单（线下记账）
	orderHandler := NewOrderHandler(deps)
	orders := authed.Group("/orders")
	orders.Use(RequirePermissions("orders.manage"))
	orders.GET("", orderHandler.List)
	orders.GET("/export.csv", orderHandler.ExportCSV)
	orders.POST("", orderHandler.Create)
	orders.POST("/:id/pay", orderHandler.Pay)
	orders.PUT("/:id/items/:item_id/reprice", orderHandler.RepriceItem)
	orders.PUT("/:id/cancel", orderHandler.Cancel)
	orders.POST("/:id/refund", orderHandler.Refund)
	orders.GET("/:id", orderHandler.Get)

	// 提成规则（一期先做后台接口）
	commissionHandler := NewCommissionRuleHandler(deps)
	commission := authed.Group("/commission_rules")
	commission.Use(RequirePermissions("commissions.manage"))
	commission.GET("", commissionHandler.List)
	commission.POST("", commissionHandler.Create)
	commission.GET("/:id", commissionHandler.Get)
	commission.PUT("/:id", commissionHandler.Update)
	commission.PUT("/:id/activate", commissionHandler.Activate)

	// 报表（一期：技师月业绩/提成）
	reportHandler := NewReportHandler(deps)
	reports := authed.Group("/reports")
	reports.Use(RequirePermissions("reports.view"))
	reports.GET("/technician_commissions", reportHandler.TechnicianCommissionMonthly)
	reports.GET("/technician_commissions.xlsx", reportHandler.TechnicianCommissionMonthlyExport)
	reports.GET("/technician_performance", reportHandler.TechnicianPerformanceRange)
	reports.GET("/technician_performance.xlsx", reportHandler.TechnicianPerformanceRangeExport)
	reports.GET("/shift_cash_detail.xlsx", reportHandler.ShiftCashDetailExport)
	reports.GET("/inventory_analysis.xlsx", reportHandler.InventoryAnalysisExport)
	reports.GET("/liabilities", reportHandler.Liabilities)
	reports.GET("/liabilities.csv", reportHandler.LiabilitiesCSV)

	// 经营分析/结构分析
	analyticsHandler := NewAnalyticsHandler(deps)
	analytics := authed.Group("/analytics")
	analytics.Use(RequirePermissions("analytics.view"))
	analytics.GET("/payment_share", analyticsHandler.PaymentShare)
	analytics.GET("/top_services", analyticsHandler.TopServices)
	analytics.GET("/top_technicians", analyticsHandler.TopTechnicians)
	analytics.GET("/hourly_flow", analyticsHandler.HourlyFlow)
	analytics.GET("/member_analysis", analyticsHandler.MemberAnalysis)

	// 经营看板
	dashboardHandler := NewDashboardHandler(deps)
	dashboard := authed.Group("/dashboard")
	dashboard.Use(RequirePermissions("dashboard.view"))
	dashboard.GET("/overview", dashboardHandler.Overview)
	dashboard.GET("/kpis", dashboardHandler.KPIs)

	// 报警中心
	alarms := authed.Group("/alarms")
	alarms.Use(RequirePermissions("alarms.view"))
	alarms.GET("", alarmHandler.List)

	// 对账中心
	reconcileHandler := NewReconcileHandler(deps)
	reconcile := authed.Group("/reconcile")
	reconcile.Use(RequirePermissions("reconcile.view"))
	reconcile.GET("/day", reconcileHandler.Day)

	// 工资结算
	payrollHandler := NewPayrollHandler(deps)
	payroll := authed.Group("/payroll")
	payroll.Use(RequirePermissions("payroll.manage"))
	payroll.GET("/period", payrollHandler.GetOrGenerate)
	payroll.PUT("/items/:id", payrollHandler.UpdateItem)
	payroll.POST("/period/lock", payrollHandler.Lock)
	payroll.POST("/period/pay", payrollHandler.Pay)
	payroll.GET("/period/export.csv", payrollHandler.ExportCSV)

	// 业务级审计日志
	auditHandler := NewAuditHandler(deps)
	audit := authed.Group("/audit")
	audit.Use(RequirePermissions("audit.view"))
	audit.GET("/logs", auditHandler.List)

	// 通知通道（Webhook/SMS网关）+ 发件箱
	notificationHandler := NewNotificationHandler(deps)
	notifications := authed.Group("/notifications")
	notifications.Use(RequirePermissions("notifications.manage"))
	notifications.GET("/channels", notificationHandler.ListChannels)
	notifications.POST("/channels", notificationHandler.CreateChannel)
	notifications.PUT("/channels/:id", notificationHandler.UpdateChannel)
	notifications.DELETE("/channels/:id", notificationHandler.DeleteChannel)
	notifications.POST("/send", notificationHandler.Send)
	notifications.GET("/outbox", notificationHandler.ListOutbox)
	notifications.POST("/outbox/:id/retry", notificationHandler.Retry)

	// 提醒（生日/到期）
	reminderHandler := NewReminderHandler(deps)
	reminders := authed.Group("/reminders")
	reminders.Use(RequirePermissions("members.manage"))
	reminders.GET("", reminderHandler.List)

	// 台账（收入/支出）
	ledgerHandler := NewLedgerHandler(deps)
	ledger := authed.Group("/ledger")
	ledger.Use(RequirePermissions("ledger.manage"))
	ledger.GET("/categories", ledgerHandler.ListCategories)
	ledger.POST("/categories", ledgerHandler.CreateCategory)
	ledger.GET("/entries", ledgerHandler.ListEntries)
	ledger.GET("/entries/export.csv", ledgerHandler.ExportEntriesCSV)
	ledger.POST("/entries", ledgerHandler.CreateEntry)

	// 日结/交班
	shiftHandler := NewShiftHandler(deps)
	shifts := authed.Group("/shifts")
	shifts.Use(RequirePermissions("shifts.manage"))
	shifts.GET("/current", shiftHandler.GetCurrent)
	shifts.GET("/detail", shiftHandler.Detail)
	shifts.POST("/open", shiftHandler.Open)
	shifts.POST("/close", shiftHandler.Close)
	shifts.POST("/confirm", shiftHandler.Confirm)

	// 库存/耗材
	invHandler := NewInventoryHandler(deps)
	inventory := authed.Group("/inventory")
	inventory.Use(RequirePermissions("inventory.manage"))
	inventory.GET("/items", invHandler.ListItems)
	inventory.POST("/items", invHandler.CreateItem)
	inventory.GET("/items/:id", invHandler.GetItem)
	inventory.PUT("/items/:id", invHandler.UpdateItem)
	inventory.GET("/movements", invHandler.ListMovements)
	inventory.POST("/movements", invHandler.CreateMovement)
	inventory.GET("/service_item_materials", invHandler.GetServiceItemMaterials)
	inventory.PUT("/service_item_materials/:service_item_id", invHandler.SetServiceItemMaterials)

	// 库存分析
	invAnalysisHandler := NewInventoryAnalysisHandler(deps)
	inventory.GET("/analysis/overview", invAnalysisHandler.Overview)

	// 供应商/采购单
	purchaseHandler := NewPurchaseHandler(deps)
	inventory.GET("/suppliers", purchaseHandler.ListSuppliers)
	inventory.POST("/suppliers", purchaseHandler.CreateSupplier)
	inventory.PUT("/suppliers/:id", purchaseHandler.UpdateSupplier)
	inventory.GET("/purchases", purchaseHandler.ListPurchases)
	inventory.POST("/purchases", purchaseHandler.CreatePurchase)
	inventory.GET("/purchases/export.csv", purchaseHandler.ExportPurchasesCSV)
	inventory.GET("/purchases/:id", purchaseHandler.GetPurchase)
	inventory.POST("/purchases/:id/receive", purchaseHandler.ReceivePurchase)

	// 盘点单
	stocktakeHandler := NewStocktakeHandler(deps)
	inventory.GET("/stocktakes", stocktakeHandler.List)
	inventory.POST("/stocktakes", stocktakeHandler.Create)
	inventory.GET("/stocktakes/:id", stocktakeHandler.Get)
	inventory.POST("/stocktakes/:id/apply", stocktakeHandler.Apply)

	// 款式库/作品集
	styleHandler := NewStyleHandler(deps)
	styles := authed.Group("/styles")
	styles.Use(RequirePermissions("styles.manage"))
	styles.GET("", styleHandler.List)
	styles.POST("", styleHandler.Create)
	styles.GET("/:id", styleHandler.Get)
	styles.PUT("/:id", styleHandler.Update)

	styleCats := authed.Group("/style_categories")
	styleCats.Use(RequirePermissions("styles.manage"))
	styleCats.GET("", styleHandler.ListCategories)
	styleCats.POST("", styleHandler.CreateCategory)

	// 次卡/套餐商品（门店配置）
	packageProducts := authed.Group("/package_products")
	packageProducts.Use(RequirePermissions("packages.manage"))
	packageProducts.GET("", pkgHandler.ListProducts)
	packageProducts.POST("", pkgHandler.CreateProduct)
	packageProducts.PUT("/:id", pkgHandler.UpdateProduct)

	// 卡券模板（门店配置）
	couponTemplates := authed.Group("/coupon_templates")
	couponTemplates.Use(RequirePermissions("coupons.manage"))
	couponTemplates.GET("", couponHandler.ListTemplates)
	couponTemplates.POST("", couponHandler.CreateTemplate)
	couponTemplates.PUT("/:id", couponHandler.UpdateTemplate)

	// 上传（图片）
	uploadHandler := NewUploadHandler(deps)
	authed.POST("/uploads", RequirePermissions("styles.manage", "inventory.manage", "settings.store", "appointments.manage", "members.manage"), uploadHandler.UploadImage)

	// 门店信息（单店版）
	storeHandler := NewStoreHandler(deps)
	store := authed.Group("/store")
	store.Use(RequirePermissions("settings.store"))
	store.GET("", storeHandler.Get)
	store.PUT("", storeHandler.Update)

	// 规则配置
	settingsHandler := NewSettingsHandler(deps)
	settings := authed.Group("/settings")
	settings.Use(RequirePermissions("settings.rules"))
	settings.GET("/rules", settingsHandler.GetRules)
	settings.PUT("/rules", settingsHandler.UpdateRules)

	// 客户标签（CRM）
	tagHandler := NewCustomerTagHandler(deps)
	tags := authed.Group("/customer_tags")
	tags.Use(RequirePermissions("members.manage"))
	tags.GET("", tagHandler.List)
	tags.POST("", tagHandler.Create)
	tags.PUT("/:id", tagHandler.Update)
	tags.DELETE("/:id", tagHandler.Delete)

	// 权限与角色（RBAC）
	rbacHandler := NewRBACHandler(deps)
	rbac := authed.Group("/rbac")
	rbac.Use(RequirePermissions("settings.rbac"))
	rbac.GET("/permissions", rbacHandler.Permissions)
	rbac.GET("/roles", rbacHandler.Roles)
	rbac.POST("/roles", rbacHandler.CreateRole)
	rbac.GET("/roles/:id/permissions", rbacHandler.GetRolePermissions)
	rbac.PUT("/roles/:id/permissions", rbacHandler.SetRolePermissions)
	rbac.GET("/users", rbacHandler.Users)
	rbac.PUT("/users/:id/role", rbacHandler.UpdateUserRole)

	// 操作日志（审计）
	oplogHandler := NewOperationLogHandler(deps)
	oplogs := authed.Group("/operation_logs")
	oplogs.Use(RequirePermissions("audit.view"))
	oplogs.GET("", oplogHandler.List)
}
