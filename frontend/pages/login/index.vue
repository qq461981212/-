<template>
  <view class="page hero-bg">
    <view class="wrap">
      <view class="brand">
        <view class="title">VIP System</view>
        <view class="sub">美甲美睫 · 会员管理</view>
      </view>

      <view class="card form">
        <view class="label">账号</view>
        <input v-model="username" class="input" placeholder="请输入账号" />
        <view class="label mt">密码</view>
        <input v-model="password" class="input" password placeholder="请输入密码" />

        <button class="btn-primary btn" @click="onLogin">登录</button>
      </view>

      <view class="hint">默认账号：admin / admin123（首次启动自动创建）</view>
    </view>
  </view>
</template>

<script>
import { request } from "../../utils/request";

export default {
  data() {
    return {
      username: "admin",
      password: "admin123"
    };
  },
  methods: {
    async onLogin() {
      try {
        const data = await request({
          url: "/auth/login",
          method: "POST",
          data: { username: this.username, password: this.password }
        });
        uni.setStorageSync("token", data.token);
        uni.reLaunch({ url: "/pages/dashboard/index" });
      } catch (e) {
        // 错误提示在 request 内统一处理
      }
    }
  }
};
</script>

<style lang="scss" scoped>
.wrap {
  padding: 80rpx 40rpx 40rpx;
}
.brand {
  margin-top: 60rpx;
  margin-bottom: 40rpx;
}
.title {
  font-size: 54rpx;
  font-weight: 800;
  letter-spacing: 2rpx;
}
.sub {
  margin-top: 10rpx;
  color: #5b5b6d;
}
.form {
  padding: 40rpx;
}
.label {
  font-size: 26rpx;
  color: #5b5b6d;
}
.mt {
  margin-top: 22rpx;
}
.input {
  margin-top: 12rpx;
  height: 88rpx;
  padding: 0 26rpx;
  border-radius: 16rpx;
  background: #f6f6fb;
}
.btn {
  margin-top: 30rpx;
  height: 92rpx;
  line-height: 92rpx;
  font-weight: 700;
}
.hint {
  margin-top: 22rpx;
  text-align: center;
  color: rgba(31, 31, 46, 0.55);
  font-size: 22rpx;
}
</style>
