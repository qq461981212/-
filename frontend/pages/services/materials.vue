<template>
  <view class="page hero-bg">
    <view class="wrap">
      <view class="card form">
        <view class="h1">项目耗材配置</view>
        <view class="hint">
          说明：配置后，若后端开启 INVENTORY_AUTO_DEDUCT=true，则开单会自动扣减耗材库存。
        </view>

        <view class="label mt">耗材列表</view>
        <view class="rows card2">
          <view class="r" v-for="(r, idx) in rows" :key="idx">
            <picker :range="materials" range-key="name" @change="(e) => pickMaterial(idx, e)">
              <view class="pick">{{ materialName(r.inventory_item_id) }}</view>
            </picker>
            <input v-model.number="r.qty" class="qty" type="number" placeholder="数量" />
            <button class="del" @click="removeRow(idx)">删</button>
          </view>
          <button class="btn-outline add" @click="addRow">+ 新增一行</button>
        </view>

        <button class="btn-primary btn" @click="save">保存配置</button>
      </view>
    </view>
  </view>
</template>

<script>
import { request } from "../../../utils/request";

export default {
  data() {
    return {
      serviceItemId: "",
      materials: [],
      rows: []
    };
  },
  onLoad(q) {
    this.serviceItemId = q.service_item_id || "";
    this.load();
  },
  methods: {
    materialName(id) {
      const m = (this.materials || []).find((x) => x.id === id);
      return m ? m.name : (id ? `耗材ID ${id}` : "请选择耗材");
    },
    addRow() {
      this.rows.push({ inventory_item_id: 0, qty: 1 });
    },
    removeRow(idx) {
      this.rows.splice(idx, 1);
      if (!this.rows.length) this.addRow();
    },
    pickMaterial(idx, e) {
      const i = Number(e.detail.value);
      const m = this.materials[i];
      if (m) this.rows[idx].inventory_item_id = m.id;
    },
    async load() {
      if (!this.serviceItemId) return;
      try {
        const [materials, cfg] = await Promise.all([
          request({ url: "/inventory/items", method: "GET", data: { type: "material" } }),
          request({ url: "/inventory/service_item_materials", method: "GET", data: { service_item_id: this.serviceItemId } })
        ]);
        this.materials = (materials || []).filter((x) => x.is_active);
        this.rows = (cfg || []).map((x) => ({ inventory_item_id: x.inventory_item_id, qty: x.qty })) || [];
        if (!this.rows.length) this.addRow();
      } catch (e) {}
    },
    async save() {
      if (!this.serviceItemId) return;
      // 过滤无效行
      const payload = (this.rows || [])
        .filter((r) => r.inventory_item_id)
        .map((r) => ({ inventory_item_id: r.inventory_item_id, qty: Number(r.qty || 1) }));
      try {
        await request({
          url: `/inventory/service_item_materials/${this.serviceItemId}`,
          method: "PUT",
          data: payload
        });
        uni.showToast({ title: "保存成功", icon: "success" });
        setTimeout(() => uni.navigateBack(), 400);
      } catch (e) {}
    }
  }
};
</script>

<style lang="scss" scoped>
.wrap { padding: 70rpx 30rpx 60rpx; }
.form { padding: 34rpx; }
.h1 { font-size: 38rpx; font-weight: 900; margin-bottom: 10rpx; }
.hint { color: rgba(31,31,46,.6); font-size: 24rpx; font-weight: 800; }
.label { font-size: 26rpx; color: #5b5b6d; }
.mt { margin-top: 22rpx; }
.card2 { margin-top: 12rpx; background: #fff; border-radius: 20rpx; padding: 12rpx; box-shadow: 0 12rpx 36rpx rgba(31,31,46,.06); }
.r { display: flex; align-items: center; gap: 10rpx; padding: 10rpx 0; }
.pick { height: 76rpx; padding: 0 18rpx; border-radius: 16rpx; background: #f6f6fb; display: flex; align-items: center; font-weight: 900; width: 360rpx; }
.qty { height: 76rpx; border-radius: 16rpx; background: #f6f6fb; padding: 0 16rpx; width: 160rpx; font-weight: 900; }
.del { height: 76rpx; line-height: 76rpx; padding: 0 18rpx; border-radius: 16rpx; background: rgba(255,71,87,.12); color: #ff4757; font-weight: 900; }
.add { margin-top: 10rpx; height: 76rpx; line-height: 76rpx; border-radius: 999rpx; background: #fff; border: 2rpx solid rgba(31,31,46,.12); font-weight: 900; }
.btn { margin-top: 20rpx; height: 92rpx; line-height: 92rpx; font-weight: 900; }
</style>

