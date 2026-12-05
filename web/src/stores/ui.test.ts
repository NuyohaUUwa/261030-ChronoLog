import { afterEach, beforeEach, describe, it } from 'node:test';
import assert from 'node:assert/strict';
import { createPinia, setActivePinia } from 'pinia';
import { useUiStore } from './ui';

describe('uiStore (toasts, confirm dialog & state reset)', () => {
  beforeEach(() => {
    setActivePinia(createPinia());
    useUiStore().resetState();
  });

  afterEach(() => {
    useUiStore().resetState();
  });

  it('pushToast enforces FIFO cap at 4, sets action duration defaults, and supports dismiss/clear/Undo', async () => {
    const uiStore = useUiStore();

    let undoCalled = 0;
    const t1 = uiStore.pushToast({ message: 'toast 1', durationMs: 0 });
    const t2 = uiStore.pushToast({
      type: 'success',
      message: '已删除草稿',
      actionLabel: '撤销',
      onAction: async () => {
        undoCalled++;
      },
    });
    assert.equal(uiStore.toasts[0].type, 'info');
    assert.equal(uiStore.toasts[0].durationMs, 0);
    assert.equal(uiStore.toasts[1].durationMs, 6000);
    assert.equal(uiStore.toasts[1].actionLabel, '撤销');
    await uiStore.toasts[1].onAction?.();
    assert.equal(undoCalled, 1);

    const t3 = uiStore.pushToast({ type: 'warning', message: 'toast 3', durationMs: 0 });
    const t4 = uiStore.pushToast({ type: 'error', message: 'toast 4', durationMs: 0 });
    assert.equal(uiStore.toasts.length, 4);

    // 5th and 6th toasts evict oldest (FIFO cap = 4)
    const t5 = uiStore.pushToast({ message: 'toast 5', durationMs: 0 });
    const t6 = uiStore.pushToast({ message: 'toast 6', durationMs: 0 });
    assert.equal(uiStore.toasts.length, 4);
    assert.deepEqual(
      uiStore.toasts.map((t) => t.id),
      [t3, t4, t5, t6]
    );
    assert.equal(uiStore.toasts.some((t) => t.id === t1 || t.id === t2), false);

    uiStore.dismissToast(t4);
    uiStore.dismissToast('non-existent-id');
    assert.deepEqual(
      uiStore.toasts.map((t) => t.id),
      [t3, t5, t6]
    );

    // Auto-dismiss timer removes expired toast cleanly
    const autoId = uiStore.pushToast({ message: 'auto expire', durationMs: 25 });
    assert.equal(uiStore.toasts.some((t) => t.id === autoId), true);
    await new Promise((r) => setTimeout(r, 60));
    assert.equal(uiStore.toasts.some((t) => t.id === autoId), false);

    uiStore.clearToasts();
    assert.equal(uiStore.toasts.length, 0);
  });

  it('openConfirm/resolveConfirm locks busy during async onConfirm, prevents double submit/cancel, and surfaces error for retry', async () => {
    const uiStore = useUiStore();

    let calls = 0;
    let releaseConfirm!: () => void;
    let shouldFail = true;

    const confirmPromise = uiStore.openConfirm({
      title: '确认删除笔记',
      message: '删除后不可恢复',
      confirmLabel: '确认删除',
      cancelLabel: '保留',
      variant: 'danger',
      onConfirm: async () => {
        calls++;
        await new Promise<void>((resolve) => {
          releaseConfirm = resolve;
        });
        if (shouldFail) {
          throw { response: { data: { error: '服务端删除失败，请重试' } } };
        }
      },
    });

    assert.equal(uiStore.confirmState?.title, '确认删除笔记');
    assert.equal(uiStore.confirmState?.confirmLabel, '确认删除');
    assert.equal(uiStore.confirmState?.cancelLabel, '保留');
    assert.equal(uiStore.confirmState?.variant, 'danger');
    assert.equal(uiStore.confirmState?.busy, false);

    // First confirm enters busy state
    const firstResolvePromise = uiStore.resolveConfirm(true);
    assert.equal(uiStore.confirmState?.busy, true);

    // Duplicate confirm & Esc cancel while busy must be ignored
    await uiStore.resolveConfirm(true);
    await uiStore.resolveConfirm(false);
    assert.equal(calls, 1);
    assert.ok(uiStore.confirmState !== null);

    // Reject first attempt -> dialog stays open, busy resets, errorMessage populated
    releaseConfirm();
    await firstResolvePromise;
    assert.ok(uiStore.confirmState !== null);
    assert.equal(uiStore.confirmState?.busy, false);
    assert.equal(uiStore.confirmState?.errorMessage, '服务端删除失败，请重试');

    // Retry succeeds -> dialog closes and original promise resolves true
    shouldFail = false;
    const secondResolvePromise = uiStore.resolveConfirm(true);
    assert.equal(uiStore.confirmState?.busy, true);
    assert.equal(uiStore.confirmState?.errorMessage, '');
    releaseConfirm();
    await secondResolvePromise;

    assert.equal(calls, 2);
    assert.equal(uiStore.confirmState === null, true);
    assert.equal(await confirmPromise, true);
  });

  it('openConfirm handles cancel, non-onConfirm double-resolve guard, and supersedes previous pending confirm', async () => {
    const uiStore = useUiStore();

    // Cancel path (Esc / backdrop)
    let onConfirmInvoked = 0;
    const pCancel = uiStore.openConfirm({
      title: '退出登录',
      message: '确认退出？',
      onConfirm: () => {
        onConfirmInvoked++;
      },
    });
    await uiStore.resolveConfirm(false);
    assert.equal(await pCancel, false);
    assert.equal(onConfirmInvoked, 0);
    assert.equal(uiStore.confirmState === null, true);

    // Non-onConfirm path + double-resolve guard
    const pPlain = uiStore.openConfirm({
      title: '普通确认',
      message: '继续吗？',
    });
    assert.equal(uiStore.confirmState?.confirmLabel, '确认继续');
    assert.equal(uiStore.confirmState?.cancelLabel, '取消');
    await uiStore.resolveConfirm(true);
    await uiStore.resolveConfirm(true);
    await uiStore.resolveConfirm(false);
    assert.equal(await pPlain, true);
    assert.equal(uiStore.confirmState === null, true);

    // Opening a new confirm supersedes pending one cleanly (resolving old to false)
    const pOld = uiStore.openConfirm({ title: '旧弹窗', message: 'old' });
    const pNew = uiStore.openConfirm({ title: '新弹窗', message: 'new' });
    assert.equal(await pOld, false);
    assert.equal(uiStore.confirmState?.title, '新弹窗');
    await uiStore.resolveConfirm(true);
    assert.equal(await pNew, true);
  });

  it('resetState clears toasts, resolves pending confirmState to false, and resets UI flags', async () => {
    const uiStore = useUiStore();

    uiStore.insertCaptureDraft('draft text');
    uiStore.triggerHighlightNote('note-42');
    uiStore.setQuickCaptureFocused(true);
    uiStore.setEditableFocused(true);
    uiStore.requestFocusQuickCapture();
    assert.equal(uiStore.isInputFocused, true);

    uiStore.pushToast({ message: 'keep me?', durationMs: 5000 });
    const pendingConfirm = uiStore.openConfirm({
      title: '待重置弹窗',
      message: 'account switched',
    });

    uiStore.resetState();

    assert.equal(uiStore.toasts.length, 0);
    assert.equal(uiStore.confirmState === null, true);
    assert.equal(await pendingConfirm, false);
    assert.equal(uiStore.captureDraft, '');
    assert.equal(uiStore.highlightNoteId, '');
    assert.equal(uiStore.isInputFocused, false);
    assert.equal(uiStore.pendingFocusCapture, false);
  });
});
