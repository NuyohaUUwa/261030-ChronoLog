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
    },
    clearHighlightNote() {
      this.highlightNoteId = '';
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
    },
  },
});
