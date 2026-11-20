import { defineStore } from 'pinia';
import { Note } from '../api/client';

export interface FocusTargetContext {
  noteId: string;
  reminderId: string;
  title: string;
}

export const useUiStore = defineStore('ui', {
  state: () => ({
    showSerendipity: false,
    showInsights: false,
    showFocusPod: false,
    focusTarget: null as FocusTargetContext | null,
    shareCardNote: null as Note | null,
    captureDraft: '',
    captureDraftNonce: 0,
    highlightNoteId: '',
    highlightNonce: 0,
    isQuickCaptureFocused: false,
    focusCaptureNonce: 0,
    pendingFocusCapture: false,
    composerDraftReloadNonce: 0,
  }),
  actions: {
    openSerendipity() {
      this.showSerendipity = true;
    },
    closeSerendipity() {
      this.showSerendipity = false;
    },
    openInsights() {
      this.showInsights = true;
    },
    closeInsights() {
      this.showInsights = false;
    },
    openFocusPod(target?: FocusTargetContext | null) {
      this.focusTarget = target || null;
      this.showFocusPod = true;
    },
    closeFocusPod() {
      this.showFocusPod = false;
    },
    openShareCard(note: Note) {
      this.shareCardNote = note;
    },
    closeShareCard() {
      this.shareCardNote = null;
    },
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
      this.showSerendipity = false;
      this.showInsights = false;
      this.showFocusPod = false;
      this.focusTarget = null;
      this.shareCardNote = null;
      this.captureDraft = '';
      this.captureDraftNonce = 0;
      this.highlightNoteId = '';
      this.highlightNonce = 0;
      this.isQuickCaptureFocused = false;
      this.focusCaptureNonce = 0;
      this.pendingFocusCapture = false;
      this.composerDraftReloadNonce = 0;
    },
  },
});
