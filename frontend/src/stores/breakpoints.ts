import { defineStore } from 'pinia'

export interface BreakpointModel {
  fileid: string,
  line: int,
}

export const useBreakpointsStore = defineStore('breakpoints', {
  state: () => ({
    breakpoints: {} as Record<string, BreakpointModel>,
  }),

  getters: {},
  actions: {}
})
