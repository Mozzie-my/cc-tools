import { defineStore } from 'pinia'

export const useAppStore = defineStore('app', {
  state: () => ({
    version: '1.0.0',
    theme: 'dark' as 'dark' | 'light',
    currentPage: 'cardkey',
  }),
  actions: {
    setCurrentPage(page: string) {
      this.currentPage = page
    },
    toggleTheme() {
      this.theme = this.theme === 'dark' ? 'light' : 'dark'
    },
  },
})
