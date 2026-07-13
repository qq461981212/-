<template>
  <view class="page hero-bg">
    <view class="wrap">
      <view class="card form">
        <view class="h1">开单收银（线下记账）</view>

        <view class="label">客户类型</view>
        <view class="seg">
          <view class="seg-item" :class="{ on: customerType === 'member' }" @click="switchCustomer('member')">会员</view>
          <view class="seg-item" :class="{ on: customerType === 'guest' }" @click="switchCustomer('guest')">散客</view>
        </view>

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
        <view v-else>
          <view class="label mt">散客手机号 *</view>
          <input v-model="guestPhone" class="input" placeholder="必填" />
          <view class="label mt">散客姓名</view>
          <input v-model="guestName" class="input" placeholder="可不填" />
        </view>

        <view class="label mt">支付方式</view>
        <picker :range="payMethodsUI" range-key="label" @change="onPickPayMethod">
          <view class="pick">{{ payMethodLabel }}</view>
        </picker>
        <view v-if="paymentMethod === 'balance'" class="picked">
          可用余额：¥ {{ walletAvailableYuan }}
          <text v-if="walletInsufficient" style="color:#ff4757;">（余额不足）</text>
        </view>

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

        <view v-if="customerType === 'member' && selectedMember" class="card2 mt assets">
          <view class="arow">
            <view class="ak">卡券抵扣</view>
            <view class="av">{{ couponLabel }}</view>
            <view class="pickGo" @click.stop="pickCoupon">选择</view>
          </view>
          <view v-if="selectedCoupon" class="arow sub">
            <view class="ak">预计优惠</view>
            <view class="av">- ¥ {{ (couponDiscountCentsEst / 100).toFixed(2) }}</view>
            <view class="pickGo" @click.stop="clearCoupon">清除</view>
          </view>
          <view class="arow">
            <view class="ak">次卡/套餐</view>
            <view class="av">{{ packageLabel }}</view>
            <view class="pickGo" @click.stop="pickPackage">选择</view>
          </view>
          <view v-if="selectedPackage" class="arow sub">
            <view class="ak">消耗次数</view>
            <input v-model="packageConsumeTimesText" class="miniInput" type="number" placeholder="1" />
            <view class="av">预计优惠 - ¥ {{ (packageDiscountCentsEst / 100).toFixed(2) }}</view>
            <view class="pickGo" @click.stop="clearPackage">清除</view>
          </view>
        </view>

        <view class="label mt">选择项目（可多选）*</view>
        <view class="items card2">
          <view class="it" v-for="s in serviceItems" :key="s.id" @click="toggleItem(s)">
            <view class="chk" :class="{ on: isSelected(s.id) }"></view>
            <view class="itName">{{ s.name }}</view>
            <view class="itMeta">
              {{ s.duration_minutes }} 分钟 ·
              <text v-if="customerType === 'member' && s.member_price_cents > 0">会员¥{{ s.member_price_cents / 100 }}</text>
              <text v-else>¥{{ (s.price_cents || 0) / 100 }}</text>
            </view>
          </view>
        </view>

        <view class="sum card2">
          <view class="srow">
            <view class="sk">合计</view>
            <view class="sv">¥ {{ totalYuan }}</view>
          </view>
        <view class="srow" v-if="rules.allow_manual_discount">
            <view class="sk">优惠（元，预留）</view>
            <input v-model="discountYuan" class="sinput" type="digit" placeholder="0" />
          </view>
          <view class="srow">
            <view class="sk">应收</view>
            <view class="sv strong">¥ {{ payYuan }}</view>
          </view>
        </view>

        <view class="label mt">备注</view>
        <textarea v-model="note" class="textarea" placeholder="例如：加购卸甲/备注偏好等" />

        <button class="btn-primary btn" @click="submit">确认收款并生成订单</button>
      </view>
    </view>
  </view>
</template>

<script>
import { request } from "../../../utils/request";

export default {
  data() {
    return {
      customerType: "member",

      memberKeyword: "",
      memberOptions: [],
      selectedMember: null,

      guestPhone: "",
      guestName: "",

      payMethods: [
        { label: "现金", value: "cash" },
        { label: "余额(储值)", value: "balance" },
        { label: "微信", value: "wechat" },
        { label: "支付宝", value: "alipay" },
        { label: "银行卡", value: "bank" },
        { label: "其他", value: "other" }
      ],
      paymentMethod: "cash",
      memberWallet: { balance_cents: 0, gift_cents: 0 },

      // 会员资产（卡券/次卡套餐）
      coupons: [],
      couponTemplates: {},
      selectedCoupon: null,
      packages: [],
      packageProducts: {},
      selectedPackage: null,
      packageConsumeTimesText: "1",

      technicians: [],
      pickedTechnician: null,

      serviceItems: [],
      selectedItemIds: [],

      rules: { allow_manual_discount: true },
      discountYuan: "0",
      note: "",

      // 可选：从预约进入开单时带入
      appointmentId: "",
      // 可选：从款式库选择
      styleId: "",
      styleName: ""
    };
  },
  onLoad(query) {
    this.appointmentId = query.appointment_id || "";
    this.styleId = query.style_id || "";
    this.styleName = query.style_name || "";
  },
  computed: {
    payMethodsUI() {
      // 散客不支持余额支付
      if (this.customerType !== "member") {
        return (this.payMethods || []).filter((x) => x.value !== "balance");
      }
      return this.payMethods || [];
    },
    payMethodLabel() {
      const m = (this.payMethodsUI || []).find((x) => x.value === this.paymentMethod);
      return m ? m.label : "现金";
    },
    walletAvailableCents() {
      const w = this.memberWallet || {};
      return Number(w.balance_cents || 0) + Number(w.gift_cents || 0);
    },
    walletAvailableYuan() {
      return (this.walletAvailableCents / 100).toFixed(2);
    },
    walletInsufficient() {
      // 前端先做一个粗略校验：>=（总价-优惠）；抹零可能让应收更低，所以这里只会更“保守”
      if (this.paymentMethod !== "balance") return false;
      return this.walletAvailableCents < this.payCentsEst;
    },
    // 估算应收（未考虑后端抹零规则，仅用于前端展示/余额不足提示）
    payCentsEst() {
      const v = this.totalCents - this.discountCents - this.couponDiscountCentsEst - this.packageDiscountCentsEst;
      return Math.max(0, Number(v || 0));
    },
    couponLabel() {
      if (!this.selectedCoupon) return "不使用";
      const tpl = this.couponTemplates[this.selectedCoupon.template_id] || {};
      return `${tpl.name || ("券#" + this.selectedCoupon.id)}（${this.couponDesc(tpl)}）`;
    },
    packageLabel() {
      if (!this.selectedPackage) return "不使用";
      const prod = this.packageProducts[this.selectedPackage.product_id] || {};
      return `${prod.name || ("套餐#" + this.selectedPackage.id)}（剩余${this.selectedPackage.remaining_times}次）`;
    },
    couponDiscountCentsEst() {
      if (!this.selectedCoupon) return 0;
      const tpl = this.couponTemplates[this.selectedCoupon.template_id] || null;
      if (!tpl) return 0;
      const base = Math.max(0, this.totalCents - this.discountCents);
      if ((tpl.min_spend_cents || 0) > 0 && base < tpl.min_spend_cents) return 0;
      let applicable = base;
      if (tpl.service_item_id) {
        applicable = this.subtotalByServiceId(tpl.service_item_id);
      }
      if (tpl.type === "amount") {
        return Math.min(Number(tpl.amount_cents || 0), Number(applicable || 0));
      }
      if (tpl.type === "discount") {
        const rate = Number(tpl.discount_rate || 0);
        if (rate <= 0 || rate >= 1) return 0;
        const d = Math.round(Number(applicable || 0) * (1 - rate));
        return Math.min(d, Number(applicable || 0));
      }
      return 0;
    },
    packageConsumeTimes() {
      const n = parseInt(this.packageConsumeTimesText || "1", 10);
      if (!n || n <= 0) return 1;
      return n;
    },
    packageDiscountCentsEst() {
      if (!this.selectedPackage) return 0;
      const prod = this.packageProducts[this.selectedPackage.product_id] || null;
      if (!prod) return 0;
      const serviceId = prod.service_item_id || this.packageServiceItemIdGuess();
      if (!serviceId) return 0;
      const unit = this.unitPriceByServiceId(serviceId);
      if (!unit) return 0;
      const maxSubtotal = this.subtotalByServiceId(serviceId);
      const d = unit * this.packageConsumeTimes;
      return Math.min(d, maxSubtotal);
    },
    totalCents() {
      let sum = 0;
      for (const s of this.serviceItems) {
        if (this.selectedItemIds.includes(s.id)) {
          let unit = s.price_cents || 0;
          if (this.customerType === "member" && (s.member_price_cents || 0) > 0) unit = s.member_price_cents;
          sum += Number(unit);
        }
      }
      return sum;
    },
    totalYuan() {
      return (this.totalCents / 100).toFixed(2);
    },
    discountCents() {
      if (!this.rules.allow_manual_discount) return 0;
      const d = Math.round(Number(this.discountYuan || 0) * 100);
      if (d < 0) return 0;
      return Math.min(d, this.totalCents);
    },
    payYuan() {
      return (this.payCentsEst / 100).toFixed(2);
    }
  },
  onShow() {
    this.loadBasics();
  },
  methods: {
    switchCustomer(type) {
      this.customerType = type;
      // 切到散客时，自动回退支付方式
      if (type !== "member" && this.paymentMethod === "balance") {
        this.paymentMethod = "cash";
      }
    },
    onPickPayMethod(e) {
      const idx = Number(e.detail.value);
      this.paymentMethod = (this.payMethodsUI[idx] || {}).value || "cash";
      if (this.paymentMethod === "balance") {
        // 余额支付仅支持会员
        if (this.customerType !== "member") {
          uni.showToast({ title: "余额支付仅支持会员", icon: "none" });
          this.paymentMethod = "cash";
          return;
        }
        if (this.selectedMember && this.selectedMember.id) {
          this.loadMemberWallet(this.selectedMember.id);
        }
      }
    },
    async loadBasics() {
      try {
        // 规则配置
        try {
          const rules = await request({ url: "/settings/rules", method: "GET" });
          this.rules = { ...(this.rules || {}), ...(rules || {}) };
        } catch (e) {}

        const [items, techs] = await Promise.all([
          request({ url: "/services/items", method: "GET" }),
          request({ url: "/technicians", method: "GET" })
        ]);
        this.serviceItems = (items || []).filter((x) => x.is_active);
        this.technicians = (techs || []).filter((x) => x.is_active);

        // 如果从预约进入开单，则自动带入信息
        if (this.appointmentId) {
          await this.loadFromAppointment();
        }
      } catch (e) {}
    },
    async loadFromAppointment() {
      try {
        const data = await request({ url: `/appointments/${this.appointmentId}`, method: "GET" });
        const appt = data.appointment;
        const apptItems = data.items || [];

        // 客户信息
        if (appt.member_id) {
          this.customerType = "member";
          // 这里直接带入 member_id（不再要求用户重新选择）
          this.selectedMember = { id: appt.member_id, name: "", phone: "" };
          this.loadMemberWallet(appt.member_id);
          this.loadMemberAssets(appt.member_id);
        } else {
          this.customerType = "guest";
          this.guestPhone = appt.guest_phone || "";
          this.guestName = appt.guest_name || "";
        }

        // 技师
        this.pickedTechnician = (this.technicians || []).find((x) => x.id === appt.technician_id) || null;

        // 项目
        this.selectedItemIds = apptItems.map((x) => x.service_item_id);

        // 款式
        if (appt.style_id) {
          this.styleId = String(appt.style_id);
          this.styleName = "";
        }
      } catch (e) {}
    },

    goPickStyle() {
      // 复用款式库列表页作为“选择器”
      uni.navigateTo({
        url: "/pages/styles/index?pick=1",
        success: (res) => {
          res.eventChannel.on("pickStyle", (payload) => {
            this.styleId = String(payload.id || "");
            this.styleName = payload.name || "";
          });
        }
      });
    },
    onPickTechnician(e) {
      const idx = Number(e.detail.value);
      this.pickedTechnician = this.technicians[idx] || null;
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
      // 选择会员后拉取余额/积分（用于余额支付提示）
      this.loadMemberWallet(m.id);
      this.loadMemberAssets(m.id);
    },
    async loadMemberWallet(memberId) {
      if (!memberId) return;
      try {
        const w = await request({ url: `/members/${memberId}/wallet`, method: "GET" });
        this.memberWallet = w || { balance_cents: 0, gift_cents: 0 };
      } catch (e) {}
    },
    async loadMemberAssets(memberId) {
      if (!memberId) return;
      try {
        const [couponsRes, packagesRes] = await Promise.all([
          request({ url: `/members/${memberId}/coupons`, method: "GET" }),
          request({ url: `/members/${memberId}/packages`, method: "GET" })
        ]);
        const coupons = (couponsRes && couponsRes.list) || [];
        this.couponTemplates = (couponsRes && couponsRes.templates) || {};
        this.coupons = coupons.filter((x) => x.status === "unused");

        const packages = (packagesRes && packagesRes.list) || [];
        this.packageProducts = (packagesRes && packagesRes.products) || {};
        this.packages = packages.filter((x) => x.status === "active" && (x.remaining_times || 0) > 0);
      } catch (e) {}
    },
    couponDesc(tpl) {
      if (!tpl) return "";
      if (tpl.type === "amount") return `立减¥${(tpl.amount_cents || 0) / 100}`;
      if (tpl.type === "discount") return `${Math.round((tpl.discount_rate || 0) * 100)}折`;
      return "";
    },
    subtotalByServiceId(serviceId) {
      // 前端估算：当前仅支持每个项目 quantity=1，所以小计=单价
      if (!this.selectedItemIds.includes(serviceId)) return 0;
      return this.unitPriceByServiceId(serviceId);
    },
    unitPriceByServiceId(serviceId) {
      const s = (this.serviceItems || []).find((x) => x.id === serviceId);
      if (!s) return 0;
      let unit = s.price_cents || 0;
      if (this.customerType === "member" && (s.member_price_cents || 0) > 0) unit = s.member_price_cents;
      return Number(unit || 0);
    },
    packageServiceItemIdGuess() {
      if (this.selectedItemIds && this.selectedItemIds.length) return this.selectedItemIds[0];
      return 0;
    },
    pickCoupon() {
      const opts = ["不使用卡券"].concat(
        (this.coupons || []).map((c) => {
          const tpl = this.couponTemplates[c.template_id] || {};
          return `${tpl.name || "卡券"}（${this.couponDesc(tpl)}）`;
        })
      );
      uni.showActionSheet({
        itemList: opts,
        success: (res) => {
          const idx = Number(res.tapIndex || 0);
          if (idx === 0) {
            this.clearCoupon();
            return;
          }
          this.selectedCoupon = (this.coupons || [])[idx - 1] || null;
        }
      });
    },
    clearCoupon() {
      this.selectedCoupon = null;
    },
    pickPackage() {
      const opts = ["不使用次卡/套餐"].concat(
        (this.packages || []).map((p) => {
          const prod = this.packageProducts[p.product_id] || {};
          return `${prod.name || "次卡/套餐"}（剩余${p.remaining_times}次）`;
        })
      );
      uni.showActionSheet({
        itemList: opts,
        success: (res) => {
          const idx = Number(res.tapIndex || 0);
          if (idx === 0) {
            this.clearPackage();
            return;
          }
          this.selectedPackage = (this.packages || [])[idx - 1] || null;
          this.packageConsumeTimesText = "1";
        }
      });
    },
    clearPackage() {
      this.selectedPackage = null;
      this.packageConsumeTimesText = "1";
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
      if (!this.selectedItemIds.length) {
        uni.showToast({ title: "请选择至少一个项目", icon: "none" });
        return;
      }
      if (!this.pickedTechnician) {
        uni.showToast({ title: "请选择技师", icon: "none" });
        return;
      }

      let memberId = null;
      let guestName = "";
      let guestPhone = "";
      if (this.customerType === "member") {
        if (!this.selectedMember) {
          uni.showToast({ title: "请选择会员", icon: "none" });
          return;
        }
        memberId = this.selectedMember.id;
        if (this.paymentMethod === "balance") {
          // 余额支付：前端先提示一次余额不足（最终以服务端校验为准）
          if (this.walletInsufficient) {
            uni.showToast({ title: "会员余额不足", icon: "none" });
            return;
          }
        }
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
        technician_id: 0,
        quantity: 1
      }));

      try {
        const order = await request({
          url: "/orders",
          method: "POST",
          data: {
            technician_id: this.pickedTechnician.id,
            member_id: memberId,
            guest_name: guestName,
            guest_phone: guestPhone,
            appointment_id: this.appointmentId ? Number(this.appointmentId) : null,
            style_id: this.styleId ? Number(this.styleId) : null,
            payment_method: this.paymentMethod,
            discount_cents: this.discountCents,
            coupon_id: this.selectedCoupon ? this.selectedCoupon.id : null,
            member_package_id: this.selectedPackage ? this.selectedPackage.id : null,
            package_consume_times: this.selectedPackage ? this.packageConsumeTimes : 0,
            package_service_item_id: this.selectedPackage
              ? (this.packageProducts[(this.selectedPackage || {}).product_id] || {}).service_item_id || this.packageServiceItemIdGuess()
              : null,
            note: this.note,
            items
          }
        });
        uni.showToast({ title: "开单成功", icon: "success" });
        setTimeout(() => uni.redirectTo({ url: `/pages/orders/detail?id=${order.id}` }), 500);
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
.input { margin-top: 12rpx; height: 88rpx; padding: 0 26rpx; border-radius: 16rpx; background: #f6f6fb; }
.textarea { margin-top: 12rpx; padding: 18rpx 22rpx; border-radius: 16rpx; background: #f6f6fb; min-height: 160rpx; }
.btn { margin-top: 30rpx; height: 92rpx; line-height: 92rpx; font-weight: 900; }
.seg { margin-top: 12rpx; display: flex; gap: 12rpx; }
.seg-item { flex: 1; height: 76rpx; border-radius: 16rpx; background: #f6f6fb; display: flex; align-items: center; justify-content: center; font-weight: 900; color: rgba(31,31,46,.7); }
.seg-item.on { background: linear-gradient(135deg, rgba(255,77,141,.22), rgba(138,108,255,.22)); color: #2a2a3c; }
.searchRow { margin-top: 12rpx; display: flex; gap: 12rpx; align-items: center; }
.btnSm { height: 84rpx; line-height: 84rpx; padding: 0 24rpx; font-weight: 900; }
.picker { margin-top: 12rpx; }
.card2 { background: #fff; border-radius: 20rpx; padding: 10rpx 12rpx; box-shadow: 0 12rpx 36rpx rgba(31,31,46,.06); }
.opt { padding: 18rpx 12rpx; border-radius: 16rpx; }
.opt:active { background: #f6f6fb; }
.picked { margin-top: 10rpx; color: rgba(31,31,46,.75); font-weight: 800; font-size: 24rpx; }
.pick { margin-top: 12rpx; height: 88rpx; padding: 0 26rpx; border-radius: 16rpx; background: #f6f6fb; display: flex; align-items: center; font-weight: 900; }
.items { margin-top: 12rpx; }
.it { display: flex; align-items: center; gap: 14rpx; padding: 16rpx 10rpx; border-radius: 16rpx; }
.it:active { background: #f6f6fb; }
.chk { width: 34rpx; height: 34rpx; border-radius: 10rpx; background: #f0f0f7; border: 2rpx solid rgba(31,31,46,.15); }
.chk.on { background: linear-gradient(135deg, rgba(255,77,141,.9), rgba(138,108,255,.9)); border-color: transparent; }
.itName { flex: 1; font-weight: 900; }
.itMeta { font-size: 22rpx; color: rgba(31,31,46,.6); font-weight: 800; }
.sum { margin-top: 14rpx; }
.assets { margin-top: 14rpx; }
.arow { display: flex; align-items: center; padding: 12rpx 10rpx; gap: 12rpx; }
.arow.sub { padding-top: 0; color: rgba(31,31,46,.75); }
.ak { width: 160rpx; color: rgba(31,31,46,.6); font-weight: 900; }
.av { flex: 1; text-align: right; font-weight: 900; }
.miniInput { width: 120rpx; height: 60rpx; background: #f6f6fb; border-radius: 12rpx; padding: 0 14rpx; text-align: center; font-weight: 900; }
.pickRow { display: flex; align-items: center; justify-content: space-between; padding: 18rpx 18rpx; }
.pickText { font-weight: 900; color: rgba(31,31,46,.85); }
.pickGo { font-weight: 900; color: #8a6cff; }
.srow { display: flex; align-items: center; padding: 12rpx 10rpx; }
.sk { width: 200rpx; color: rgba(31,31,46,.6); font-weight: 800; }
.sv { flex: 1; text-align: right; font-weight: 900; }
.sv.strong { color: #8a6cff; font-size: 30rpx; }
.sinput { flex: 1; text-align: right; height: 60rpx; }
</style>
