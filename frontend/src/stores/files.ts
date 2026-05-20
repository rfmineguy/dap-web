import {defineStore} from 'pinia'

export interface FileModel {
  id: string
  filename: string
  content: string
  dirty: boolean
}

export const useFilesStore = defineStore('files', {
  state: () => ({
    files: {} as Record<string, FileModel>,
    openTabs: [] as string[],
    activeFileId: null as string | nul
  }),

  getters: {
    activeFile(state) {
      if (!state.activeFileId) return null
      return state.files[state.activeFileId]
    }
  },

  actions: {
    openFile(file: FileModel) {
      this.files[file.id] = file
      if (!this.openTabs.includes(file.id)) {
        this.openTabs.push(file.id)
      }
      this.activeFileId = file.id
    },

    updateFile(id: string, patch: Partial<FileModel>) {
      if (!this.files[id]) return
      this.files[id] = {
        ...this.files[id],
        ...patch
      }
    },

    renameFile(id: string, filename: string) {
      this.updateFile(id, { filename })
    },

    setContent(id: string, content: string) {
      this.updateFile(id, { content, dirty: true })
    }
  }
})
