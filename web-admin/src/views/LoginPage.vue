<template>
  <div class="wrap">
    <div class="loginShell">
      <section class="brandPanel">
        <div>
          <div class="mark">睫</div>
          <div class="eyebrow">LASH STUDIO OPERATIONS</div>
        </div>
        <div>
          <h1>让每一次到店，都被温柔地安排好。</h1>
          <p>会员、预约、收银、库存和经营分析，集中在一套适合美睫店日常节奏的工作台里。</p>
        </div>
        <div class="stamp">御艺美睫 · 门店运营系统</div>
      </section>

      <div class="card box">
        <div class="formHead">
          <div class="miniMark">Y</div>
          <div>
            <h2>门店后台登录</h2>
            <p class="muted">默认账号：admin / admin123</p>
          </div>
        </div>

        <div class="field">
          <div class="label">用户名</div>
          <input v-model="username" class="input" placeholder="请输入用户名" />
        </div>
        <div class="field">
          <div class="label">密码</div>
          <input v-model="password" class="input" type="password" placeholder="请输入密码" />
        </div>

        <button class="btn primary loginBtn" @click="login">进入工作台</button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '../services/api'
import { setToken, setUser } from '../services/auth'

const router = useRouter()
const username = ref('admin')
const password = ref('admin123')

async function login() {
  try {
    const res = await api.post('/auth/login', { username: username.value, password: password.value })
    setToken(res.token)
    setUser(res.user)
    router.push('/dashboard')
  } catch {
    // 统一拦截器已经展示错误提示。
  }
}
</script>

<style scoped>
.wrap {
  min-height: 100vh;
  display: grid;
  place-items: center;
  padding: 22px;
  background:
    linear-gradient(126deg, rgba(191, 82, 109, 0.16), transparent 31%),
    linear-gradient(326deg, rgba(195, 161, 91, 0.16), transparent 36%),
    repeating-linear-gradient(117deg, rgba(91, 37, 53, 0.04) 0 1px, transparent 1px 24px),
    linear-gradient(180deg, #fffafb 0%, #f7eef2 100%);
}

.loginShell {
  width: min(980px, 100%);
  min-height: 560px;
  display: grid;
  grid-template-columns: minmax(0, 1.05fr) 430px;
  border: 1px solid rgba(91, 37, 53, 0.14);
  border-radius: 8px;
  overflow: hidden;
  box-shadow: var(--shadow-float);
  background: rgba(255, 251, 252, 0.82);
}

.brandPanel {
  position: relative;
  overflow: hidden;
  padding: 44px;
  color: #fff;
  background:
    linear-gradient(135deg, rgba(195, 161, 91, 0.24), transparent 30%),
    linear-gradient(45deg, transparent 0 64%, rgba(255, 255, 255, 0.18) 64% 65%, transparent 65%),
    linear-gradient(155deg, #2f2028 0%, #7c3045 58%, #bf526d 130%);
  display: flex;
  flex-direction: column;
  justify-content: space-between;
}

.brandPanel::before {
  content: "";
  position: absolute;
  inset: 18px;
  border: 1px solid rgba(255, 255, 255, 0.18);
  border-radius: 8px;
  pointer-events: none;
}

.brandPanel::after {
  content: "";
  position: absolute;
  right: -60px;
  top: -88px;
  width: 260px;
  height: 330px;
  border: 1px solid rgba(255, 255, 255, 0.22);
  border-radius: 50%;
  transform: rotate(-16deg);
}

.mark {
  width: 70px;
  height: 70px;
  border-radius: 8px;
  display: grid;
  place-items: center;
  background:
    linear-gradient(135deg, #fff7f9 0%, #f4dfe6 58%, #c3a15b 160%);
  color: var(--rose-deep);
  font-family: var(--font-display);
  font-size: 34px;
  font-weight: 700;
  box-shadow: 0 20px 38px rgba(42, 32, 36, 0.22), 0 0 0 1px rgba(255, 255, 255, 0.28) inset;
}

.eyebrow {
  margin-top: 18px;
  color: rgba(255, 255, 255, 0.68);
  font-size: 12px;
  font-weight: 850;
}

.brandPanel h1 {
  position: relative;
  z-index: 1;
  margin: 0 0 16px;
  font-family: var(--font-display);
  font-size: clamp(34px, 5vw, 54px);
  line-height: 1.08;
  font-weight: 700;
  letter-spacing: 0;
  max-width: 520px;
}

.brandPanel p {
  position: relative;
  z-index: 1;
  max-width: 470px;
  margin: 0;
  color: rgba(255, 255, 255, 0.76);
  font-weight: 650;
}

.stamp {
  color: rgba(255, 255, 255, 0.72);
  font-weight: 850;
}

.box {
  width: 100%;
  max-width: 100%;
  padding: 38px;
  border: none;
  border-radius: 0;
  box-shadow: none;
  display: flex;
  flex-direction: column;
  justify-content: center;
  background:
    linear-gradient(180deg, rgba(255, 255, 255, 0.94), rgba(255, 250, 251, 0.9));
}

.box::before {
  display: none;
}

.formHead {
  display: flex;
  align-items: center;
  gap: 13px;
  margin-bottom: 18px;
}

.miniMark {
  width: 40px;
  height: 40px;
  border-radius: 8px;
  display: grid;
  place-items: center;
  color: #fff;
  background: linear-gradient(135deg, #7c3045, #bf526d);
  font-family: var(--font-display);
  font-weight: 700;
  box-shadow: 0 12px 22px rgba(124, 48, 69, 0.22);
}

h2 {
  margin: 0 0 4px;
  font-family: var(--font-display);
  font-size: 25px;
  line-height: 1.18;
  letter-spacing: 0;
}

.field {
  margin-top: 16px;
}

.label {
  font-weight: 800;
  font-size: 14px;
  margin-bottom: 7px;
  color: var(--ink-soft);
}

.loginBtn {
  width: 100%;
  margin-top: 20px;
}

@media (max-width: 760px) {
  .loginShell {
    grid-template-columns: 1fr;
  }

  .brandPanel {
    min-height: 260px;
    padding: 30px;
  }

  .brandPanel h1 {
    font-size: 30px;
  }

  .box {
    padding: 28px;
  }
}
</style>
