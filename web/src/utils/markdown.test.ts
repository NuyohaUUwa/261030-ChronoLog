import { afterEach, beforeEach, describe, it } from 'node:test';
import assert from 'node:assert/strict';
import DOMPurify from 'dompurify';
import {
  extractActionItemsFromMarkdown,
  renderSafeMarkdown,
  stripLeadingDuplicateTitle,
  stripMarkdownToPlainText,
} from './markdown';

interface MiniElement {
  tagName: string;
  attrs: Map<string, string>;
  children: MiniElement[];
  textContent: string;
  parentElement: MiniElement | null;
  ownerDocument: { createElement: (tag: string) => MiniElement };
  classList: { contains: (cls: string) => boolean };
  className: string;
  type: string;
  disabled: boolean;
  getAttribute: (name: string) => string | null;
  setAttribute: (name: string, value: string) => void;
  removeAttribute: (name: string) => void;
  remove: () => void;
  insertBefore: (newNode: MiniElement, refNode: MiniElement) => void;
  appendChild: (node: MiniElement) => void;
  querySelectorAll: (selector: string) => MiniElement[];
  innerHTML: string;
}

function createMiniElement(tagName: string, doc: { createElement: (tag: string) => MiniElement }): MiniElement {
  const attrs = new Map<string, string>();
  const children: MiniElement[] = [];

  const el: MiniElement = {
    tagName: tagName.toLowerCase(),
    attrs,
    children,
    textContent: '',
    parentElement: null,
    ownerDocument: doc,
    get className() {
      return attrs.get('class') || '';
    },
    set className(val: string) {
      attrs.set('class', val);
    },
    get type() {
      return attrs.get('type') || '';
    },
    set type(val: string) {
      attrs.set('type', val);
    },
    get disabled() {
      return attrs.has('disabled');
    },
    set disabled(val: boolean) {
      if (val) attrs.set('disabled', '');
      else attrs.delete('disabled');
    },
    classList: {
      contains(cls: string) {
        return (attrs.get('class') || '').split(/\s+/).filter(Boolean).includes(cls);
      },
    },
    getAttribute(name: string) {
      return attrs.has(name) ? attrs.get(name)! : null;
    },
    setAttribute(name: string, value: string) {
      attrs.set(name, String(value));
    },
    removeAttribute(name: string) {
      attrs.delete(name);
    },
    remove() {
      if (!el.parentElement) return;
      const idx = el.parentElement.children.indexOf(el);
      if (idx !== -1) el.parentElement.children.splice(idx, 1);
      el.parentElement = null;
    },
    insertBefore(newNode: MiniElement, refNode: MiniElement) {
      const idx = children.indexOf(refNode);
      newNode.parentElement = el;
      if (idx === -1) children.push(newNode);
      else children.splice(idx, 0, newNode);
    },
    appendChild(node: MiniElement) {
      if (node.parentElement) {
        const prevIdx = node.parentElement.children.indexOf(node);
        if (prevIdx !== -1) node.parentElement.children.splice(prevIdx, 1);
      }
      node.parentElement = el;
      children.push(node);
    },
    querySelectorAll(selector: string) {
      const target = selector.toLowerCase();
      const out: MiniElement[] = [];
      const walk = (node: MiniElement) => {
        for (const c of node.children) {
          if (c.tagName === target) out.push(c);
          walk(c);
        }
      };
      walk(el);
      return out;
    },
    get innerHTML() {
      return children.map(serializeElement).join('');
    },
  };
  return el;
}

function serializeElement(el: MiniElement): string {
  const attrParts: string[] = [];
  for (const [k, v] of el.attrs.entries()) {
    attrParts.push(v === '' ? k : `${k}="${v}"`);
  }
  const attrStr = attrParts.length ? ` ${attrParts.join(' ')}` : '';
  if (el.tagName === 'img' || el.tagName === 'input' || el.tagName === 'hr' || el.tagName === 'br') {
    return `<${el.tagName}${attrStr}>`;
  }
  const inner = el.children.length ? el.children.map(serializeElement).join('') : el.textContent;
  return `<${el.tagName}${attrStr}>${inner}</${el.tagName}>`;
}

function parseHtmlWithWhitelist(
  rawHtml: string,
  allowedTags: Set<string>,
  allowedAttrs: Set<string>
): MiniElement {
  const doc = {
    createElement: (tag: string): MiniElement => createMiniElement(tag, doc),
  };
  const root = doc.createElement('body');
  const stack: MiniElement[] = [root];
  const tokenRe = /<(\/)?([a-zA-Z0-9-]+)([^>]*)>|([^<]+)/g;
  const voidTags = new Set(['img', 'input', 'hr', 'br']);

  let match: RegExpExecArray | null;
  while ((match = tokenRe.exec(rawHtml)) !== null) {
    if (match[4] !== undefined) {
      const parent = stack[stack.length - 1];
      if (allowedTags.has(parent.tagName) || parent === root) {
        parent.textContent += match[4];
      }
      continue;
    }
    const isClose = Boolean(match[1]);
    const tag = match[2].toLowerCase();
    const rawAttrs = match[3] || '';
    if (isClose) {
      if (stack.length > 1 && stack[stack.length - 1].tagName === tag) {
        stack.pop();
      }
      continue;
    }
    if (!allowedTags.has(tag)) {
      if (!voidTags.has(tag)) {
        // Skip disallowed tag content cleanly for script/style or unwrap non-executable tags
        if (tag === 'script' || tag === 'style') {
          const closeIdx = rawHtml.indexOf(`</${tag}>`, tokenRe.lastIndex);
          if (closeIdx !== -1) tokenRe.lastIndex = closeIdx + tag.length + 3;
        }
      }
      continue;
    }
    const el = doc.createElement(tag);
    const attrRe = /([a-zA-Z0-9-:]+)(?:\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+)))?/g;
    let aMatch: RegExpExecArray | null;
    while ((aMatch = attrRe.exec(rawAttrs)) !== null) {
      const name = aMatch[1].toLowerCase();
      if (name === '/' || !allowedAttrs.has(name)) continue;
      const val = aMatch[2] ?? aMatch[3] ?? aMatch[4] ?? '';
      el.setAttribute(name, val);
    }
    stack[stack.length - 1].appendChild(el);
    if (!voidTags.has(tag) && !rawAttrs.trim().endsWith('/')) {
      stack.push(el);
    }
  }
  return root;
}

let capturedConfig: { ALLOWED_TAGS?: string[]; ALLOWED_ATTR?: string[] } | null = null;
let originalSanitize: unknown;

describe('renderSafeMarkdown (XSS, safe img & responsive table wrapper)', () => {
  beforeEach(() => {
    capturedConfig = null;
    originalSanitize = (DOMPurify as unknown as { sanitize?: unknown }).sanitize;
    (DOMPurify as unknown as { sanitize: (html: string, cfg: Record<string, unknown>) => unknown }).sanitize = (
      html: string,
      cfg: Record<string, unknown>
    ) => {
      capturedConfig = {
        ALLOWED_TAGS: cfg.ALLOWED_TAGS as string[],
        ALLOWED_ATTR: cfg.ALLOWED_ATTR as string[],
      };
      return parseHtmlWithWhitelist(
        html,
        new Set(capturedConfig.ALLOWED_TAGS || []),
        new Set(capturedConfig.ALLOWED_ATTR || [])
      );
    };
  });

  afterEach(() => {
    (DOMPurify as unknown as { sanitize?: unknown }).sanitize = originalSanitize;
  });

  it('returns empty string for empty input and keeps strict ALLOWED_TAGS/ALLOWED_ATTR', () => {
    assert.equal(renderSafeMarkdown(''), '');
    assert.equal(capturedConfig === null, true);

    renderSafeMarkdown('hello');
    const cfg = capturedConfig as { ALLOWED_TAGS?: string[]; ALLOWED_ATTR?: string[] } | null;
    assert.ok(cfg);
    assert.equal(cfg.ALLOWED_TAGS?.includes('div'), false);
    assert.equal(cfg.ALLOWED_TAGS?.includes('script'), false);
    assert.equal(cfg.ALLOWED_TAGS?.includes('img'), true);
    assert.equal(cfg.ALLOWED_TAGS?.includes('table'), true);
    assert.equal(cfg.ALLOWED_ATTR?.includes('onerror'), false);
    assert.equal(cfg.ALLOWED_ATTR?.includes('onload'), false);
  });

  it('allows http/https/relative img with lazy+async attrs and strips javascript:/data:/protocol-relative img', () => {
    const md = [
      '<img src="https://cdn.example.com/a.png" alt="ok" width="320" height="180px">',
      '<img src="http://example.com/b.jpg">',
      '<img src="/assets/local.webp">',
      '<img src="javascript:alert(1)" onerror="alert(2)">',
      '<img src="data:image/svg+xml,<svg onload=alert(1)>">',
      '<img src="//evil.example.com/tracker.png">',
      '<script>alert(1)</script>',
      '<div class="evil-div">blocked</div>',
    ].join('\n\n');

    const html = renderSafeMarkdown(md);
    assert.match(html, /src="https:\/\/cdn\.example\.com\/a\.png"/);
    assert.match(html, /src="http:\/\/example\.com\/b\.jpg"/);
    assert.match(html, /src="\/assets\/local\.webp"/);
    assert.match(html, /loading="lazy"/);
    assert.match(html, /decoding="async"/);
    assert.match(html, /width="320"/);
    assert.equal(/height="180px"/.test(html), false);

    assert.equal(/javascript:/i.test(html), false);
    assert.equal(/data:/i.test(html), false);
    assert.equal(/evil\.example\.com/.test(html), false);
    assert.equal(/<script/i.test(html), false);
    assert.equal(/onerror/i.test(html), false);
    assert.equal(/evil-div/.test(html), false);
  });

  it('wraps tables in <div class="cl-table-wrap">, secures links, and disables task checkboxes', () => {
    const md = [
      '| ColA | ColB |',
      '| --- | --- |',
      '| 1 | 2 |',
      '',
      '- [x] done task',
      '',
      '[docs](https://chronolog.local/guide)',
    ].join('\n');

    const html = renderSafeMarkdown(md);
    assert.match(html, /<div class="cl-table-wrap"><table>/);
    assert.match(html, /<\/table><\/div>/);
    assert.match(html, /rel="noopener noreferrer"/);
    assert.match(html, /<input[^>]*type="checkbox"/);
    assert.match(html, /<input[^>]*\bdisabled\b/);
  });

  it('stripMarkdownToPlainText removes headings, emphasis, lists, links and code syntax', () => {
    const md = '### 会议行动项\n- [x] 完成 **概念完整性** 与 `api/v1` 校验\n> 详见 [设计稿](https://example.com)';
    assert.equal(
      stripMarkdownToPlainText(md),
      '会议行动项 完成 概念完整性 与 api/v1 校验 详见 设计稿'
    );
    assert.equal(stripMarkdownToPlainText(''), '');
  });

  it('stripLeadingDuplicateTitle omits redundant leading H1 only when matching title', () => {
    const md = '# 个人复盘 · 2026-12-01 ~ 2026-12-05\n\n## 阶段收获\n- 完成了重构';
    assert.equal(
      stripLeadingDuplicateTitle(md, '个人复盘 · 2026-12-01 ~ 2026-12-05'),
      '## 阶段收获\n- 完成了重构'
    );
    assert.equal(
      stripLeadingDuplicateTitle(md, '其他标题'),
      md
    );
  });

  it('extractActionItemsFromMarkdown extracts unchecked tasks and action-section bullets while skipping completed tasks', () => {
    const md = [
      '# 个人复盘',
      '',
      '## 核心成果',
      '- [x] 已上线核心接口',
      '- 完成基础单测',
      '',
      '## 下一步行动清单（Try）',
      '- [ ] 优先推进：补充时间段待办单测与联调',
      '- [ ] 周三前输出发布检查单',
      '1. 每天晚间 21:30 做 5 分钟当日收口',
    ].join('\n');

    const items = extractActionItemsFromMarkdown(md);
    assert.equal(items.length, 3);
    assert.equal(items[0].text, '补充时间段待办单测与联调');
    assert.equal(items[0].source, 'checkbox');
    assert.equal(items[1].text, '周三前输出发布检查单');
    assert.equal(items[2].text, '每天晚间 21:30 做 5 分钟当日收口');
    assert.equal(items[2].source, 'section');
  });
});
