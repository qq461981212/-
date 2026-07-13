<template>
  <view class="page">
    <view class="top hero-bg">
      <view class="title">配置角色权限</view>
      <view v-if="role" class="subtitle">{{ role.name }}（{{ role.code }}）</view>
    </view>

    <view class="content" v-if="role">
      <view class="card block" v-for="g in groups" :key="g.group">
        <view class="h2">{{ g.group || '其他' }}</view>
        <view class="p" v-for="p in g.items" :key="p.code">
          <view class="pName">{{ p.name }}</view>
          <switch :checked="selected.has(p.code)" @change="(e) => toggle(p.code, e.detail.value)" />
        </view>
      </view>

      <button class="btn-primary btn" @click="save">保存</button>
    </view>

    <view v-else class="content">
      <view class="empty">加载中...</view>
    </view>
  </view>
</template>

<script>
import { request } from "../../utils/request";

export default {
  data() {
    return {
      id: "",
      role: null,
      permissions: [],
      selected: new Set()
    };
  },
  computed: {
    groups() {
      const map = {};
      for (const p of this.permissions) {
        const g = p.group || "";
        if (!map[g]) map[g] = [];
        map[g].push(p);
      }
      return Object.keys(map).map((k) => ({ group: k, items: map[k] }));
    }
  },
  onLoad(q) {
    this.id = q.id || "";
    this.load();
  },
  methods: {
    async load() {
      try {
        const [roles, perms, rolePerms] = await Promise.all([
          request({ url: "/rbac/roles", method: "GET" }),
          request({ url: "/rbac/permissions", method: "GET" }),
          request({ url: `/rbac/roles/${this.id}/permissions`, method: "GET" })
        ]);
        this.role = (roles || []).find((x) => String(x.id) === String(this.id)) || null;
        this.permissions = (perms || []).filter((x) => x.is_active);
        this.selected = new Set(rolePerms || []);
      } catch (e) {}
    },
    toggle(code, on) {
      const s = new Set(this.selected);
      if (on) s.add(code);
      else s.delete(code);
      this.selected = s;
    },
    async save() {
      try {
        await request({
          url: `/rbac/roles/${this.id}/permissions`,
          method: "PUT",
          data: Array.from(this.selected)
        });
        uni.showToast({ title: "已保存", icon: "success" });
        setTimeout(() => uni.navigateBack(), 400);
      } catch (e) {}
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
.p { display: flex; align-items: center; justify-content: space-between; padding: 10rpx 0; }
.pName { font-weight: 900; color: rgba(31,31,46,.85); }
.btn { margin-top: 10rpx; height: 92rpx; line-height: 92rpx; font-weight: 900; }
.empty { text-align: center; margin-top: 60rpx; color: rgba(31,31,46,.55); }
</style>

