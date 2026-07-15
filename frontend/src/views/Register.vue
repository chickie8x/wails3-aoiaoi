<template>
  <div class="register-page">
    <n-card class="register-card" :bordered="false">
      <div class="header">
        <h2>Create Account</h2>
        <p>Register a new user into the system</p>
      </div>

      <n-form
        ref="formRef"
        :model="form"
        :rules="rules"
        label-placement="top"
      >
        <n-form-item label="Username" path="username">
          <n-input v-model:value="form.username" placeholder="Enter username" />
        </n-form-item>

        <n-form-item label="Password" path="password">
          <n-input
            v-model:value="form.password"
            type="password"
            show-password-on="click"
            placeholder="Enter password"
          />
        </n-form-item>

        <n-form-item label="Confirm Password" path="confirmPassword">
          <n-input
            v-model:value="form.confirmPassword"
            type="password"
            show-password-on="click"
            placeholder="Confirm password"
          />
        </n-form-item>

        <n-form-item label="Role" path="role">
          <n-select
            v-model:value="form.role"
            :options="roleOptions"
            placeholder="Select role"
          />
        </n-form-item>

        <n-button
          type="primary"
          block
          :loading="loading"
          @click="handleSubmit"
        >
          Register
        </n-button>
      </n-form>

      <div class="footer">
        <span>Already have an account?</span>
        <n-button text type="primary" @click="goLogin">
          Login
        </n-button>
      </div>
    </n-card>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useMessage } from 'naive-ui'
import { useRouter } from 'vue-router'
import { NCard, NButton, NInput, NSelect, NFormItem, NForm, NMessageProvider, useNotification } from 'naive-ui'
import { CreateUser } from '../../bindings/aoi/services/authservice'

const message = useMessage()
const notification = useNotification()
const router = useRouter()

const formRef = ref(null)
const loading = ref(false)

const form = ref({
  username: '',
  password: '',
  confirmPassword: '',
  role: null
})

const roleOptions = [
  { label: 'Admin', value: 'admin' },
  { label: 'User', value: 'user' }
]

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
  },
  confirmPassword: {
    required: true,
    trigger: ['blur'],
    validator: (rule, value) => {
      if (!value) return new Error('Confirm password is required')
      if (value !== form.value.password) {
        return new Error('Passwords do not match')
      }
      return true
    }
  },
  role: {
    required: true,
    message: 'Role is required',
    trigger: ['change']
  }
}

const handleSubmit = (e) => {
  e?.preventDefault()
  
  formRef.value?.validate(async (errors) => {
    if (errors) {
      message.error('Please fix validation errors')
      return
    }

    try {
      loading.value = true

      // Wails call
      CreateUser(form.value.username, form.value.password, form.value.role).then((res) => {
        notification.success({
          title: 'Success',
          content: 'User created successfully',
          duration: 3000
        })
      }).catch((err) => {
        notification.error({
          title: 'Error',
          content: err?.message || 'Register failed',
          duration: 3000
        })
      })

    } catch (err) {
      notification.error({
        title: 'Error',
        content: err?.message || 'Register failed',
        duration: 3000
      })
    } finally {
      loading.value = false
    }
  })
}

const goLogin = () => {
  router.push('/login')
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