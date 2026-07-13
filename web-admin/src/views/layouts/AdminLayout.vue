<template>
  <div class="shell" :class="{ 'shell--cashier': isCashier }">
    <a class="skipLink" href="#main-content">跳到主内容</a>

    <aside class="sider" aria-label="主导航">
      <div class="brand">
        <div class="brandMark">睫</div>
        <div>
          <div class="brandName">御艺美睫</div>
          <div class="brandMeta">Lash Studio 工作台</div>
        </div>
      </div>

      <div class="modeSwitch" aria-label="工作区切换">
        <RouterLink class="modeTab" to="/orders/new">
          <CreditCard :size="16" />
          <span>收银台</span>
        </RouterLink>
        <RouterLink class="modeTab" to="/dashboard">
          <LayoutDashboard :size="16" />
          <span>管理中心</span>
        </RouterLink>
      </div>

      <nav class="navGroups">
        <section v-for="group in visibleGroups" :key="group.title" class="navGroup">
          <div class="groupTitle">{{ group.title }}</div>
          <RouterLink
            v-for="item in group.items"
            :key="item.to"
            class="navItem"
            :to="item.to"
            :title="item.label"
          >
            <component :is="item.icon" class="navIcon" :size="18" stroke-width="2" />
            <span class="navText">{{ item.label }}</span>
            <span v-if="item.badge" class="navBadge">{{ item.badge }}</span>
          </RouterLink>
        </section>
      </nav>
    </aside>

    <div class="workspace">
      <header class="topbar">
        <div class="pageMeta">
          <div class="crumb">{{ currentSection }}</div>
          <h1>{{ currentTitle }}</h1>
        </div>
        <div class="tools">
          <div class="userPill">
            <UserRound :size="16" />
            <span>{{ userLabel }}</span>
          </div>
          <button class="toolBtn" title="退出" @click="logout">
            <LogOut :size="16" />
            <span>退出</span>
          </button>
        </div>
      </header>

      <main id="main-content" class="content" tabindex="-1">
        <RouterView />
      </main>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  BadgeDollarSign,
  BadgePercent,
  Banknote,
  BarChart3,
  Bell,
  BellRing,
  Boxes,
  CalendarClock,
  CalendarDays,
  ChartNoAxesCombined,
  ClipboardList,
  CreditCard,
  Gift,
  HandCoins,
  LayoutDashboard,
  LineChart,
  LogOut,
  Megaphone,
  Package,
  Palette,
  ReceiptText,
  Scissors,
  ScrollText,
  Settings,
  ShieldCheck,
  ShoppingCart,
  Store,
  Tags,
  Truck,
  Tv,
  UserRound,
  Users,
  Wallet,
} from '@lucide/vue'
import { clearToken, getUser } from '../../services/auth'

const router = useRouter()
const route = useRoute()
const user = getUser()

const userLabel = computed(() => {
  if (!user) return '-'
  return user.username || user.name || String(user.id || '')
})

const isCashier = computed(() => String(route.path || '').startsWith('/orders'))

const cashierGroups = [
  {
    title: '收银工作',
    items: [
      { to: '/orders/new', label: '开单收银', icon: CreditCard },
      { to: '/orders', label: '订单列表', icon: ReceiptText },
      { to: '/members', label: '会员查询', icon: Users },
    ],
  },
]

const managementGroups = [
  {
    title: '经营概览',
    items: [
      { to: '/dashboard', label: '经营看板', icon: LayoutDashboard },
      { to: '/alarms', label: '报警中心', icon: BellRing },
      { to: '/analytics', label: '经营分析', icon: BarChart3 },
      { to: '/tv', label: '门店大屏', icon: Tv },
    ],
  },
  {
    title: '客户与预约',
    items: [
      { to: '/members', label: '会员客户', icon: Users },
      { to: '/base/appointments', label: '预约管理', icon: CalendarDays },
      { to: '/base/scheduling', label: '排班工位', icon: CalendarClock },
      { to: '/crm/reminders', label: '提醒关怀', icon: Bell },
    ],
  },
  {
    title: '服务与作品',
    items: [
      { to: '/base/services', label: '服务项目', icon: Scissors },
      { to: '/base/technicians', label: '技师档案', icon: UserRound },
      { to: '/base/styles', label: '款式作品', icon: Palette },
    ],
  },
  {
    title: '库存采购',
    items: [
      { to: '/inventory/items', label: '库存物品', icon: Boxes },
      { to: '/inventory/analysis', label: '库存分析', icon: LineChart },
      { to: '/inventory/purchases', label: '采购单', icon: ShoppingCart },
      { to: '/inventory/suppliers', label: '供应商', icon: Truck },
      { to: '/inventory/materials_config', label: '服务耗材', icon: Package },
      { to: '/inventory/stocktakes', label: '库存盘点', icon: ClipboardList },
    ],
  },
  {
    title: '财务薪酬',
    items: [
      { to: '/finance/ledger', label: '收支台账', icon: Wallet },
      { to: '/finance/shifts', label: '日结交班', icon: Banknote },
      { to: '/finance/reconcile', label: '对账中心', icon: ChartNoAxesCombined },
      { to: '/finance/liabilities', label: '储值负债', icon: BadgeDollarSign },
      { to: '/finance/commission_rules', label: '提成规则', icon: BadgePercent },
      { to: '/finance/payroll', label: '工资结算', icon: HandCoins },
      { to: '/finance/reports', label: '经营报表', icon: ScrollText },
    ],
  },
  {
    title: '营销配置',
    items: [
      { to: '/settings/packages', label: '套餐商品', icon: Gift },
      { to: '/settings/coupons', label: '卡券模板', icon: BadgePercent },
      { to: '/crm/marketing_campaigns', label: '活动运营', icon: Megaphone },
      { to: '/system/tags', label: '客户标签', icon: Tags },
    ],
  },
  {
    title: '系统管理',
    items: [
      { to: '/system/store', label: '门店资料', icon: Store },
      { to: '/system/member_levels', label: '会员等级', icon: Users },
      { to: '/system/rules', label: '规则设置', icon: Settings },
      { to: '/system/notifications', label: '通知中控', icon: Bell },
      { to: '/system/employees', label: '员工账号', icon: UserRound },
      { to: '/system/rbac', label: '权限角色', icon: ShieldCheck },
      { to: '/system/oplogs', label: '操作日志', icon: ScrollText },
    ],
  },
]

const visibleGroups = computed(() => (isCashier.value ? cashierGroups : managementGroups))

const flatItems = computed(() => [...cashierGroups, ...managementGroups].flatMap((group) => group.items.map((item) => ({ ...item, section: group.title }))))

const currentItem = computed(() => {
  const path = String(route.path || '')
  const exact = flatItems.value.find((item) => item.to === path)
  if (exact) return exact
  return flatItems.value
    .filter((item) => path.startsWith(item.to) && item.to !== '/')
    .sort((a, b) => b.to.length - a.to.length)[0]
})

const currentTitle = computed(() => currentItem.value?.label || '工作台')
const currentSection = computed(() => currentItem.value?.section || (isCashier.value ? '收银工作' : '管理中心'))

function logout() {
  clearToken()
  router.push('/login')
}
</script>

<style scoped>
.shell {
  min-height: 100vh;
  height: 100vh;
  display: grid;
  grid-template-columns: 264px minmax(0, 1fr);
  background:
    linear-gradient(118deg, rgba(191, 82, 109, 0.1), transparent 34%),
    linear-gradient(180deg, #fffafb 0%, #f7eef2 100%);
  color: var(--ink);
  overflow: hidden;
}

.skipLink {
  position: fixed;
  left: 16px;
  top: 12px;
  z-index: 100;
  transform: translateY(-140%);
  background: var(--rose-deep);
  color: #fff;
  border-radius: 8px;
  padding: 8px 12px;
  font-weight: 800;
}

.skipLink:focus {
  transform: translateY(0);
}

.sider {
  position: relative;
  min-width: 0;
  min-height: 0;
  display: flex;
  flex-direction: column;
  border-right: 1px solid rgba(91, 37, 53, 0.14);
  background:
    linear-gradient(180deg, rgba(255, 251, 252, 0.98), rgba(250, 238, 242, 0.94)),
    var(--surface-strong);
  box-shadow: 18px 0 48px rgba(78, 39, 51, 0.08);
  overflow: hidden;
}

.sider::before {
  content: "";
  position: absolute;
  inset: 0;
  pointer-events: none;
  background:
    linear-gradient(90deg, rgba(255, 255, 255, 0.72), transparent 38%),
    repeating-linear-gradient(135deg, rgba(91, 37, 53, 0.036) 0 1px, transparent 1px 18px);
}

.sider::after {
  content: "";
  position: absolute;
  top: 0;
  right: 0;
  width: 1px;
  height: 100%;
  background: linear-gradient(180deg, transparent, rgba(191, 82, 109, 0.5), rgba(195, 161, 91, 0.38), transparent);
}

.brand,
.modeSwitch,
.navGroups {
  position: relative;
  z-index: 1;
}

.brand {
  min-height: 92px;
  padding: 22px 18px 18px;
  display: flex;
  align-items: center;
  gap: 13px;
  border-bottom: 1px solid rgba(91, 37, 53, 0.1);
}

.brandMark {
  width: 46px;
  height: 46px;
  display: grid;
  place-items: center;
  border-radius: 8px;
  background:
    linear-gradient(135deg, #7c3045 0%, #bf526d 76%, #c3a15b 145%);
  color: #fff;
  font-family: var(--font-display);
  font-size: 23px;
  font-weight: 700;
  box-shadow: 0 16px 28px rgba(124, 48, 69, 0.24), 0 1px 0 rgba(255, 255, 255, 0.25) inset;
}

.brandName {
  font-family: var(--font-display);
  font-weight: 700;
  font-size: 21px;
  line-height: 1.16;
  color: var(--plum);
}

.brandMeta {
  margin-top: 5px;
  color: rgba(124, 48, 69, 0.58);
  font-size: 12px;
  font-weight: 760;
}

.modeSwitch {
  margin: 16px 16px 8px;
  padding: 4px;
  border: 1px solid rgba(91, 37, 53, 0.12);
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.54);
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 4px;
  box-shadow: 0 10px 22px rgba(78, 39, 51, 0.06) inset;
}

.modeTab {
  min-height: 37px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 7px;
  border-radius: 8px;
  color: var(--muted-text);
  font-size: 13px;
  font-weight: 800;
  transition: background 160ms ease, color 160ms ease, box-shadow 160ms ease, transform 160ms ease;
}

.modeTab:hover {
  color: var(--rose-deep);
}

.modeTab.router-link-active {
  background: #fff;
  color: var(--rose-deep);
  box-shadow: 0 12px 24px rgba(78, 39, 51, 0.1);
}

.navGroups {
  padding: 10px 12px 22px;
  overflow: auto;
  min-height: 0;
}

.navGroup + .navGroup {
  margin-top: 20px;
}

.groupTitle {
  padding: 0 11px 8px;
  color: rgba(124, 48, 69, 0.45);
  font-size: 12px;
  font-weight: 850;
}

.navItem {
  position: relative;
  min-height: 41px;
  padding: 0 10px;
  border-radius: 8px;
  display: grid;
  grid-template-columns: 24px minmax(0, 1fr) auto;
  align-items: center;
  gap: 10px;
  color: var(--muted-text);
  font-size: 14px;
  font-weight: 760;
  border: 1px solid transparent;
  transition: background 160ms ease, color 160ms ease, border-color 160ms ease, box-shadow 160ms ease, transform 160ms ease;
}

.navItem + .navItem {
  margin-top: 4px;
}

.navItem:hover {
  color: var(--plum);
  background: rgba(255, 255, 255, 0.56);
  transform: translateX(2px);
}

.navItem.router-link-active {
  color: var(--rose-deep);
  background:
    linear-gradient(90deg, rgba(191, 82, 109, 0.14), rgba(255, 255, 255, 0.72));
  border-color: rgba(191, 82, 109, 0.18);
  box-shadow: 0 14px 26px rgba(78, 39, 51, 0.09);
}

.navItem.router-link-active::before {
  content: "";
  position: absolute;
  left: -5px;
  top: 8px;
  bottom: 8px;
  width: 3px;
  border-radius: 8px;
  background: linear-gradient(180deg, var(--rose), var(--champagne));
}

.navIcon {
  color: currentColor;
  stroke-width: 1.9;
}

.navText {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.navBadge {
  min-width: 20px;
  padding: 1px 6px;
  border-radius: 999px;
  background: rgba(191, 82, 109, 0.12);
  color: var(--rose-deep);
  font-size: 11px;
  font-weight: 850;
}

.workspace {
  min-width: 0;
  min-height: 0;
  display: grid;
  grid-template-rows: 78px minmax(0, 1fr);
}

.topbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 18px;
  padding: 0 28px;
  border-bottom: 1px solid rgba(91, 37, 53, 0.11);
  background: rgba(255, 251, 252, 0.72);
  backdrop-filter: blur(18px);
}

.pageMeta {
  min-width: 0;
}

.crumb {
  color: rgba(124, 48, 69, 0.58);
  font-size: 12px;
  font-weight: 780;
}

.pageMeta h1 {
  margin: 3px 0 0;
  color: var(--plum);
  font-family: var(--font-display);
  font-size: 26px;
  line-height: 1.18;
  font-weight: 700;
  letter-spacing: 0;
}

.tools {
  display: flex;
  align-items: center;
  gap: 10px;
}

.userPill,
.toolBtn {
  height: 38px;
  border-radius: 8px;
  border: 1px solid rgba(91, 37, 53, 0.13);
  background: rgba(255, 255, 255, 0.78);
  color: var(--muted-text);
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 0 12px;
  font-weight: 800;
  box-shadow: 0 8px 20px rgba(78, 39, 51, 0.06);
}

.toolBtn {
  cursor: pointer;
  color: var(--ink);
  transition: background 160ms ease, border-color 160ms ease, color 160ms ease, transform 160ms ease;
}

.toolBtn:hover {
  background: #fff;
  color: var(--rose-deep);
  border-color: rgba(191, 82, 109, 0.3);
  transform: translateY(-1px);
}

.content {
  container: admin-content / inline-size;
  min-width: 0;
  overflow: auto;
  padding: 22px 24px 30px;
  background:
    linear-gradient(135deg, rgba(255, 255, 255, 0.56) 0 28%, transparent 28%),
    repeating-linear-gradient(117deg, rgba(91, 37, 53, 0.035) 0 1px, transparent 1px 23px),
    linear-gradient(180deg, #fffafb 0%, #f7eef2 100%);
}

@media (max-width: 1280px) {
  .shell {
    grid-template-columns: 216px minmax(0, 1fr);
  }

  .brand {
    min-height: 80px;
    padding: 18px 14px 14px;
    gap: 10px;
  }

  .brandMark {
    width: 40px;
    height: 40px;
    font-size: 20px;
  }

  .brandName {
    font-size: 18px;
  }

  .brandMeta {
    font-size: 11px;
  }

  .modeSwitch {
    margin: 12px 10px 6px;
  }

  .modeTab {
    gap: 5px;
    font-size: 12px;
  }

  .navGroups {
    padding: 8px 9px 18px;
  }

  .navGroup + .navGroup {
    margin-top: 15px;
  }

  .groupTitle {
    padding-left: 9px;
    padding-right: 9px;
  }

  .navItem {
    min-height: 39px;
    grid-template-columns: 21px minmax(0, 1fr) auto;
    gap: 8px;
    padding: 0 9px;
    font-size: 13px;
  }

  .workspace {
    grid-template-rows: 70px minmax(0, 1fr);
  }

  .topbar {
    padding: 0 20px;
  }

  .pageMeta h1 {
    font-size: 23px;
  }

  .content {
    padding: 18px;
  }
}

@media (max-width: 900px) {
  .shell {
    grid-template-columns: 1fr;
    grid-template-rows: auto minmax(0, 1fr);
  }

  .sider {
    width: 100%;
    min-width: 0;
    min-height: auto;
    overflow: hidden;
    border-right: 0;
    border-bottom: 1px solid var(--line);
  }

  .brand,
  .groupTitle,
  .userPill {
    display: none;
  }

  .modeSwitch {
    margin: 10px 12px 6px;
  }

  .navGroups {
    width: 100%;
    max-width: 100vw;
    display: flex;
    gap: 10px;
    overflow: auto;
    padding: 6px 12px 12px;
    min-width: 0;
  }

  .navGroup {
    display: contents;
  }

  .navGroup + .navGroup {
    margin: 0;
  }

  .navItem {
    flex: 0 0 auto;
    min-width: max-content;
    display: inline-flex;
  }

  .workspace {
    width: 100%;
    min-width: 0;
    grid-template-rows: 62px minmax(0, 1fr);
  }

  .topbar {
    padding: 0 14px;
  }

  .pageMeta h1 {
    font-size: 20px;
  }

  .content {
    width: 100%;
    min-width: 0;
    max-width: 100vw;
    overflow-x: hidden;
    padding: 12px;
  }
}
</style>
