<template>
  <view class="page hero-bg">
    <view class="wrap">
      <view class="card form">
        <view class="h1">创建预约</view>

        <!-- 客户类型 -->
        <view class="label">客户类型</view>
        <view class="seg">
          <view class="seg-item" :class="{ on: customerType === 'member' }" @click="customerType = 'member'">会员</view>
          <view class="seg-item" :class="{ on: customerType === 'guest' }" @click="customerType = 'guest'">散客</view>
        </view>

        <!-- 会员：手机号搜索选择 -->
        <view v-if="customerType === 'member'">
          <view class="label mt">会员手机号</view>
          <view class="searchRow">
            <input v-model="memberKeyword" class="input" placeholder="输入手机号/姓名" />
            <button class="btn-primary btnSm" @click="searchMembers">搜索</button>
          </view>
          <view v-if="memberOptions.length" class="picker card2">
            <view class="opt" v-for="m in memberOptions" :key="m.id" @click="selectMember(m)">
              {{ m.name || '未命名' }} · {{ m.phone }}
            </view>
          </view>
          <view v-if="selectedMember" class="picked">
            已选择：{{ selectedMember.name || '未命名' }} · {{ selectedMember.phone }}
          </view>
        </view>

        <!-- 散客：信息 -->
        <view v-else>
          <view class="label mt">散客手机号 *</view>
          <input v-model="guestPhone" class="input" placeholder="必填" />
          <view class="label mt">散客姓名</view>
          <input v-model="guestName" class="input" placeholder="可不填" />
        </view>

        <!-- 技师 -->
        <view class="label mt">选择技师 *</view>
        <picker :range="technicians" range-key="name" @change="onPickTechnician">
          <view class="pick">
            {{ pickedTechnician ? pickedTechnician.name : "请选择技师" }}
          </view>
        </picker>

        <view class="label mt">关联款式（可选）</view>
        <view class="card2 pickRow" @click="goPickStyle">
          <view class="pickText">{{ styleName || (styleId ? ('款式ID ' + styleId) : '点击选择款式') }}</view>
          <view class="pickGo">选择</view>
        </view>

        <!-- 项目（多选） -->
        <view class="label mt">选择项目（可多选）*</view>
        <view class="items card2">
          <view class="it" v-for="s in serviceItems" :key="s.id" @click="toggleItem(s)">
            <view class="chk" :class="{ on: isSelected(s.id) }"></view>
            <view class="itName">{{ s.name }}</view>
            <view class="itMeta">{{ s.duration_minutes }} 分钟 · ¥{{ (s.price_cents || 0) / 100 }}</view>
          </view>
        </view>

        <!-- 时间 -->
        <view class="label mt">开始时间 *</view>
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

        <view class="label mt">线下定金（元，可填 0）</view>
        <input v-model="depositYuan" class="input" type="digit" placeholder="例如：50" />

        <view class="label mt">备注</view>
        <textarea v-model="note" class="textarea" placeholder="偏好、到店提醒等" />

        <button class="btn-primary btn" @click="submit">创建预约</button>
      </view>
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
      customerType: "member",

      memberKeyword: "",
      memberOptions: [],
      selectedMember: null,

      guestPhone: "",
      guestName: "",

      technicians: [],
      pickedTechnician: null,

      styleId: "",
      styleName: "",

      serviceItems: [],
      selectedItemIds: [],

      date,
      time,
      depositYuan: "0",
      note: ""
    };
  },
  computed: {
    totalMinutes() {
      let sum = 0;
      for (const s of this.serviceItems) {
        if (this.selectedItemIds.includes(s.id)) {
          sum += Number(s.duration_minutes || 0);
        }
      }
      return sum;
    },
    endPreview() {
      const start = parseLocalDateTime(this.date, this.time);
      if (!start) return "-";
      if (this.totalMinutes <= 0) return "-";
      const end = new Date(start.getTime() + this.totalMinutes * 60 * 1000);
      return `${String(end.getHours()).padStart(2, "0")}:${String(end.getMinutes()).padStart(2, "0")}`;
    }
  },
  onLoad(query) {
    if (query.date) this.date = query.date;
    this.loadBasics();
  },
  methods: {
    async loadBasics() {
      // 技师列表 + 项目列表
      try {
        const [techs, items] = await Promise.all([
          request({ url: "/technicians", method: "GET" }),
          request({ url: "/services/items", method: "GET" })
        ]);
        this.technicians = techs || [];
        this.serviceItems = (items || []).filter((x) => x.is_active);
      } catch (e) {}
    },

    async searchMembers() {
      try {
        const res = await request({
          url: "/members",
          method: "GET",
          data: { page: 1, page_size: 20, keyword: this.memberKeyword }
        });
        this.memberOptions = res.list || [];
      } catch (e) {}
    },
    selectMember(m) {
      this.selectedMember = m;
      this.memberOptions = [];
    },

    onPickTechnician(e) {
      const idx = Number(e.detail.value);
      this.pickedTechnician = this.technicians[idx] || null;
    },

    isSelected(id) {
      return this.selectedItemIds.includes(id);
    },
    toggleItem(s) {
      const id = s.id;
      const i = this.selectedItemIds.indexOf(id);
      if (i >= 0) this.selectedItemIds.splice(i, 1);
      else this.selectedItemIds.push(id);
    },

    async submit() {
      if (!this.pickedTechnician) {
        uni.showToast({ title: "请选择技师", icon: "none" });
        return;
      }
      if (!this.selectedItemIds.length) {
        uni.showToast({ title: "请选择至少一个项目", icon: "none" });
        return;
      }

      const start = parseLocalDateTime(this.date, this.time);
      if (!start) {
        uni.showToast({ title: "开始时间不正确", icon: "none" });
        return;
      }
      if (this.totalMinutes <= 0) {
        uni.showToast({ title: "项目时长不正确", icon: "none" });
        return;
      }
      const end = new Date(start.getTime() + this.totalMinutes * 60 * 1000);

      // 线下记账：元 -> 分
      const depositCents = Math.round(Number(this.depositYuan || 0) * 100);

      // 会员/散客处理
      let memberId = null;
      let guestName = "";
      let guestPhone = "";
      if (this.customerType === "member") {
        if (!this.selectedMember) {
          uni.showToast({ title: "请选择会员", icon: "none" });
          return;
        }
        memberId = this.selectedMember.id;
      } else {
        guestPhone = this.guestPhone.trim();
        guestName = this.guestName.trim();
        if (!guestPhone) {
          uni.showToast({ title: "散客手机号不能为空", icon: "none" });
          return;
        }
      }

      const items = this.selectedItemIds.map((id) => ({
        service_item_id: id,
        quantity: 1
      }));

      try {
        await request({
          url: "/appointments",
          method: "POST",
          data: {
            member_id: memberId,
            guest_name: guestName,
            guest_phone: guestPhone,
            style_id: this.styleId ? Number(this.styleId) : null,
            technician_id: this.pickedTechnician.id,
            start_at: toRFC3339Local(start),
            end_at: toRFC3339Local(end),
            deposit_cents: depositCents,
            note: this.note,
            items
          }
        });
        uni.showToast({ title: "创建成功", icon: "success" });
        setTimeout(() => uni.navigateBack(), 500);
      } catch (e) {
        // 后端冲突会返回 message：该技师在该时间段已有预约
      }
    }
    ,
    goPickStyle() {
      uni.navigateTo({
        url: "/pages/styles/index?pick=1",
        success: (res) => {
          res.eventChannel.on("pickStyle", (payload) => {
            this.styleId = String(payload.id || "");
            this.styleName = payload.name || "";
          });
        }
      });
    }
  }
};
</script>

<style lang="scss" scoped>
.wrap {
  padding: 70rpx 30rpx 60rpx;
}
.form {
  padding: 34rpx;
}
.h1 {
  font-size: 38rpx;
  font-weight: 900;
  margin-bottom: 18rpx;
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
.textarea {
  margin-top: 12rpx;
  padding: 18rpx 22rpx;
  border-radius: 16rpx;
  background: #f6f6fb;
  min-height: 160rpx;
}
.btn {
  margin-top: 30rpx;
  height: 92rpx;
  line-height: 92rpx;
  font-weight: 800;
}
.seg {
  margin-top: 12rpx;
  display: flex;
  gap: 12rpx;
}
.seg-item {
  flex: 1;
  height: 76rpx;
  border-radius: 16rpx;
  background: #f6f6fb;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 900;
  color: rgba(31, 31, 46, 0.7);
}
.seg-item.on {
  background: linear-gradient(135deg, rgba(255, 77, 141, 0.22), rgba(138, 108, 255, 0.22));
  color: #2a2a3c;
}
.searchRow {
  margin-top: 12rpx;
  display: flex;
  gap: 12rpx;
  align-items: center;
}
.btnSm {
  height: 84rpx;
  line-height: 84rpx;
  padding: 0 24rpx;
  font-weight: 800;
}
.picker {
  margin-top: 12rpx;
}
.card2 {
  background: #fff;
  border-radius: 20rpx;
  padding: 10rpx 12rpx;
  box-shadow: 0 12rpx 36rpx rgba(31, 31, 46, 0.06);
}
.pickRow { display: flex; align-items: center; justify-content: space-between; padding: 18rpx 18rpx; }
.pickText { font-weight: 900; color: rgba(31,31,46,.85); }
.pickGo { font-weight: 900; color: #8a6cff; }
.opt {
  padding: 18rpx 12rpx;
  border-radius: 16rpx;
}
.opt:active {
  background: #f6f6fb;
}
.picked {
  margin-top: 10rpx;
  color: rgba(31, 31, 46, 0.75);
  font-weight: 800;
  font-size: 24rpx;
}
.pick {
  margin-top: 12rpx;
  height: 84rpx;
  padding: 0 22rpx;
  border-radius: 16rpx;
  background: #f6f6fb;
  display: flex;
  align-items: center;
  font-weight: 900;
}
.items {
  margin-top: 12rpx;
}
.it {
  display: flex;
  align-items: center;
  gap: 14rpx;
  padding: 16rpx 10rpx;
  border-radius: 16rpx;
}
.it:active {
  background: #f6f6fb;
}
.chk {
  width: 34rpx;
  height: 34rpx;
  border-radius: 10rpx;
  background: #f0f0f7;
  border: 2rpx solid rgba(31, 31, 46, 0.15);
}
.chk.on {
  background: linear-gradient(135deg, rgba(255, 77, 141, 0.9), rgba(138, 108, 255, 0.9));
  border-color: transparent;
}
.itName {
  flex: 1;
  font-weight: 900;
}
.itMeta {
  font-size: 22rpx;
  color: rgba(31, 31, 46, 0.6);
  font-weight: 800;
}
.timeRow {
  margin-top: 12rpx;
  display: flex;
  gap: 12rpx;
}
.hint {
  margin-top: 12rpx;
  color: rgba(31, 31, 46, 0.6);
  font-size: 24rpx;
  font-weight: 800;
}
</style>
