<template>
  <view class="page">
    <view class="top hero-bg">
      <view class="title">权限与角色</view>
      <view class="subtitle">修改后需重新登录生效</view>
    </view>

    <view class="content">
      <view class="card block">
        <view class="h2">角色</view>
        <view class="row" v-for="r in roles" :key="r.id">
          <view class="name">{{ r.name }}（{{ r.code }}）</view>
          <button class="btn-outline" @click="goRole(r.id)">配置权限</button>
        </view>
      </view>

      <view class="card block">
        <view class="h2">用户分配角色</view>
        <view class="u" v-for="u in users" :key="u.id">
          <view class="uLeft">
            <view class="uName">{{ u.name || u.username }}</view>
            <view class="uMeta">账号：{{ u.username }} · 当前角色ID {{ u.role_id }}</view>
          </view>
          <picker :range="roles" range-key="name" @change="(e) => onPickRole(u, e)">
            <view class="pickBtn">改角色</view>
          </picker>
        </view>
      </view>
    </view>
  </view>
</template>

<script>
import { request } from "../../utils/request";

export default {
  data() {
    return { roles: [], users: [] };
  },
  onShow() {
    this.load();
  },
  methods: {
    async load() {
      try {
        const [roles, users] = await Promise.all([
          request({ url: "/rbac/roles", method: "GET" }),
          request({ url: "/rbac/users", method: "GET" })
        ]);
        this.roles = roles || [];
        this.users = users || [];
      } catch (e) {}
    },
    goRole(id) {
      uni.navigateTo({ url: `/pages/settings/rbac_role?id=${id}` });
    },
    async onPickRole(u, e) {
      const idx = Number(e.detail.value);
      const role = this.roles[idx];
      if (!role) return;
      try {
        await request({ url: `/rbac/users/${u.id}/role`, method: "PUT", data: { role_id: role.id } });
        uni.showToast({ title: "已更新", icon: "success" });
        this.load();
      } catch (err) {}
    }
  }
};
</script>

<style lang="scss" scoped>
.top { padding: 70rpx 30rpx 26rpx; }
.title { font-size: 44rpx; font-weight: 900; padding: 0 10rpx 6rpx; }
.subtitle { padding: 0 10rpx; color: rgba(31,31,46,.6); font-weight: 800; }
.content { padding: 24rpx 24rpx 60rpx; }
.block { padding: 22rpx; margin-bottom: 18rpx; }
.h2 { font-size: 28rpx; font-weight: 900; margin-bottom: 12rpx; }
.row { display: flex; align-items: center; justify-content: space-between; padding: 10rpx 0; }
.name { font-weight: 900; }
.btn-outline { height: 76rpx; line-height: 76rpx; border-radius: 999rpx; background: #fff; border: 2rpx solid rgba(31,31,46,.12); font-weight: 900; font-size: 26rpx; padding: 0 22rpx; }
.u { display: flex; align-items: center; justify-content: space-between; padding: 14rpx 0; }
.uLeft { flex: 1; }
.uName { font-weight: 900; }
.uMeta { margin-top: 6rpx; color: rgba(31,31,46,.6); font-size: 22rpx; font-weight: 800; }
.pickBtn { height: 76rpx; padding: 0 22rpx; border-radius: 999rpx; background: linear-gradient(135deg, rgba(255,77,141,.22), rgba(138,108,255,.22)); display: flex; align-items: center; font-weight: 900; }
</style>

