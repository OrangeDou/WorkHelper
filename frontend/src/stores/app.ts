import { defineStore } from 'pinia'
import { ref } from 'vue'

export const useAppStore = defineStore('app', () => {
  const isSidebarCollapsed = ref(false)
  const currentRoute = ref('')

  const toggleSidebar = () => {
    isSidebarCollapsed.value = !isSidebarCollapsed.value
  }

  const setCurrentRoute = (route: string) => {
    currentRoute.value = route
  }

  return {
    isSidebarCollapsed,
    currentRoute,
    toggleSidebar,
    setCurrentRoute,
  }
})
