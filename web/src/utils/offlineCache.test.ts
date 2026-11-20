import { beforeEach, describe, it } from 'node:test';
import assert from 'node:assert/strict';
import type { Note } from '../api/client';
import {
  adoptLegacyOfflineData,
  clearComposerDraft,
  discardLegacyOfflineData,
  enqueueOutboxDraft,
  getComposerDraftKey,
  getLegacyComposerDraftKey,
  getLegacyOfflineCacheKey,
  getLegacyOfflineMigrationInfo,
  getLegacyOutboxKey,
  getOfflineCacheKey,
  getOutboxKey,
  loadComposerDraft,
  loadOfflineCache,
  loadOutboxDrafts,
  normalizeServerUrl,
  patchNoteInOfflineCache,
  registerDefaultServerUrlResolver,
  removeNoteFromOfflineCache,
  removeOutboxDraftById,
  saveComposerDraft,
  saveOutboxDrafts,
  updateOfflineCache,
} from './offlineCache';

class MockStorage implements Storage {
  private map = new Map<string, string>();
  failSet = false;
  failRemove = false;
  failAfterWrites: number | null = null;

  get length(): number {
    return this.map.size;
  }

  clear(): void {
    this.map.clear();
  }

  getItem(key: string): string | null {
    return this.map.has(key) ? this.map.get(key)! : null;
  }

  key(index: number): string | null {
    return Array.from(this.map.keys())[index] ?? null;
  }

  removeItem(key: string): void {
    if (this.failRemove) {
      throw new Error('Storage remove failed');
    }
    this.map.delete(key);
  }

  setItem(key: string, value: string): void {
    if (this.failSet) {
      throw new Error('QuotaExceededError');
    }
    if (this.failAfterWrites !== null) {
      if (this.failAfterWrites <= 0) {
        throw new Error('QuotaExceededError');
      }
      this.failAfterWrites--;
    }
    this.map.set(key, String(value));
  }

  keys(): string[] {
    return Array.from(this.map.keys());
  }
}

function makeNote(id: string, overrides: Partial<Note> = {}): Note {
  return {
    id,
    created_at: '2026-11-20T01:00:00Z',
    updated_at: '2026-11-20T01:00:00Z',
    raw_content: `raw ${id}`,
    processing_status: 'ready',
    tags: ['work'],
    reminders: [],
    polished_content: `polished ${id}`,
    ...overrides,
  };
}

let mockStorage: MockStorage;

describe('offlineCache', () => {
  beforeEach(() => {
    mockStorage = new MockStorage();
    (globalThis as unknown as { localStorage: Storage }).localStorage = mockStorage;
    registerDefaultServerUrlResolver(() => 'https://alpha.chronolog.test/api/v1');
  });

  it('P1 #1: returns null/false and keeps existing state when localStorage writes fail', () => {
    const okDraft = enqueueOutboxDraft('user@example.com', { rawContent: 'first draft' });
    assert.ok(okDraft);

    mockStorage.failSet = true;
    const failedDraft = enqueueOutboxDraft('user@example.com', {
      rawContent: 'second draft',
      mood: 'happy',
    });
    assert.equal(failedDraft, null);

    const storedDrafts = loadOutboxDrafts('user@example.com');
    assert.equal(storedDrafts.length, 1);
    assert.equal(storedDrafts[0].rawContent, 'first draft');

    const composerSaved = saveComposerDraft('user@example.com', {
      rawContent: 'unsaved text',
      mood: 'calm',
      isCapsule: false,
      capsulePreset: 7,
      customUnlockInput: '',
      unlockAt: '',
      updatedAt: '2026-11-20T01:00:00Z',
    });
    assert.equal(composerSaved, false);

    const cacheUpdated = updateOfflineCache('user@example.com', {
      notes: [makeNote('n1')],
      notesTotal: 1,
    });
    assert.equal(cacheUpdated, null);

    mockStorage.failSet = false;
    mockStorage.failRemove = true;
    // Removing the only outbox item triggers localStorage.removeItem; failure must return unchanged drafts
    const afterFailedRemove = removeOutboxDraftById('user@example.com', okDraft.localId);
    assert.equal(afterFailedRemove.length, 1);
    assert.equal(afterFailedRemove[0].localId, okDraft.localId);

    assert.equal(clearComposerDraft('user@example.com'), false);
    assert.equal(saveOutboxDrafts('user@example.com', []), false);
  });

  it('P1 #3: isolates cache, outbox, and composer draft by normalized server URL + email', () => {
    const serverA = 'HTTPS://Alpha.ChronoLog.Test:443/api/v1/';
    const serverANorm = normalizeServerUrl(serverA);
    const serverB = 'https://beta.chronolog.test/api/v1';

    assert.equal(serverANorm, 'https://alpha.chronolog.test/api/v1');
    assert.notEqual(
      getOfflineCacheKey('User@Example.com', serverA),
      getOfflineCacheKey('user@example.com', serverB)
    );
    assert.equal(
      getOutboxKey('USER@example.com', serverA),
      getOutboxKey('user@example.com', 'https://alpha.chronolog.test/api/v1')
    );
    assert.notEqual(
      getComposerDraftKey('user@example.com', serverA),
      getComposerDraftKey('user@example.com', serverB)
    );

    enqueueOutboxDraft('user@example.com', { rawContent: 'alpha note' }, serverA);
    enqueueOutboxDraft('user@example.com', { rawContent: 'beta note' }, serverB);
    updateOfflineCache('user@example.com', { notes: [makeNote('a1')], notesTotal: 1 }, serverA);
    updateOfflineCache('user@example.com', { notes: [makeNote('b1')], notesTotal: 1 }, serverB);
    saveComposerDraft(
      'user@example.com',
      {
        rawContent: 'alpha composer',
        mood: '',
        isCapsule: false,
        capsulePreset: 7,
        customUnlockInput: '',
        unlockAt: '',
        updatedAt: '2026-11-20T01:00:00Z',
      },
      serverA
    );

    assert.deepEqual(
      loadOutboxDrafts('user@example.com', serverA).map((d) => d.rawContent),
      ['alpha note']
    );
    assert.deepEqual(
      loadOutboxDrafts('user@example.com', serverB).map((d) => d.rawContent),
      ['beta note']
    );
    assert.equal(loadOfflineCache('user@example.com', serverA)?.notes?.[0].id, 'a1');
    assert.equal(loadOfflineCache('user@example.com', serverB)?.notes?.[0].id, 'b1');
    assert.equal(loadComposerDraft('user@example.com', serverA)?.rawContent, 'alpha composer');
    assert.equal(loadComposerDraft('user@example.com', serverB), null);
  });

  it('P1 #3: detects, atomically adopts, rolls back on failure, and discards legacy data', () => {
    const email = 'legacy@example.com';
    const targetServer = 'https://beta.chronolog.test/api/v1';

    mockStorage.setItem(
      getLegacyOutboxKey(email),
      JSON.stringify([
        {
          localId: 'legacy_1',
          rawContent: 'legacy outbox text',
          createdAt: '2026-11-19T22:00:00Z',
        },
      ])
    );
    mockStorage.setItem(
      getLegacyOfflineCacheKey(email),
      JSON.stringify({
        cachedAt: '2026-11-19T22:00:00Z',
        notes: [makeNote('leg_note_1')],
        notesTotal: 1,
      })
    );
    mockStorage.setItem(
      getLegacyComposerDraftKey(email),
      JSON.stringify({
        rawContent: 'legacy composer text',
        mood: 'focused',
        isCapsule: false,
        capsulePreset: 7,
        customUnlockInput: '',
        unlockAt: '',
        updatedAt: '2026-11-19T22:00:00Z',
      })
    );

    // Must not auto-leak into scoped v2 outbox/cache before explicit user adoption
    assert.equal(loadOutboxDrafts(email, targetServer).length, 0);
    assert.equal(loadOfflineCache(email, targetServer), null);

    const info = getLegacyOfflineMigrationInfo(email);
    assert.equal(info.hasAny, true);
    assert.equal(info.outboxCount, 1);
    assert.equal(info.hasCache, true);
    assert.equal(info.hasComposerDraft, true);

    // Simulate quota failure after 1 write (outbox succeeds, composer draft fails) -> atomic rollback
    mockStorage.failAfterWrites = 1;
    const failedAdopt = adoptLegacyOfflineData(email, targetServer);
    assert.equal(failedAdopt.ok, false);
    mockStorage.failAfterWrites = null;
    assert.equal(loadOutboxDrafts(email, targetServer).length, 0);
    assert.equal(getLegacyOfflineMigrationInfo(email).hasAny, true);

    // Now succeed atomically
    const adopted = adoptLegacyOfflineData(email, targetServer);
    assert.equal(adopted.ok, true);
    assert.equal(adopted.adoptedOutboxCount, 1);
    assert.equal(adopted.adoptedCache, true);
    assert.equal(adopted.adoptedComposerDraft, true);

    assert.equal(getLegacyOfflineMigrationInfo(email).hasAny, false);
    assert.equal(loadOutboxDrafts(email, targetServer)[0].localId, 'legacy_1');
    assert.equal(loadOfflineCache(email, targetServer)?.notes?.[0].id, 'leg_note_1');
    assert.equal(loadComposerDraft(email, targetServer)?.rawContent, 'legacy composer text');

    // Discard test
    mockStorage.setItem(
      getLegacyOutboxKey(email),
      JSON.stringify([
        {
          localId: 'legacy_2',
          rawContent: 'discard me',
          createdAt: '2026-11-19T23:00:00Z',
        },
      ])
    );
    assert.equal(getLegacyOfflineMigrationInfo(email).hasAny, true);
    assert.equal(discardLegacyOfflineData(email), true);
    assert.equal(getLegacyOfflineMigrationInfo(email).hasAny, false);
    // Scoped v2 data remains intact
    assert.equal(loadOutboxDrafts(email, targetServer)[0].localId, 'legacy_1');
  });

  it('P2 #2: patches and removes notes in offline cache safely', () => {
    const email = 'cache@example.com';
    const server = 'https://alpha.chronolog.test/api/v1';

    assert.equal(patchNoteInOfflineCache(email, makeNote('missing'), server), false);
    assert.equal(removeNoteFromOfflineCache(email, 'missing', server), false);

    updateOfflineCache(
      email,
      {
        notes: [makeNote('n1'), makeNote('n2')],
        notesTotal: 5,
      },
      server
    );

    assert.equal(
      patchNoteInOfflineCache(
        email,
        makeNote('n1', { polished_content: 'edited n1', tags: ['updated'] }),
        server
      ),
      true
    );
    let snap = loadOfflineCache(email, server);
    assert.equal(snap?.notes?.[0].polished_content, 'edited n1');
    assert.deepEqual(snap?.notes?.[0].tags, ['updated']);
    assert.equal(snap?.notesTotal, 5);

    // Non-matching note ID leaves cache untouched
    assert.equal(patchNoteInOfflineCache(email, makeNote('n999'), server), false);
    assert.equal(removeNoteFromOfflineCache(email, 'n999', server), false);

    assert.equal(removeNoteFromOfflineCache(email, 'n1', server), true);
    snap = loadOfflineCache(email, server);
    assert.deepEqual(
      snap?.notes?.map((n) => n.id),
      ['n2']
    );
    assert.equal(snap?.notesTotal, 4);

    // Silent protection when storage fails
    mockStorage.failSet = true;
    assert.equal(patchNoteInOfflineCache(email, makeNote('n2', { raw_content: 'x' }), server), false);
    assert.equal(removeNoteFromOfflineCache(email, 'n2', server), false);
  });
});
