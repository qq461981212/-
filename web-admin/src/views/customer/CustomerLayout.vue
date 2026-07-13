<template>
  <div class="wrap">
    <div class="top">
      <RouterLink class="brand" to="/c">
        <Gem :size="18" />
        <span>御艺美睫</span>
      </RouterLink>
      <div class="links">
        <RouterLink class="lnk" to="/c/book">预约</RouterLink>
        <RouterLink class="lnk" to="/c/appointments">我的预约</RouterLink>
        <RouterLink class="lnk" to="/c/member">会员中心</RouterLink>
      </div>
    </div>
    <div class="content">
      <RouterView />
    </div>
    <div class="bottom">
      <RouterLink class="tab" to="/c">
        <House :size="18" />
        <span>首页</span>
      </RouterLink>
      <RouterLink class="tab" to="/c/book">
        <CalendarPlus :size="18" />
        <span>预约</span>
      </RouterLink>
      <RouterLink class="tab" to="/c/appointments">
        <CalendarCheck :size="18" />
        <span>记录</span>
      </RouterLink>
      <RouterLink class="tab" to="/c/member">
        <Gem :size="18" />
        <span>会员</span>
      </RouterLink>
      <RouterLink class="tab" to="/c/styles">
        <Sparkles :size="18" />
        <span>作品</span>
      </RouterLink>
    </div>
  </div>
</template>

<script setup>
import { CalendarCheck, CalendarPlus, Gem, House, Sparkles } from '@lucide/vue'
</script>

<style scoped>
.wrap {
  --customer-tabbar-height: 58px;
  height: 100vh;
  min-height: 100vh;
  overflow-x: hidden;
  overflow-y: auto;
  -webkit-overflow-scrolling: touch;
  background:
    linear-gradient(126deg, rgba(191, 82, 109, 0.12), transparent 34%),
    repeating-linear-gradient(117deg, rgba(91, 37, 53, 0.035) 0 1px, transparent 1px 24px),
    linear-gradient(180deg, #fffafb 0%, #f7eef2 100%);
}

.top {
  position: sticky;
  top: 0;
  z-index: 5;
  background: rgba(255, 251, 252, 0.84);
  backdrop-filter: blur(16px);
  border-bottom: 1px solid var(--line);
  padding: 12px max(14px, calc((100vw - 980px) / 2 + 14px));
  display: flex;
  align-items: center;
  justify-content: space-between;
  box-shadow: 0 10px 28px rgba(78, 39, 51, 0.08);
}

.brand {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  font-family: var(--font-display);
  font-weight: 700;
  text-decoration: none;
  color: var(--rose-deep);
}

.links {
  display: flex;
  gap: 14px;
}

.lnk {
  text-decoration: none;
  font-weight: 760;
  color: var(--ink-soft);
}

.lnk.router-link-active {
  color: var(--rose-deep);
}

.content {
  width: min(980px, 100%);
  margin: 0 auto;
  padding: 18px 14px 86px;
}

.bottom {
  position: fixed;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(255, 251, 252, 0.94);
  backdrop-filter: blur(16px);
  border-top: 1px solid var(--line);
  display: grid;
  grid-template-columns: repeat(5, 1fr);
  min-height: var(--customer-tabbar-height);
  box-shadow: 0 -12px 30px rgba(78, 39, 51, 0.1);
}

.tab {
  min-height: 58px;
  padding: 8px 0;
  text-align: center;
  text-decoration: none;
  font-weight: 800;
  color: var(--ink-soft);
  display: grid;
  place-items: center;
  gap: 2px;
}

.tab span {
  font-size: 12px;
}

.tab.router-link-active {
  color: var(--rose-deep);
  background: linear-gradient(180deg, rgba(191, 82, 109, 0.1), rgba(255, 255, 255, 0));
}

@media (max-width: 620px) {
  .links {
    display: none;
  }
}
</style>
