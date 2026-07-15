<template>
  <div class="flex items-center justify-center min-h-screen bg-[#0f172a]">
    <n-card class="p-4 flex flex-col w-1/2! h-1/2! items-center justify-center gap-4" :bordered="false" size="large">
      <div class="flex flex-col items-center gap-2">
        <h2 class="text-2xl font-bold">Enter Passcode</h2>
        <p class="text-gray-400">Please enter your 8-digit passcode to continue</p>
      </div>

      <div class="w-full">
        <n-input-otp
        class="flex justify-between my-8"
        v-model:value="passcode"
        @finish="onFinish"
        @update:value="onUpdateValue"
        size="large"
        :length="8"
      />
      </div>

      <n-button
        type="primary"
        block
        :loading="loading"
        :disabled="passcode.length !== 8"
        @click="handleSubmit"
      >
        Verify Passcode
      </n-button>
    </n-card>
  </div>
</template>

<script setup>
import { ref, onMounted, nextTick } from 'vue'
import { useMessage } from 'naive-ui'
import { useRouter } from 'vue-router'
import { NCard, NButton, NInputOtp } from 'naive-ui'
import { VerifyPasscode } from '../../bindings/aoi/services/authservice'
import { appState } from '../state/index.js'

 
const message = useMessage()
const router = useRouter()

const loading = ref(false)
const passcode = ref([])
const onFinish = () => message.info("finish");
const onUpdateValue = (value2) => passcode.value = value2;
const handleSubmit = async () => {
  const result = await VerifyPasscode(passcode.value.join(''))
  console.log(result)
  if (result) {
    appState.isFirstRun = false
    router.replace('/initialize')
  }
  else {
    message.error('Invalid passcode')
    passcode.value = []
  }
};
</script>

