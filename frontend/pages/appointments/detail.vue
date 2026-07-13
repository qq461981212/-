<template>
  <view class="page">
    <view class="top hero-bg">
      <view class="title">预约详情</view>
      <view v-if="appointment" class="subtitle">
        {{ fmtDate(appointment.start_at) }} {{ fmtHM(appointment.start_at) }}-{{ fmtHM(appointment.end_at) }}
      </view>
    </view>

    <view class="content" v-if="appointment">
      <view class="card block">
        <view class="row">
          <view class="k">状态</view>
          <view class="v">{{ appointment.status }}</view>
        </view>
        <view class="row">
          <view class="k">技师</view>
          <view class="v">{{ technician ? technician.name : ("ID " + appointment.technician_id) }}</view>
        </view>
        <view class="row">
          <view class="k">客户</view>
          <view class="v">
            <text v-if="appointment.member_id">会员ID {{ appointment.member_id }}</text>
            <text v-else>{{ appointment.guest_phone }} {{ appointment.guest_name }}</text>
          </view>
        </view>
        <view class="row" v-if="appointment.style_id">
          <view class="k">款式</view>
          <view class="v">款式ID {{ appointment.style_id }}</view>
        </view>
        <view class="row">
          <view class="k">定金</view>
          <view class="v">¥ {{ (appointment.deposit_cents || 0) / 100 }}</view>
        </view>
        <view class="row" v-if="appointment.note">
          <view class="k">备注</view>
          <view class="v">{{ appointment.note }}</view>
        </view>
      </view>

      <view class="card block">
        <view class="h2">预约项目</view>
        <view class="it" v-for="it in items" :key="it.id">
          <view class="itName">{{ serviceItemName(it.service_item_id) }}</view>
          <view class="itMeta">数量 {{ it.quantity }}</view>
        </view>
      </view>

      <view class="card block">
        <view class="h2">操作</view>
        <view class="btns">
          <button class="btn-outline" @click="mark('arrived')">到店</button>
          <button class="btn-outline" @click="mark('completed')">完成</button>
          <button class="btn-danger" @click="mark('cancelled')">取消</button>
        </view>
        <view class="btns mt2">
          <button class="btn-primary btnOpen" @click="goOrder">去开单</button>
        </view>
      </view>

      <view class="card block">
        <view class="h2">改期（按项目总时长自动算结束）</view>
        <view class="timeRow">
          <picker mode="date" :value="date" @change="(e) => (date = e.detail.value)">
            <view class="pick">{{ date }}</view>
          </picker>
          <picker mode="time" :value="time" @change="(e) => (time = e.detail.value)">
            <view class="pick">{{ time }}</view>
          </picker>
        </view>
        <view class="hint">
          总时长：{{ totalMinutes }} 分钟 ｜ 自动结束：{{ endPreview }}
        </view>
        <button class="btn-primary btn" @click="reschedule">确认改期</button>
      </view>
    </view>

    <view v-else class="content">
      <view class="empty">加载中...</view>
    </view>
  </view>
</template>

<script>
import { request } from "../../../utils/request";
import { parseLocalDateTime, toRFC3339Local } from "../../../utils/datetime";

export default {
  data() {
    const d = new Date();
    const date = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
    const time = `${String(d.getHours()).padStart(2, "0")}:${String(d.getMinutes()).padStart(2, "0")}`;
    return {
      id: "",
      appointment: null,
      items: [],
      serviceItems: [],
      technician: null,
      date,
      time
    };
  },
  computed: {
    totalMinutes() {
      // 预约项目总时长：按服务项时长累加（quantity 暂按 1 处理，后续可乘 quantity）
      let sum = 0;
      const map = {};
      for (const s of this.serviceItems) map[s.id] = s;
      for (const it of this.items) {
        const s = map[it.service_item_id];
        if (s) sum += Number(s.duration_minutes || 0) * Number(it.quantity || 1);
      }
      return sum;
    },
    endPreview() {
      const start = parseLocalDateTime(this.date, this.time);
      if (!start || this.totalMinutes <= 0) return "-";
      const end = new Date(start.getTime() + this.totalMinutes * 60 * 1000);
      return `${String(end.getHours()).padStart(2, "0")}:${String(end.getMinutes()).padStart(2, "0")}`;
    }
  },
  onLoad(query) {
    this.id = query.id || "";
    this.load();
  },
  methods: {
    fmtHM(rfc3339) {
      if (!rfc3339) return "";
      const idx = rfc3339.indexOf("T");
      if (idx < 0) return "";
      return rfc3339.slice(idx + 1, idx + 6);
    },
    fmtDate(rfc3339) {
      if (!rfc3339) return "";
      return rfc3339.slice(0, 10);
    },
    serviceItemName(id) {
      const s = (this.serviceItems || []).find((x) => x.id === id);
      return s ? s.name : `项目ID ${id}`;
    },
    async load() {
      if (!this.id) return;
      try {
        const data = await request({ url: `/appointments/${this.id}`, method: "GET" });
        this.appointment = data.appointment;
        this.items = data.items || [];
        this.serviceItems = data.service_items || [];
        this.technician = data.technician || null;

        // 初始化改期默认值为当前预约开始时间
        if (this.appointment && this.appointment.start_at) {
          this.date = this.appointment.start_at.slice(0, 10);
          this.time = this.fmtHM(this.appointment.start_at);
        }
      } catch (e) {}
    },
    async mark(status) {
      if (!this.id) return;
      try {
        await request({
          url: `/appointments/${this.id}`,
          method: "PUT",
          data: { status }
        });
        uni.showToast({ title: "操作成功", icon: "success" });
        this.load();
      } catch (e) {}
    },
    async reschedule() {
      if (!this.id) return;
      if (this.totalMinutes <= 0) {
        uni.showToast({ title: "项目时长不正确", icon: "none" });
        return;
      }
      const start = parseLocalDateTime(this.date, this.time);
      if (!start) {
        uni.showToast({ title: "开始时间不正确", icon: "none" });
        return;
      }
      const end = new Date(start.getTime() + this.totalMinutes * 60 * 1000);
      try {
        await request({
          url: `/appointments/${this.id}`,
          method: "PUT",
          data: { start_at: toRFC3339Local(start), end_at: toRFC3339Local(end), status: "booked" }
        });
        uni.showToast({ title: "改期成功", icon: "success" });
        this.load();
      } catch (e) {
        // 冲突时后端会给 message：该技师在该时间段已有预约
      }
    }
    ,
    goOrder() {
      uni.navigateTo({ url: `/pages/orders/create?appointment_id=${this.id}` });
    }
  }
};
</script>

<style lang="scss" scoped>
.top {
  padding: 70rpx 30rpx 26rpx;
}
.title {
  font-size: 44rpx;
  font-weight: 900;
  padding: 0 10rpx 6rpx;
}
.subtitle {
  padding: 0 10rpx;
  color: rgba(31, 31, 46, 0.6);
  font-weight: 800;
}
.content {
  padding: 24rpx 24rpx 60rpx;
}
.block {
  padding: 22rpx;
  margin-bottom: 18rpx;
}
.h2 {
  font-size: 28rpx;
  font-weight: 900;
  margin-bottom: 12rpx;
}
.row {
  display: flex;
  padding: 10rpx 0;
}
.k {
  width: 140rpx;
  color: rgba(31, 31, 46, 0.6);
  font-weight: 800;
}
.v {
  flex: 1;
  font-weight: 900;
}
.it {
  display: flex;
  padding: 12rpx 0;
}
.itName {
  flex: 1;
  font-weight: 900;
}
.itMeta {
  color: rgba(31, 31, 46, 0.6);
  font-weight: 800;
  font-size: 24rpx;
}
.btns {
  display: flex;
  gap: 12rpx;
}
.mt2 {
  margin-top: 12rpx;
}
.btnOpen {
  width: 100%;
  height: 84rpx;
  line-height: 84rpx;
  border-radius: 999rpx;
  font-weight: 900;
}
.btn-outline {
  flex: 1;
  height: 84rpx;
  line-height: 84rpx;
  border-radius: 999rpx;
  background: #fff;
  border: 2rpx solid rgba(31, 31, 46, 0.12);
  font-weight: 900;
}
.btn-danger {
  flex: 1;
  height: 84rpx;
  line-height: 84rpx;
  border-radius: 999rpx;
  background: rgba(255, 71, 87, 0.12);
  color: #ff4757;
  font-weight: 900;
}
.timeRow {
  margin-top: 12rpx;
  display: flex;
  gap: 12rpx;
}
.pick {
  height: 84rpx;
  padding: 0 22rpx;
  border-radius: 16rpx;
  background: #f6f6fb;
  display: flex;
  align-items: center;
  font-weight: 900;
}
.hint {
  margin-top: 12rpx;
  color: rgba(31, 31, 46, 0.6);
  font-size: 24rpx;
  font-weight: 800;
}
.btn {
  margin-top: 14rpx;
  height: 92rpx;
  line-height: 92rpx;
  font-weight: 900;
}
.empty {
  text-align: center;
  margin-top: 60rpx;
  color: rgba(31, 31, 46, 0.55);
}
</style>
