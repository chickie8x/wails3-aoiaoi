<template>
  <nav class="flex items-center justify-between px-8 bg-white border-b border-gray-100 shadow-sm h-12 sticky top-0 z-50">
    <!-- Brand/Logo Section -->
    <div class="flex items-center gap-3">
      <div class="w-8 h-8 rounded flex items-center justify-center">
        <img src="/logo.jpg" alt="Logo" class="w-6 h-6" />
      </div>
    </div>

    <!-- Navigation Menus -->
    <div class="flex items-center gap-8 h-full">
      <router-link 
        v-for="item in menuItems" 
        :key="item.label"
        :to="item.href"
        class="flex items-center gap-2 px-1 h-full border-b-2 transition-all duration-200 font-medium text-sm"
        :class="[
          currentPath === item.href 
            ? 'border-(--primary-color) text-(--primary-color) font-semibold' 
            : 'border-transparent text-gray-500 hover:text-gray-900 hover:border-gray-200'
        ]"
      >
        <component :is="item.icon" class="w-5 h-5" />
        {{ item.label }}
      </router-link>
    </div>

    <!-- Right Side Actions & Profile -->
    <div class="flex items-center gap-6">

      <!-- User Profile -->
      <div class="flex items-center gap-6 border-l border-gray-100 pl-6 cursor-pointer">
        <button class="hover:text-gray-900 transition-colors">
          <component :is="NotificationIcon" class="w-6 h-6 hover:text-(--primary-color)" />
        </button>
        <div class="text-right group flex items-center gap-1">
          <n-dropdown trigger="click" :options="[{ label: 'Logout', key: 'logout' }]" @select="handleLogout">
            <div class="flex items-center gap-2">
              <p class="text-sm text-gray-600 group-hover:text-(--primary-color) transition-colors">{{ authState.user?.username || 'User' }}</p>
              <component :is="ProfileIcon" class="w-6 h-6 opacity-80 transition-opacity" />
            </div>
          </n-dropdown>
        </div>
      </div>
    </div>
  </nav>
</template>

<script setup>
import { shallowRef, ref, computed } from 'vue'
import { 
  HomeOutline as DashboardIcon, 
  EyeOutline as WatcherIcon, 
  ColorWandOutline as GeneratorIcon, 
  SettingsOutline as SettingsIcon,
  PersonCircleOutline as ProfileIcon,
  NotificationsOutline as NotificationIcon
} from '@vicons/ionicons5'  
import {useRouter, useRoute} from 'vue-router'
import { authState } from '../../state'
import { NDropdown, useNotification } from 'naive-ui'
import { Logout } from '../../../bindings/aoi/services/authservice'

const router = useRouter()
const route = useRoute()
const notification = useNotification()

const menuItems = [
  { label: 'Dashboard', icon: DashboardIcon, href: '/' },
  { label: 'Watcher', icon: WatcherIcon, href: '/watcher' },
  { label: 'Generator', icon: GeneratorIcon, href: '/generator' },
  { label: 'Settings', icon: SettingsIcon, href: '/setting' },
]

const currentPath = computed(() => route.path)

const handleLogout = async () => {
  const res = await Logout()
  if (res?.success) {
    authState.user = null
    notification.success({
      title: 'Logout successful',
      duration: 2000
    })
    router.push('/login')
  }
  else {
    notification.error({
      title: 'Logout failed',
      content: res?.message || 'Unknown error',
      duration: 3000
    })
  }
}
</script>
