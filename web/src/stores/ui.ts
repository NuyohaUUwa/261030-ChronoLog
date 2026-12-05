import { defineStore } from 'pinia';

export const useUiStore = defineStore('ui', {
  state: () => ({
    captureDraft: '',
    captureDraftNonce: 0,
    highlightNoteId: '',
    highlightNonce: 0,
    isQuickCaptureFocused: false,
    isEditableFocused: false,
    focusCaptureNonce: 0,
    pendingFocusCapture: false,
    composerDraftReloadNonce: 0,
  }),
  getters: {
    isInputFocused: (state) => state.isQuickCaptureFocused || state.isEditableFocused,
  },
  actions: {
    insertCaptureDraft(text: string) {
      this.captureDraft = text;
      this.captureDraftNonce++;
    },
    triggerHighlightNote(noteId: string) {
      this.highlightNoteId = noteId;
      this.highlightNonce++;
    },
    clearHighlightNote() {
      this.highlightNoteId = '';
    },
    setQuickCaptureFocused(focused: boolean) {
      this.isQuickCaptureFocused = focused;
    },
    setEditableFocused(focused: boolean) {
      this.isEditableFocused = focused;
    },
    requestFocusQuickCapture() {
      this.pendingFocusCapture = true;
      this.focusCaptureNonce++;
    },
    consumePendingFocusCapture(): boolean {
      const pending = this.pendingFocusCapture;
      this.pendingFocusCapture = false;
      return pending;
    },
    requestComposerDraftReload() {
      this.composerDraftReloadNonce++;
    },
    resetState() {
      this.captureDraft = '';
      this.captureDraftNonce = 0;
      this.highlightNoteId = '';
      this.highlightNonce = 0;
      this.isQuickCaptureFocused = false;
      this.isEditableFocused = false;
      this.focusCaptureNonce = 0;
      this.pendingFocusCapture = false;
      this.composerDraftReloadNonce = 0;
    },
  },
});
