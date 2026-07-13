import { createRouter, createWebHistory } from 'vue-router'
import { getToken } from '../services/auth'

import LoginPage from '../views/LoginPage.vue'
import AdminLayout from '../views/layouts/AdminLayout.vue'
import DashboardPage from '../views/DashboardPage.vue'
import AnalyticsPage from '../views/AnalyticsPage.vue'
import AlarmsPage from '../views/AlarmsPage.vue'
import TvPage from '../views/TvPage.vue'
import MembersListPage from '../views/members/MembersListPage.vue'
import MemberEditPage from '../views/members/MemberEditPage.vue'
import MemberRechargePage from '../views/members/MemberRechargePage.vue'
import MemberAssetsPage from '../views/members/MemberAssetsPage.vue'
import MemberRecordsPage from '../views/members/MemberRecordsPage.vue'
import OrdersListPage from '../views/orders/OrdersListPage.vue'
import OrderCreatePage from '../views/orders/OrderCreatePage.vue'
import OrderDetailPage from '../views/orders/OrderDetailPage.vue'
import OrderReceiptPage from '../views/orders/OrderReceiptPage.vue'
import CouponTemplatesPage from '../views/settings/CouponTemplatesPage.vue'
import CouponTemplateEditPage from '../views/settings/CouponTemplateEditPage.vue'
import PackageProductsPage from '../views/settings/PackageProductsPage.vue'
import PackageProductEditPage from '../views/settings/PackageProductEditPage.vue'
import ServicesPage from '../views/base/ServicesPage.vue'
import TechniciansPage from '../views/base/TechniciansPage.vue'
import AppointmentsPage from '../views/base/AppointmentsPage.vue'
import StylesPage from '../views/base/StylesPage.vue'
import SchedulingPage from '../views/base/SchedulingPage.vue'
import InventoryItemsPage from '../views/inventory/InventoryItemsPage.vue'
import InventoryMovementsPage from '../views/inventory/InventoryMovementsPage.vue'
import InventoryAnalysisPage from '../views/inventory/InventoryAnalysisPage.vue'
import SuppliersPage from '../views/inventory/SuppliersPage.vue'
import PurchasesPage from '../views/inventory/PurchasesPage.vue'
import PurchaseDetailPage from '../views/inventory/PurchaseDetailPage.vue'
import StocktakesPage from '../views/inventory/StocktakesPage.vue'
import StocktakeDetailPage from '../views/inventory/StocktakeDetailPage.vue'
import ServiceItemMaterialsPage from '../views/inventory/ServiceItemMaterialsPage.vue'
import LedgerPage from '../views/finance/LedgerPage.vue'
import ShiftsPage from '../views/finance/ShiftsPage.vue'
import CommissionRulesPage from '../views/finance/CommissionRulesPage.vue'
import ReportsPage from '../views/finance/ReportsPage.vue'
import ReconcilePage from '../views/finance/ReconcilePage.vue'
import LiabilitiesPage from '../views/finance/LiabilitiesPage.vue'
import PayrollPage from '../views/finance/PayrollPage.vue'
import StorePage from '../views/system/StorePage.vue'
import RulesPage from '../views/system/RulesPage.vue'
import MemberLevelsPage from '../views/system/MemberLevelsPage.vue'
import RBACPage from '../views/system/RBACPage.vue'
import OperationLogsPage from '../views/system/OperationLogsPage.vue'
import CustomerTagsPage from '../views/system/CustomerTagsPage.vue'
import RechargeCampaignsPage from '../views/system/RechargeCampaignsPage.vue'
import NotificationsPage from '../views/system/NotificationsPage.vue'
import EmployeesPage from '../views/system/EmployeesPage.vue'
import RemindersPage from '../views/crm/RemindersPage.vue'
import MarketingCampaignsPage from '../views/crm/MarketingCampaignsPage.vue'

// 顾客端（H5）
import CustomerLayout from '../views/customer/CustomerLayout.vue'
import CustomerHomePage from '../views/customer/CustomerHomePage.vue'
import CustomerBookPage from '../views/customer/CustomerBookPage.vue'
import CustomerAppointmentsPage from '../views/customer/CustomerAppointmentsPage.vue'
import CustomerMemberCenterPage from '../views/customer/CustomerMemberCenterPage.vue'
import CustomerStylesPage from '../views/customer/CustomerStylesPage.vue'
import CustomerInvitePage from '../views/customer/CustomerInvitePage.vue'
import CustomerReviewsPage from '../views/customer/CustomerReviewsPage.vue'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/c',
      component: CustomerLayout,
      children: [
        { path: '', component: CustomerHomePage },
        { path: 'book', component: CustomerBookPage },
        { path: 'appointments', component: CustomerAppointmentsPage },
        { path: 'member', component: CustomerMemberCenterPage },
        { path: 'styles', component: CustomerStylesPage },
        { path: 'invite', component: CustomerInvitePage },
        { path: 'reviews', component: CustomerReviewsPage },
      ],
    },
    { path: '/login', component: LoginPage },
    { path: '/tv', component: TvPage },
    {
      path: '/',
      component: AdminLayout,
      children: [
        { path: '', redirect: '/dashboard' },
        { path: 'dashboard', component: DashboardPage },
        { path: 'alarms', component: AlarmsPage },
        { path: 'analytics', component: AnalyticsPage },
        { path: 'members', component: MembersListPage },
        { path: 'members/new', component: MemberEditPage },
        { path: 'members/:id', component: MemberEditPage },
        { path: 'members/:id/records', component: MemberRecordsPage },
        { path: 'members/:id/recharge', component: MemberRechargePage },
        { path: 'members/:id/assets', component: MemberAssetsPage },
        { path: 'orders', component: OrdersListPage },
        { path: 'orders/new', component: OrderCreatePage },
        { path: 'orders/:id/receipt', component: OrderReceiptPage },
        { path: 'orders/:id', component: OrderDetailPage },
        { path: 'base/services', component: ServicesPage },
        { path: 'base/technicians', component: TechniciansPage },
        { path: 'base/appointments', component: AppointmentsPage },
        { path: 'base/styles', component: StylesPage },
        { path: 'base/scheduling', component: SchedulingPage },
        { path: 'inventory/items', component: InventoryItemsPage },
        { path: 'inventory/movements', component: InventoryMovementsPage },
        { path: 'inventory/analysis', component: InventoryAnalysisPage },
        { path: 'inventory/suppliers', component: SuppliersPage },
        { path: 'inventory/purchases', component: PurchasesPage },
        { path: 'inventory/purchases/:id', component: PurchaseDetailPage },
        { path: 'inventory/stocktakes', component: StocktakesPage },
        { path: 'inventory/stocktakes/:id', component: StocktakeDetailPage },
        { path: 'inventory/materials_config', component: ServiceItemMaterialsPage },
        { path: 'finance/ledger', component: LedgerPage },
        { path: 'finance/shifts', component: ShiftsPage },
        { path: 'finance/commission_rules', component: CommissionRulesPage },
        { path: 'finance/reports', component: ReportsPage },
        { path: 'finance/reconcile', component: ReconcilePage },
        { path: 'finance/liabilities', component: LiabilitiesPage },
        { path: 'finance/payroll', component: PayrollPage },
        { path: 'system/store', component: StorePage },
        { path: 'system/rules', component: RulesPage },
        { path: 'system/member_levels', component: MemberLevelsPage },
        { path: 'system/tags', component: CustomerTagsPage },
        { path: 'system/recharge_campaigns', component: RechargeCampaignsPage },
        { path: 'system/notifications', component: NotificationsPage },
        { path: 'system/employees', component: EmployeesPage },
        { path: 'crm/reminders', component: RemindersPage },
        { path: 'crm/marketing_campaigns', component: MarketingCampaignsPage },
        { path: 'system/rbac', component: RBACPage },
        { path: 'system/oplogs', component: OperationLogsPage },
        { path: 'settings/coupons', component: CouponTemplatesPage },
        { path: 'settings/coupons/new', component: CouponTemplateEditPage },
        { path: 'settings/coupons/:id', component: CouponTemplateEditPage },
        { path: 'settings/packages', component: PackageProductsPage },
        { path: 'settings/packages/new', component: PackageProductEditPage },
        { path: 'settings/packages/:id', component: PackageProductEditPage },
      ],
    },
  ],
})

router.beforeEach((to) => {
  if (to.path === '/login') return true
  if (to.path === '/c' || to.path.startsWith('/c/')) return true
  const token = getToken()
  if (!token) return '/login'
  return true
})

export default router
