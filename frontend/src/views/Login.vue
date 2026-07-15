<template>
  <div class="register-page">
    <n-card class="register-card" :bordered="false">
      <div class="header">
        <h2>Login</h2>
        <p>Login to the system to start using functionality</p>
      </div>

      <n-form
        ref="formRef"
        :model="form"
        :rules="rules"
        label-placement="top"
        @submit.prevent="handleSubmit"
      >
        <n-form-item label="Username" path="username">
          <n-input v-model:value="form.username" placeholder="Enter username" autofocus/>
        </n-form-item>

        <n-form-item label="Password" path="password">
          <n-input
            v-model:value="form.password"
            type="password"
            show-password-on="click"
            placeholder="Enter password"
          />
        </n-form-item>

        <n-button
          type="primary"
          attr-type="submit"
          block
          :loading="loading"
          loading-text="Logging in..."
          @click="handleSubmit"
        >
          Login
        </n-button>
      </n-form>
    </n-card>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useMessage } from 'naive-ui'
import { useRouter } from 'vue-router'
import { NCard, NButton, NInput, NSelect, NFormItem, NForm, NMessageProvider, useNotification } from 'naive-ui'
import { Login } from '../../bindings/aoi/services/authservice'
import { authState } from '../state/index.js'

const message = useMessage()
const notification = useNotification()
const router = useRouter()

const formRef = ref(null)
const loading = ref(false)

const form = ref({
  username: '',
  password: ''
})

const rules = {
  username: {
    required: true,
    message: 'Username is required',
    trigger: ['input', 'blur']
  },
  password: {
    required: true,
    message: 'Password is required',
    trigger: ['input', 'blur']
  }
}

const handleSubmit = async (e) => {
  e?.preventDefault()
  
  formRef.value?.validate(async (errors) => {
    if (errors) {
      message.error('Please fix validation errors')
      return
    }

    try {
      loading.value = true

      // Wails call
      const result = await Login(form.value.username, form.value.password)
      notification.success({
        title: 'Success',
        content: 'Logged in successfully',
        duration: 3000
      })

      // Check if user is authenticated
      authState.user = result
      router.push('/')
    } catch (err) {
      notification.error({
        title: 'Error',
        content: err?.message || 'Login failed',
        duration: 3000
      })
    } finally {
      loading.value = false
    }
  })
}
</script>

<style scoped>
.register-page {
  height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #0f172a; /* dark slate */
}

.register-card {
  width: 420px;
  border-radius: 12px;
  padding: 8px;
}

.header {
  text-align: center;
  margin-bottom: 20px;
}

.header h2 {
  margin: 0;
  font-size: 22px;
}

.header p {
  margin: 5px 0 0;
  font-size: 13px;
  opacity: 0.6;
}

.footer {
  margin-top: 16px;
  display: flex;
  justify-content: center;
  gap: 6px;
  font-size: 13px;
}
</style>