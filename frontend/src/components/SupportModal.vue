<template>
  <!-- 支持作者主弹窗：一屏展示与统一文案规范 -->
  <n-modal
    :show="support.show"
    preset="card"
    class="support-modal-card"
    :bordered="false"
    :auto-focus="false"
    @update:show="onMainShowChange"
  >
    <div class="support-panel">
      <button type="button" class="support-close" aria-label="关闭支持弹窗" @click="support.dismiss()">
        <CloseOutline />
      </button>
      <div class="support-heart" aria-hidden="true"><HeartOutline /></div>
      <h3 class="support-title">你觉得它值多少？</h3>
      <p class="support-desc">按你认可的价值支持，<strong>不支持也不影响使用，全凭自愿</strong>。</p>

      <button type="button" class="support-qr-btn" aria-label="点按放大微信赞赏码" @click="qrZoom = true">
        <img
          :src="donateQr"
          alt="微信赞赏码"
          width="200"
          height="273"
          decoding="async"
          class="support-qr"
        />
      </button>
      <span class="support-qr-caption">微信扫码赞赏</span>

      <p class="support-count-note">已支付可点「已支持」发送一次匿名计数（与支付记录无关）</p>
      <div class="support-actions">
        <button type="button" class="support-btn support-btn-quiet" :disabled="support.sending" @click="support.dismiss()">暂不支持</button>
        <button type="button" class="support-btn support-btn-primary" :disabled="support.sending" @click="openAmount">
          <HeartOutline v-if="!support.sending" />
          {{ support.sending ? '发送中…' : '已支持' }}
        </button>
      </div>
    </div>
  </n-modal>

  <!-- 金额输入弹窗：保留金额步骤，仅作匿名统计 -->
  <n-modal
    :show="amountDialog"
    preset="card"
    class="support-amount-card"
    :bordered="false"
    :auto-focus="false"
    @update:show="onAmountShowChange"
  >
    <div class="support-amount-panel">
      <h4>填写赞赏金额</h4>
      <p class="support-amount-hint">金额仅用于自愿统计，不做支付核验。</p>
      <div class="support-amount-presets">
        <button
          v-for="p in presets"
          :key="p"
          type="button"
          class="support-amount-pill"
          :class="{ active: amount === p }"
          @click="selectPreset(p)"
        >
          {{ p }} 元
        </button>
      </div>
      <div class="support-amount-custom">
        <span>或输入</span>
        <n-input-number
          v-model:value="customAmount"
          :min="0"
          :step="0.01"
          placeholder="金额（元）"
          size="small"
          class="support-amount-input"
          @update:value="onCustomInput"
        />
      </div>
      <p v-if="amount === 0" class="support-amount-zero">未填写将以 0 元上报</p>
      <div class="support-amount-actions">
        <button type="button" class="support-btn support-btn-quiet" :disabled="support.sending" @click="closeAmount">取消</button>
        <button type="button" class="support-btn support-btn-primary" :disabled="support.sending" @click="confirmAmount">
          {{ support.sending ? '发送中…' : '确定' }}
        </button>
      </div>
    </div>
  </n-modal>

  <!-- 收款码放大层：完整微信支付原图，可长按保存 -->
  <Teleport to="body">
    <div v-if="qrZoom" class="support-zoom" role="dialog" aria-modal="true" aria-label="微信赞赏码放大图" @click.self="qrZoom = false">
      <button type="button" class="support-zoom-close" aria-label="关闭放大收款码" @click="qrZoom = false">
        <CloseOutline />
      </button>
      <div class="support-zoom-inner">
        <img :src="donateQr" alt="微信赞赏码放大图" class="support-zoom-img" />
        <p>长按图片可保存或转发，再用微信扫一扫</p>
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { NModal, NInputNumber } from 'naive-ui'
import { CloseOutline, HeartOutline } from '@vicons/ionicons5'
import { useSupportStore } from '@/stores/support'
import { showSupportThanks } from '@/utils/support-thanks'
import donateQr from '@/assets/donate-wechat.png'

const support = useSupportStore()

const amountDialog = ref(false)
const qrZoom = ref(false)
const presets = [1, 5, 10, 50, 100, 200, 500]
const customAmount = ref<number | null>(null)
const amount = ref<number>(0)

// 主弹窗关闭（含关闭按钮 / 遮罩 / 支持成功 / 离开首页）时复位二级层。
watch(
  () => support.show,
  (visible) => {
    if (!visible) {
      resetAmount()
      qrZoom.value = false
    }
  },
)

function onMainShowChange(visible: boolean) {
  if (!visible) support.dismiss()
}

function onAmountShowChange(visible: boolean) {
  if (!visible) closeAmount()
}

function resetAmount() {
  amountDialog.value = false
  customAmount.value = null
  amount.value = 0
}

function openAmount() {
  support.markSupportedIntent()
  resetAmount()
  support.errorText = ''
  amountDialog.value = true
}

function selectPreset(p: number) {
  amount.value = p
  customAmount.value = null
}

function onCustomInput(v: number | null) {
  amount.value = Number(v) || 0
}

function closeAmount() {
  if (support.sending) return
  resetAmount()
}

function confirmAmount() {
  if (support.sending) return
  const paidAmount = amount.value || 0
  showSupportThanks(paidAmount)
  void support.confirmSupported(paidAmount)
}
</script>
