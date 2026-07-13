<template>
  <view class="page hero-bg">
    <view class="wrap">
      <view class="card form">
        <view class="h1">门店信息</view>

        <view class="label">门店名称</view>
        <input v-model="form.name" class="input" placeholder="例如：XX美甲美睫" />

        <view class="label mt">联系电话</view>
        <input v-model="form.phone" class="input" placeholder="例如：138xxxxxx" />

        <view class="label mt">地址</view>
        <input v-model="form.address" class="input" placeholder="例如：XX路XX号" />

        <view class="label mt">营业时间</view>
        <input v-model="form.business_hours" class="input" placeholder="例如：10:00-22:00" />

        <view class="label mt">公告</view>
        <textarea v-model="form.notice" class="textarea" placeholder="例如：欢迎预约到店～" />

        <view class="label mt">门店 Logo（可选）</view>
        <view class="card2 pickRow" @click="chooseAndUpload">
          <view class="pickText">{{ form.logo_url ? '已上传（点击可更换）' : '点击选择并上传' }}</view>
          <view class="pickGo">上传</view>
        </view>
        <image v-if="form.logo_url" class="logo" :src="form.logo_url" mode="aspectFill"></image>

        <button class="btn-primary btn" @click="save">保存</button>
      </view>
    </view>
  </view>
</template>

<script>
import { request } from "../../utils/request";

export default {
  data() {
    return {
      form: {
        name: "",
        phone: "",
        address: "",
        business_hours: "",
        notice: "",
        logo_url: ""
      }
    };
  },
  onShow() {
    this.load();
  },
  methods: {
    async load() {
      try {
        const data = await request({ url: "/store", method: "GET" });
        this.form = { ...this.form, ...(data || {}) };
      } catch (e) {}
    },
    async save() {
      try {
        await request({ url: "/store", method: "PUT", data: this.form });
        uni.showToast({ title: "保存成功", icon: "success" });
      } catch (e) {}
    },
    chooseAndUpload() {
      const token = uni.getStorageSync("token") || "";
      const API_HOST = "http://127.0.0.1:8080";
      const uploadUrl = `${API_HOST}/api/v1/uploads`;
      uni.chooseImage({
        count: 1,
        success: async (res) => {
          const fp = (res.tempFilePaths || [])[0];
          if (!fp) return;
          uni.showLoading({ title: "上传中..." });
          try {
            const url = await new Promise((resolve, reject) => {
              uni.uploadFile({
                url: uploadUrl,
                filePath: fp,
                name: "file",
                header: token ? { Authorization: `Bearer ${token}` } : {},
                success: (r) => {
                  try {
                    const obj = typeof r.data === "string" ? JSON.parse(r.data) : r.data;
                    if (obj && obj.code === 0 && obj.data && obj.data.url) {
                      resolve(API_HOST + obj.data.url);
                      return;
                    }
                    reject(obj);
                  } catch (err) {
                    reject(err);
                  }
                },
                fail: reject
              });
            });
            this.form.logo_url = url;
          } catch (e) {
            uni.showToast({ title: "上传失败", icon: "none" });
          } finally {
            uni.hideLoading();
          }
        }
      });
    }
  }
};
</script>

<style lang="scss" scoped>
.wrap { padding: 70rpx 30rpx 60rpx; }
.form { padding: 34rpx; }
.h1 { font-size: 38rpx; font-weight: 900; margin-bottom: 18rpx; }
.label { font-size: 26rpx; color: #5b5b6d; }
.mt { margin-top: 22rpx; }
.input { margin-top: 12rpx; height: 88rpx; padding: 0 26rpx; border-radius: 16rpx; background: #f6f6fb; }
.textarea { margin-top: 12rpx; padding: 18rpx 22rpx; border-radius: 16rpx; background: #f6f6fb; min-height: 160rpx; }
.btn { margin-top: 30rpx; height: 92rpx; line-height: 92rpx; font-weight: 900; }
.card2 { margin-top: 12rpx; background: #fff; border-radius: 20rpx; padding: 12rpx; box-shadow: 0 12rpx 36rpx rgba(31,31,46,.06); }
.pickRow { display: flex; align-items: center; justify-content: space-between; padding: 18rpx 18rpx; }
.pickText { font-weight: 900; color: rgba(31,31,46,.85); }
.pickGo { font-weight: 900; color: #8a6cff; }
.logo { margin-top: 12rpx; width: 240rpx; height: 240rpx; border-radius: 20rpx; background: #f6f6fb; }
</style>

