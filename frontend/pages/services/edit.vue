<template>
  <view class="page hero-bg">
    <view class="wrap">
      <view class="card form">
        <view class="h1">新增项目</view>

        <view class="label">项目名称 *</view>
        <input v-model="form.name" class="input" placeholder="例如：日式美甲" />

        <view class="label mt">选择分类 *</view>
        <picker :range="categories" range-key="name" @change="onPickCategory">
          <view class="pick">
            {{ pickedCategory ? pickedCategory.name : "请选择分类" }}
          </view>
        </picker>

        <view class="catAdd">
          <input v-model="newCategoryName" class="input" placeholder="快速新增分类（例如：美甲）" />
          <button class="btn-primary btnSm" @click="createCategory">新增</button>
        </view>

        <view class="label mt">时长（分钟）</view>
        <input v-model.number="form.duration_minutes" class="input" type="number" placeholder="例如：90" />

        <view class="label mt">价格（元）</view>
        <input v-model="priceYuan" class="input" type="digit" placeholder="例如：199" />

        <view class="label mt">会员价（元）</view>
        <input v-model="memberPriceYuan" class="input" type="digit" placeholder="例如：179" />

        <view class="label mt">手工费（元）</view>
        <input v-model="manualFeeYuan" class="input" type="digit" placeholder="例如：20" />

        <view class="label mt">说明</view>
        <textarea v-model="form.description" class="textarea" placeholder="项目说明、注意事项等" />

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
        category_id: 0,
        name: "",
        duration_minutes: 60,
        price_cents: 0,
        member_price_cents: 0,
        manual_fee_cents: 0,
        description: ""
      },
      priceYuan: "",
      memberPriceYuan: "",
      manualFeeYuan: "",

      categories: [],
      pickedCategory: null,
      newCategoryName: ""
    };
  },
  onShow() {
    this.loadCategories();
  },
  methods: {
    async loadCategories() {
      try {
        const rows = await request({ url: "/services/categories", method: "GET" });
        // 仅展示启用的分类
        this.categories = (rows || []).filter((x) => x.is_active);
        if (!this.pickedCategory && this.categories.length) {
          this.pickedCategory = this.categories[0];
          this.form.category_id = this.pickedCategory.id;
        }
      } catch (e) {}
    },
    onPickCategory(e) {
      const idx = Number(e.detail.value);
      this.pickedCategory = this.categories[idx] || null;
      this.form.category_id = this.pickedCategory ? this.pickedCategory.id : 0;
    },
    async createCategory() {
      const name = (this.newCategoryName || "").trim();
      if (!name) {
        uni.showToast({ title: "分类名称不能为空", icon: "none" });
        return;
      }
      try {
        const cat = await request({
          url: "/services/categories",
          method: "POST",
          data: { name, sort: 0 }
        });
        this.newCategoryName = "";
        uni.showToast({ title: "分类已新增", icon: "success" });
        await this.loadCategories();
        // 自动选中新建分类
        const found = this.categories.find((x) => x.id === cat.id);
        if (found) {
          this.pickedCategory = found;
          this.form.category_id = found.id;
        }
      } catch (e) {}
    },
    async onSubmit() {
      if (!this.form.name) {
        uni.showToast({ title: "项目名称不能为空", icon: "none" });
        return;
      }
      if (!this.form.category_id) {
        uni.showToast({ title: "分类不能为空", icon: "none" });
        return;
      }
      this.form.price_cents = Math.round((Number(this.priceYuan || 0) * 100));
      this.form.member_price_cents = Math.round((Number(this.memberPriceYuan || 0) * 100));
      this.form.manual_fee_cents = Math.round((Number(this.manualFeeYuan || 0) * 100));
      try {
        await request({ url: "/services/items", method: "POST", data: this.form });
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
.pick {
  margin-top: 12rpx;
  height: 88rpx;
  padding: 0 26rpx;
  border-radius: 16rpx;
  background: #f6f6fb;
  display: flex;
  align-items: center;
  font-weight: 900;
}
.catAdd {
  margin-top: 12rpx;
  display: flex;
  gap: 12rpx;
  align-items: center;
}
.btnSm {
  height: 84rpx;
  line-height: 84rpx;
  padding: 0 24rpx;
  font-weight: 900;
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
</style>
