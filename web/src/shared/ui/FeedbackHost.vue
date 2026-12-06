<script setup lang="ts">
import { CheckCircle2, CircleAlert, Info, LoaderCircle, X } from '@lucide/vue'
import { feedbackMessages, dismissFeedback, activeConfirmation, answerConfirmation } from './feedback'
import UiModal from './UiModal.vue'
</script>

<template>
  <Teleport to="body">
    <div class="feedback-stack" aria-label="操作反馈" aria-live="polite" aria-relevant="additions text">
      <TransitionGroup name="toast">
        <article v-for="item in feedbackMessages" :key="item.id" class="feedback-toast" :class="`feedback-${item.tone}`" :role="item.tone === 'error' ? 'alert' : 'status'">
          <LoaderCircle v-if="item.tone === 'pending'" :size="19" class="spin" aria-hidden="true" />
          <CheckCircle2 v-else-if="item.tone === 'success'" :size="19" aria-hidden="true" />
          <CircleAlert v-else-if="item.tone === 'error'" :size="19" aria-hidden="true" />
          <Info v-else :size="19" aria-hidden="true" />
          <div><b>{{ item.title }}</b><p v-if="item.detail">{{ item.detail }}</p></div>
          <button v-if="item.tone !== 'pending'" class="icon-button" aria-label="关闭提示" @click="dismissFeedback(item.id)"><X :size="15" /></button>
        </article>
      </TransitionGroup>
    </div>
  </Teleport>
  <UiModal :open="!!activeConfirmation" :title="activeConfirmation?.title ?? '确认操作'" :description="activeConfirmation?.detail" @close="answerConfirmation(false)">
    <div class="modal-actions"><button class="button button-secondary" data-initial-focus @click="answerConfirmation(false)">取消</button><button class="button button-danger" @click="answerConfirmation(true)">{{ activeConfirmation?.confirmLabel }}</button></div>
  </UiModal>
</template>
