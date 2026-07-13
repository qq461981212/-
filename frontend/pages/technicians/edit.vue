<template>
  <view class="page hero-bg">
    <view class="wrap">
      <view class="card form">
        <view class="h1">新增技师</view>

        <view class="label">姓名 *</view>
        <input v-model="form.name" class="input" placeholder="例如：小艾" />

        <view class="label mt">手机号</view>
        <input v-model="form.phone" class="input" placeholder="可不填" />

        <view class="label mt">技能标签</view>
        <input v-model="form.skills" class="input" placeholder="例如：日式美甲/轻欧美/单根嫁接" />

        <button class="btn-primary btn" @click="onSubmit">创建</button>
      </view>
    </view>
  </view>
</template>

<script>
import { request } from "../../../utils/request";

export default {
  data() {
    return {
      form: {
        name: "",
        phone: "",
        skills: ""
      }
    };
  },
  methods: {
    async onSubmit() {
      if (!this.form.name) {
        uni.showToast({ title: "姓名不能为空", icon: "none" });
        return;
      }
      try {
        await request({ url: "/technicians", method: "POST", data: this.form });
        uni.showToast({ title: "创建成功", icon: "success" });
        setTimeout(() => uni.navigateBack(), 400);
      } catch (e) {}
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
.btn {
  margin-top: 30rpx;
  height: 92rpx;
  line-height: 92rpx;
  font-weight: 800;
}
</style>

