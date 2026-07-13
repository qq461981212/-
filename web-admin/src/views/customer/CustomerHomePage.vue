<template>
  <div class="homeHero">
    <div class="heroCopy">
      <div class="eyebrow">LASH · BEAUTY · CARE</div>
      <h1>{{ store.name || '御艺美睫' }}</h1>
      <p>预约一段安静的变美时间，让睫毛、眉眼和心情一起被细致照顾。</p>
      <RouterLink class="bookBtn" to="/c/book">
        <CalendarPlus :size="18" />
        <span>立即预约</span>
      </RouterLink>
    </div>
    <div class="heroSeal">
      <Sparkles :size="22" />
      <span>STUDIO</span>
    </div>
  </div>

  <div class="infoCard">
    <div class="infoItem">
      <MapPin :size="17" />
      <span>{{ store.address || '欢迎到店体验' }}</span>
    </div>
    <div class="infoItem">
      <Phone :size="17" />
      <span>{{ store.phone || '-' }}</span>
    </div>
    <div class="infoItem">
      <Clock :size="17" />
      <span>{{ store.business_hours || '-' }}</span>
    </div>
    <div v-if="store.notice" class="notice">{{ store.notice }}</div>
  </div>

  <div class="grid">
    <RouterLink class="tile accent" to="/c/book">
      <CalendarPlus :size="22" />
      <span>在线预约</span>
      <small>选择项目和到店时间</small>
    </RouterLink>
    <RouterLink class="tile" to="/c/styles">
      <Sparkles :size="22" />
      <span>项目/作品</span>
      <small>查看美睫款式灵感</small>
    </RouterLink>
    <RouterLink class="tile" to="/c/member">
      <Gem :size="22" />
      <span>会员中心</span>
      <small>余额、卡项与权益</small>
    </RouterLink>
    <RouterLink class="tile" to="/c/reviews">
      <MessageCircleHeart :size="22" />
      <span>评价晒单</span>
      <small>看看大家的真实反馈</small>
    </RouterLink>
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { CalendarPlus, Clock, Gem, MapPin, MessageCircleHeart, Phone, Sparkles } from '@lucide/vue'
import { publicApi } from '../../services/publicApi'

const store = ref({})

onMounted(async () => {
  try {
    store.value = (await publicApi.get('/store')) || {}
  } catch {
    store.value = {}
  }
})
</script>

<style scoped>
.homeHero {
  position: relative;
  overflow: hidden;
  min-height: 300px;
  color: #fff;
  padding: 26px;
  border-radius: 8px;
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 18px;
  border: 1px solid rgba(255, 255, 255, 0.14);
  background:
    linear-gradient(45deg, transparent 0 63%, rgba(255, 255, 255, 0.16) 63% 64%, transparent 64%),
    linear-gradient(155deg, #2f2028 0%, #7c3045 58%, #bf526d 132%);
  box-shadow: var(--shadow-float);
}

.homeHero::after {
  content: "";
  position: absolute;
  inset: 14px;
  border: 1px solid rgba(255, 255, 255, 0.16);
  border-radius: 8px;
  pointer-events: none;
}

.heroCopy {
  position: relative;
  z-index: 1;
  max-width: 520px;
}

.eyebrow {
  color: rgba(195, 161, 91, 0.92);
  font-size: 12px;
  font-weight: 850;
}

h1 {
  margin: 8px 0 10px;
  font-family: var(--font-display);
  font-size: clamp(34px, 8vw, 56px);
  line-height: 1.05;
  font-weight: 700;
  letter-spacing: 0;
}

p {
  max-width: 420px;
  margin: 0;
  color: rgba(255, 255, 255, 0.76);
  font-weight: 650;
}

.bookBtn {
  width: max-content;
  min-height: 42px;
  margin-top: 18px;
  padding: 0 16px;
  border-radius: 8px;
  color: var(--rose-deep);
  background: #fff;
  display: inline-flex;
  align-items: center;
  gap: 8px;
  font-weight: 850;
  box-shadow: 0 16px 30px rgba(42, 32, 36, 0.22);
}

.heroSeal {
  position: relative;
  z-index: 1;
  width: 92px;
  height: 92px;
  border-radius: 8px;
  border: 1px solid rgba(255, 255, 255, 0.18);
  background: rgba(255, 255, 255, 0.12);
  display: grid;
  place-items: center;
  align-content: center;
  gap: 5px;
  color: rgba(255, 255, 255, 0.8);
  backdrop-filter: blur(12px);
}

.heroSeal span {
  font-size: 11px;
  font-weight: 850;
}

.infoCard {
  margin-top: 14px;
  padding: 16px;
  border-radius: 8px;
  border: 1px solid var(--line);
  background: rgba(255, 251, 252, 0.88);
  box-shadow: var(--shadow-card);
}

.infoItem {
  display: flex;
  gap: 8px;
  align-items: center;
  color: var(--ink-soft);
  font-weight: 760;
}

.infoItem + .infoItem {
  margin-top: 9px;
}

.notice {
  margin-top: 12px;
  background: rgba(191, 82, 109, 0.08);
  border: 1px solid rgba(191, 82, 109, 0.14);
  padding: 10px;
  border-radius: 8px;
  font-weight: 760;
  color: var(--rose-deep);
}

.grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 12px;
  margin-top: 14px;
}

.tile {
  min-height: 128px;
  background:
    linear-gradient(180deg, rgba(255, 255, 255, 0.94), rgba(255, 248, 250, 0.9));
  border: 1px solid var(--line);
  border-radius: 8px;
  padding: 16px;
  text-decoration: none;
  color: var(--ink);
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  box-shadow: 0 12px 28px rgba(78, 39, 51, 0.08);
  transition: transform 160ms ease, border-color 160ms ease, background 160ms ease, box-shadow 160ms ease;
}

.tile:hover {
  transform: translateY(-2px);
  border-color: rgba(191, 82, 109, 0.32);
  background: #fff;
  box-shadow: 0 18px 32px rgba(78, 39, 51, 0.12);
}

.tile svg {
  color: var(--rose-deep);
}

.tile span {
  margin-top: 8px;
  font-family: var(--font-display);
  font-size: 20px;
  font-weight: 700;
}

.tile small {
  margin-top: 5px;
  color: var(--muted-text);
  font-weight: 700;
}

.tile.accent {
  color: #fff;
  border-color: rgba(124, 48, 69, 0.38);
  background: linear-gradient(145deg, #7c3045 0%, #bf526d 82%, #c3a15b 148%);
}

.tile.accent svg,
.tile.accent small {
  color: rgba(255, 255, 255, 0.76);
}

@media (max-width: 620px) {
  .homeHero {
    min-height: 280px;
    padding: 22px;
  }

  .heroSeal {
    display: none;
  }

  .grid {
    grid-template-columns: 1fr;
  }
}
</style>
