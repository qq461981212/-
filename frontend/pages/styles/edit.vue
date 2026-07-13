<template>
  <view class="page hero-bg">
    <view class="wrap">
      <view class="card form">
        <view class="h1">{{ id ? "编辑款式" : "新增款式" }}</view>

        <view class="label">分类 *</view>
        <picker :range="categories" range-key="name" @change="onPickCategory">
          <view class="pick">{{ pickedCategory ? pickedCategory.name : "请选择分类" }}</view>
        </picker>
        <view class="catAdd">
          <input v-model="newCategoryName" class="input" placeholder="快速新增分类（例如：法式）" />
          <button class="btn-primary btnSm" @click="createCategory">新增</button>
        </view>

        <view class="label mt">名称 *</view>
        <input v-model="name" class="input" placeholder="例如：显白猫眼法式" />

        <view class="label mt">价格区间（元）</view>
        <view class="row2">
          <input v-model="minPriceYuan" class="input" type="digit" placeholder="最低价" />
          <input v-model="maxPriceYuan" class="input" type="digit" placeholder="最高价" />
        </view>

        <view class="label mt">时长（分钟）</view>
        <input v-model.number="durationMinutes" class="input" type="number" placeholder="例如：90" />

        <view class="label mt">描述</view>
        <textarea v-model="description" class="textarea" placeholder="适合肤色/手型/注意事项等" />

        <view class="label mt">图片</view>
        <view class="imgs card2">
          <view class="imgBox" v-for="(u, idx) in images" :key="idx">
            <image class="thumb" :src="u" mode="aspectFill" @click="preview(u)"></image>
            <view class="rm" @click="removeImage(idx)">删</view>
          </view>
          <button class="btn-outline addImg" @click="chooseAndUpload">+ 选择并上传</button>
        </view>
        <view class="hint">说明：图片会上传到后端 /uploads，后续可换对象存储。</view>

        <view class="label mt">图片URL（可选，手动补充）</view>
        <textarea v-model="imagesText" class="textarea" placeholder="每行一个图片URL（可不填）" />

        <view class="label mt">标签（用逗号分隔）</view>
        <input v-model="tagsText" class="input" placeholder="例如：显白,猫眼,法式" />

        <button class="btn-primary btn" @click="submit">{{ id ? "保存" : "创建" }}</button>
      </view>
    </view>
  </view>
</template>

<script>
import { request } from "../../../utils/request";

export default {
  data() {
    return {
      id: "",
      categories: [],
      pickedCategory: null,
      newCategoryName: "",

      name: "",
      description: "",
      minPriceYuan: "",
      maxPriceYuan: "",
      durationMinutes: 60,
      imagesText: "",
      images: [],
      tagsText: ""
    };
  },
  onLoad(q) {
    this.id = q.id || "";
  },
  onShow() {
    this.loadCategories().then(() => {
      if (this.id) this.loadDetail();
    });
  },
  methods: {
    async loadCategories() {
      try {
        const rows = await request({ url: "/style_categories", method: "GET" });
        this.categories = (rows || []).filter((x) => x.is_active);
        if (!this.pickedCategory && this.categories.length) this.pickedCategory = this.categories[0];
      } catch (e) {}
    },
    onPickCategory(e) {
      const idx = Number(e.detail.value);
      this.pickedCategory = this.categories[idx] || null;
    },
    async createCategory() {
      const name = (this.newCategoryName || "").trim();
      if (!name) {
        uni.showToast({ title: "分类名称不能为空", icon: "none" });
        return;
      }
      try {
        const cat = await request({ url: "/style_categories", method: "POST", data: { name, sort: 0 } });
        this.newCategoryName = "";
        await this.loadCategories();
        this.pickedCategory = this.categories.find((x) => x.id === cat.id) || this.pickedCategory;
        uni.showToast({ title: "分类已新增", icon: "success" });
      } catch (e) {}
    },
    async loadDetail() {
      try {
        const data = await request({ url: `/styles/${this.id}`, method: "GET" });
        const s = data.style;
        this.name = s.name || "";
        this.description = s.description || "";
        this.minPriceYuan = String((s.min_price_cents || 0) / 100);
        this.maxPriceYuan = String((s.max_price_cents || 0) / 100);
        this.durationMinutes = s.duration_minutes || 60;
        this.pickedCategory = this.categories.find((x) => x.id === s.category_id) || this.pickedCategory;
        this.images = (data.images || []).map((x) => x.url);
        this.imagesText = "";
        this.tagsText = (data.tags || []).map((x) => x.name).join(",");
      } catch (e) {}
    },
    preview(url) {
      const urls = (this.images || []).filter(Boolean);
      uni.previewImage({ urls, current: url });
    },
    removeImage(idx) {
      this.images.splice(idx, 1);
    },
    async chooseAndUpload() {
      const token = uni.getStorageSync("token") || "";
      // 这里先固定后端地址；后续可做成可配置
      const API_HOST = "http://127.0.0.1:8080";
      const uploadUrl = `${API_HOST}/api/v1/uploads`;

      uni.chooseImage({
        count: 9,
        success: async (res) => {
          const files = res.tempFilePaths || [];
          if (!files.length) return;
          uni.showLoading({ title: "上传中..." });
          try {
            for (const fp of files) {
              // eslint-disable-next-line no-await-in-loop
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
              this.images.push(url);
            }
          } catch (e) {
            uni.showToast({ title: "上传失败", icon: "none" });
          } finally {
            uni.hideLoading();
          }
        }
      });
    },
    async submit() {
      if (!this.pickedCategory) {
        uni.showToast({ title: "请选择分类", icon: "none" });
        return;
      }
      if (!this.name.trim()) {
        uni.showToast({ title: "名称不能为空", icon: "none" });
        return;
      }

      const manualImages = (this.imagesText || "")
        .split("\n")
        .map((x) => x.trim())
        .filter(Boolean);
      const images = [...(this.images || []), ...manualImages].filter(Boolean);
      const tags = (this.tagsText || "")
        .split(/[，,]/)
        .map((x) => x.trim())
        .filter(Boolean);

      const payload = {
        category_id: this.pickedCategory.id,
        name: this.name,
        description: this.description,
        min_price_cents: Math.round(Number(this.minPriceYuan || 0) * 100),
        max_price_cents: Math.round(Number(this.maxPriceYuan || 0) * 100),
        duration_minutes: Number(this.durationMinutes || 60),
        images,
        tags
      };

      try {
        if (!this.id) {
          await request({ url: "/styles", method: "POST", data: payload });
          uni.showToast({ title: "创建成功", icon: "success" });
          setTimeout(() => uni.navigateBack(), 400);
          return;
        }
        await request({ url: `/styles/${this.id}`, method: "PUT", data: payload });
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
.h1 { font-size: 38rpx; font-weight: 900; margin-bottom: 18rpx; }
.label { font-size: 26rpx; color: #5b5b6d; }
.mt { margin-top: 22rpx; }
.hint { margin-top: 10rpx; color: rgba(31,31,46,.6); font-size: 24rpx; font-weight: 800; }
.pick { margin-top: 12rpx; height: 88rpx; padding: 0 26rpx; border-radius: 16rpx; background: #f6f6fb; display: flex; align-items: center; font-weight: 900; }
.input { margin-top: 12rpx; height: 88rpx; padding: 0 26rpx; border-radius: 16rpx; background: #f6f6fb; }
.textarea { margin-top: 12rpx; padding: 18rpx 22rpx; border-radius: 16rpx; background: #f6f6fb; min-height: 160rpx; }
.btn { margin-top: 30rpx; height: 92rpx; line-height: 92rpx; font-weight: 900; }
.row2 { display: flex; gap: 12rpx; }
.catAdd { margin-top: 12rpx; display: flex; gap: 12rpx; align-items: center; }
.btnSm { height: 84rpx; line-height: 84rpx; padding: 0 24rpx; font-weight: 900; }
.card2 { margin-top: 12rpx; background: #fff; border-radius: 20rpx; padding: 12rpx; box-shadow: 0 12rpx 36rpx rgba(31,31,46,.06); }
.imgs { display: flex; flex-wrap: wrap; gap: 12rpx; }
.imgBox { width: 210rpx; position: relative; }
.thumb { width: 210rpx; height: 210rpx; border-radius: 18rpx; background: #f6f6fb; }
.rm { position: absolute; right: 8rpx; top: 8rpx; padding: 6rpx 10rpx; border-radius: 999rpx; background: rgba(255,71,87,.12); color: #ff4757; font-weight: 900; font-size: 22rpx; }
.btn-outline { height: 76rpx; line-height: 76rpx; border-radius: 999rpx; background: #fff; border: 2rpx solid rgba(31,31,46,.12); font-weight: 900; font-size: 26rpx; padding: 0 22rpx; }
.addImg { width: 210rpx; }
</style>
