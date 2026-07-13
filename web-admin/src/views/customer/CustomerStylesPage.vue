<template>
  <main class="stylesPage">
    <section class="stylesHero">
      <div>
        <p class="eyebrow">STYLE BOOK</p>
        <h2>作品灵感</h2>
        <span>{{ list.length }} 个门店款式 · 价格以到店活动为准</span>
      </div>
      <RouterLink class="heroAction" to="/c/book">
        <CalendarPlus :size="17" />
        预约
      </RouterLink>
    </section>

    <section class="filterRail" aria-label="作品分类">
      <button type="button" :class="{ active: activeCategory === 0 }" @click="activeCategory = 0">全部</button>
      <button
        v-for="cat in categories"
        :key="cat.id"
        type="button"
        :class="{ active: activeCategory === cat.id }"
        @click="activeCategory = cat.id"
      >
        {{ cat.name }}
      </button>
    </section>

    <section class="styleGrid">
      <article v-for="x in visibleList" :key="x.style.id" class="styleCard">
        <div class="imageStage">
          <div class="artPlaceholder">
            <Sparkles :size="28" />
            <span>{{ categoryName(x.style.category_id) }}</span>
          </div>
          <img v-if="primaryImage(x)" :src="primaryImage(x)" :alt="x.style.name" @error="hideBrokenImage" />
        </div>
        <div class="styleBody">
          <div class="styleTop">
            <span>{{ categoryName(x.style.category_id) }}</span>
            <strong>{{ priceRange(x.style) }}</strong>
          </div>
          <h3>{{ x.style.name }}</h3>
          <p>{{ x.style.description || '到店可按眼型、肤色和日常穿搭微调。' }}</p>
          <div class="styleActions">
            <RouterLink class="btn primary" :to="bookLink(x.style)">
              <CalendarPlus :size="16" />
              预约同款
            </RouterLink>
            <RouterLink class="btn" to="/c/book">咨询调整</RouterLink>
          </div>
        </div>
      </article>
    </section>

    <section v-if="loaded && !visibleList.length" class="emptyPanel">
      <Sparkles :size="24" />
      <strong>暂无作品</strong>
      <span>门店上传作品后会展示在这里</span>
    </section>
  </main>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { CalendarPlus, Sparkles } from '@lucide/vue'
import { publicApi } from '../../services/publicApi'

const loaded = ref(false)
const categories = ref([])
const list = ref([])
const activeCategory = ref(0)

const categoryMap = computed(() => {
  const map = {}
  for (const cat of categories.value) map[cat.id] = cat.name
  return map
})

const visibleList = computed(() => {
  if (!activeCategory.value) return list.value
  return list.value.filter((x) => Number(x.style?.category_id || 0) === Number(activeCategory.value))
})

function categoryName(id) {
  return categoryMap.value[id] || '门店作品'
}

function money(cents = 0) {
  return (Number(cents || 0) / 100).toFixed(0)
}

function priceRange(style) {
  const min = Number(style?.min_price_cents || 0)
  const max = Number(style?.max_price_cents || 0)
  if (!min && !max) return '到店咨询'
  if (!max || min === max) return `¥${money(min || max)}`
  return `¥${money(min)}-${money(max)}`
}

function primaryImage(row) {
  const img = Array.isArray(row?.images) ? row.images.find((x) => x?.url) : null
  return img?.url || ''
}

function hideBrokenImage(e) {
  e.target.style.display = 'none'
}

function bookLink(style) {
  const serviceID = Number(style?.service_item_id || 0)
  if (!serviceID) return '/c/book'
  return `/c/book?service_id=${serviceID}`
}

onMounted(async () => {
  try {
    const data = await publicApi.get('/styles')
    categories.value = (data.categories || []).filter((x) => x.is_active)
    list.value = (data.list || []).filter((x) => x.style?.is_active !== false)
  } finally {
    loaded.value = true
  }
})
</script>

<style scoped>
.stylesPage {
  display: grid;
  gap: 12px;
}

.stylesHero {
  min-height: 170px;
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 16px;
  padding: 22px;
  border-radius: var(--radius);
  color: #fff;
  background:
    linear-gradient(45deg, transparent 0 64%, rgba(255, 255, 255, 0.15) 64% 65%, transparent 65%),
    linear-gradient(145deg, #2f2028 0%, #7c3045 58%, #bf526d 128%);
  box-shadow: var(--shadow-card);
}

.eyebrow {
  margin: 0 0 8px;
  color: rgba(195, 161, 91, 0.92);
  font-size: 12px;
  font-weight: 900;
}

.stylesHero h2 {
  margin: 0;
  font-family: var(--font-display);
  font-size: clamp(30px, 8vw, 46px);
  line-height: 1.05;
}

.stylesHero span {
  display: block;
  margin-top: 8px;
  color: rgba(255, 255, 255, 0.74);
  font-weight: 780;
}

.heroAction {
  min-height: 38px;
  display: inline-flex;
  align-items: center;
  gap: 7px;
  padding: 0 13px;
  border-radius: var(--radius);
  color: var(--rose-deep);
  background: #fff;
  font-weight: 900;
}

.filterRail {
  display: flex;
  gap: 8px;
  overflow-x: auto;
  padding: 2px 0 4px;
}

.filterRail button {
  flex: 0 0 auto;
  min-height: 34px;
  padding: 0 13px;
  border: 1px solid rgba(91, 37, 53, 0.14);
  border-radius: var(--radius);
  color: var(--ink);
  background: rgba(255, 251, 252, 0.9);
  font-weight: 900;
  cursor: pointer;
}

.filterRail button.active {
  border-color: rgba(124, 48, 69, 0.7);
  color: #fff;
  background: linear-gradient(135deg, #7c3045, #bf526d);
}

.styleGrid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.styleCard {
  min-width: 0;
  overflow: hidden;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: rgba(255, 251, 252, 0.94);
  box-shadow: var(--shadow-card);
}

.imageStage {
  position: relative;
  aspect-ratio: 4 / 3;
  overflow: hidden;
  background: rgba(124, 48, 69, 0.08);
}

.imageStage img {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.artPlaceholder {
  position: absolute;
  inset: 0;
  display: grid;
  place-items: center;
  align-content: center;
  gap: 8px;
  color: rgba(124, 48, 69, 0.78);
  background:
    repeating-linear-gradient(117deg, rgba(91, 37, 53, 0.06) 0 1px, transparent 1px 18px),
    linear-gradient(135deg, rgba(255, 255, 255, 0.6), rgba(244, 223, 230, 0.9));
}

.artPlaceholder span {
  font-size: 12px;
  font-weight: 900;
}

.styleBody {
  display: grid;
  gap: 8px;
  padding: 13px;
}

.styleTop {
  display: flex;
  justify-content: space-between;
  gap: 8px;
  align-items: center;
}

.styleTop span {
  min-width: 0;
  color: var(--ink-soft);
  font-size: 12px;
  font-weight: 900;
  overflow-wrap: anywhere;
}

.styleTop strong {
  flex: 0 0 auto;
  color: var(--rose-deep);
  font-weight: 900;
}

h3 {
  margin: 0;
  color: var(--ink);
  font-family: var(--font-display);
  font-size: 19px;
  line-height: 1.2;
}

p {
  min-height: 44px;
  margin: 0;
  color: var(--ink-soft);
  font-size: 13px;
  font-weight: 760;
  line-height: 1.55;
}

.styleActions {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.styleActions .btn {
  flex: 1 1 112px;
  min-height: 36px;
  padding: 0 10px;
}

.emptyPanel {
  min-height: 160px;
  display: grid;
  place-items: center;
  align-content: center;
  gap: 6px;
  padding: 18px;
  border: 1px dashed var(--line-strong);
  border-radius: var(--radius);
  color: var(--ink-soft);
  background: rgba(255, 251, 252, 0.82);
  font-weight: 850;
}

.emptyPanel strong {
  color: var(--ink);
}

@media (max-width: 720px) {
  .stylesHero {
    min-height: 154px;
    align-items: flex-start;
    flex-direction: column;
  }

  .styleGrid {
    grid-template-columns: 1fr;
  }
}
</style>
