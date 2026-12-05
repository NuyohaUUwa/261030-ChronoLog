import { marked } from 'marked';
import DOMPurify from 'dompurify';

const ALLOWED_TAGS = [
  'h1', 'h2', 'h3', 'h4', 'h5', 'h6',
  'p', 'b', 'i', 'strong', 'em', 'strike', 's',
  'code', 'pre', 'ul', 'ol', 'li', 'blockquote',
  'hr', 'br', 'table', 'thead', 'tbody', 'tr', 'th', 'td',
  'a', 'span', 'input', 'img',
];

const ALLOWED_ATTR = [
  'href', 'title', 'rel', 'class', 'type', 'checked', 'disabled',
  'src', 'alt', 'width', 'height', 'loading', 'decoding',
];

function isSafeImageSrc(rawSrc: string | null): boolean {
  if (!rawSrc) return false;
  const normalized = rawSrc.replace(/[\u0000-\u0020\u007f]+/g, '');
  if (!normalized) return false;
  return /^https?:\/\//i.test(normalized) || /^\/(?!\/)/.test(normalized);
}

/**
 * 将 Markdown 文本剥离为清爽的纯文本摘要（用于卡片预览、日历剖析、近期记录列表）。
 */
export function stripMarkdownToPlainText(markdownText: string): string {
  if (!markdownText) return '';
  return markdownText
    .replace(/\r\n/g, '\n')
    .replace(/^\s*```[^\n]*$/gm, ' ')
    .replace(/!\[([^\]]*)\]\([^)]+\)/g, '$1')
    .replace(/\[([^\]]+)\]\([^)]+\)/g, '$1')
    .replace(/^\s*#{1,6}\s+/gm, '')
    .replace(/^\s*>\s?/gm, '')
    .replace(/^\s*[-*+]\s+\[[ xX]\]\s+/gm, '')
    .replace(/^\s*[-*+]\s+/gm, '')
    .replace(/^\s*\d+\.\s+/gm, '')
    .replace(/\*\*([^*]+)\*\*/g, '$1')
    .replace(/__([^_]+)__/g, '$1')
    .replace(/~~([^~]+)~~/g, '$1')
    .replace(/`([^`]+)`/g, '$1')
    .replace(/\*/g, '')
    .replace(/\s+/g, ' ')
    .trim();
}

/**
 * 当复盘正文首行 H1 与文档标题完全一致时，仅在阅读渲染态省略重复的一级标题（保留原始 Markdown 不变）。
 */
export function stripLeadingDuplicateTitle(markdownText: string, title?: string): string {
  if (!markdownText || !title) return markdownText || '';
  const normalizedTitle = title.trim();
  if (!normalizedTitle) return markdownText;
  const lines = markdownText.replace(/\r\n/g, '\n').split('\n');
  let firstContentIdx = 0;
  while (firstContentIdx < lines.length && lines[firstContentIdx].trim() === '') {
    firstContentIdx++;
  }
  if (firstContentIdx >= lines.length) return markdownText;
  const firstLine = lines[firstContentIdx].trim();
  const h1Match = firstLine.match(/^#\s+(.+)$/);
  if (h1Match && h1Match[1].trim() === normalizedTitle) {
    return lines.slice(firstContentIdx + 1).join('\n').replace(/^\n+/, '');
  }
  return markdownText;
}

export interface ReviewActionCandidate {
  id: string;
  text: string;
  source: 'checkbox' | 'section';
}

const ACTION_SECTION_HEADING_RE =
  /^(?:#{2,4}\s+|(?:\*\*|__)).*(下一步|行动清单|行动项|行动建议|下周重点|下阶段|改进建议|待推进|明日重点|待办与后续|Try\b)/i;

/**
 * 从复盘 Markdown 中提取可直接落地的下一步行动项：
 * 1) 优先提取所有未勾选任务项 `- [ ] ...`
 * 2) 补充提取「下一步 / 行动清单 / 改进建议 / Try」等行动章节下的列表条目
 */
export function extractActionItemsFromMarkdown(markdownText: string, maxItems = 8): ReviewActionCandidate[] {
  if (!markdownText) return [];
  const lines = markdownText.replace(/\r\n/g, '\n').split('\n');
  const results: ReviewActionCandidate[] = [];
  const seen = new Set<string>();
  let inActionSection = false;
  let inCodeBlock = false;

  const pushCandidate = (rawText: string, source: 'checkbox' | 'section') => {
    const cleaned = stripMarkdownToPlainText(rawText)
      .replace(/^(优先推进|建议|行动项|下一步)[：:]\s*/, '')
      .trim();
    if (!cleaned || cleaned.length < 3) return;
    if (/^(本周期暂无|暂无关联待办)/.test(cleaned)) return;
    const key = cleaned.toLowerCase();
    if (seen.has(key)) return;
    seen.add(key);
    results.push({
      id: `act_${results.length + 1}_${key.slice(0, 16)}`,
      text: cleaned,
      source,
    });
  };

  for (const rawLine of lines) {
    const trimmed = rawLine.trim();
    if (trimmed.startsWith('```')) {
      inCodeBlock = !inCodeBlock;
      continue;
    }
    if (inCodeBlock || !trimmed) continue;

    if (/^#{1,6}\s+/.test(trimmed)) {
      inActionSection = ACTION_SECTION_HEADING_RE.test(trimmed);
      continue;
    }
    if (/^(?:\*\*|__)[^*_]+(?:\*\*|__)$/.test(trimmed)) {
      if (ACTION_SECTION_HEADING_RE.test(trimmed)) {
        inActionSection = true;
      } else if (/已完成|高光|核心进展|核心成果/.test(trimmed)) {
        inActionSection = false;
      }
      continue;
    }

    const uncheckedMatch = trimmed.match(/^[-*+]\s+\[\s\]\s+(.+)$/);
    if (uncheckedMatch) {
      pushCandidate(uncheckedMatch[1], 'checkbox');
      if (results.length >= maxItems) break;
      continue;
    }

    if (/^[-*+]\s+\[[xX]\]\s+/.test(trimmed)) {
      continue;
    }

    if (inActionSection) {
      const bulletMatch = trimmed.match(/^(?:[-*+]|\d+[.、)])\s+(.+)$/);
      if (bulletMatch) {
        pushCandidate(bulletMatch[1], 'section');
        if (results.length >= maxItems) break;
      }
    }
  }

  return results;
}

export function renderSafeMarkdown(markdownText: string): string {
  if (!markdownText) return '';
  const rawHtml = marked.parse(markdownText, { breaks: true, gfm: true }) as string;
  const safeDOM = DOMPurify.sanitize(rawHtml, {
    RETURN_DOM: true,
    ALLOWED_TAGS,
    ALLOWED_ATTR,
  }) as HTMLElement;
  safeDOM.querySelectorAll('input').forEach((input) => {
    input.type = 'checkbox';
    input.disabled = true;
  });
  safeDOM.querySelectorAll('a').forEach((anchor) => {
    anchor.setAttribute('rel', 'noopener noreferrer');
  });
  safeDOM.querySelectorAll('img').forEach((img) => {
    const rawSrc = img.getAttribute('src');
    if (!isSafeImageSrc(rawSrc)) {
      img.remove();
      return;
    }
    img.setAttribute('src', rawSrc!.trim());
    img.setAttribute('loading', 'lazy');
    img.setAttribute('decoding', 'async');
    const width = img.getAttribute('width');
    if (width && !/^\d+$/.test(width.trim())) {
      img.removeAttribute('width');
    }
    const height = img.getAttribute('height');
    if (height && !/^\d+$/.test(height.trim())) {
      img.removeAttribute('height');
    }
  });
  safeDOM.querySelectorAll('table').forEach((table) => {
    const parent = table.parentElement;
    if (!parent || parent.classList.contains('cl-table-wrap')) return;
    const doc = safeDOM.ownerDocument || document;
    const wrapper = doc.createElement('div');
    wrapper.className = 'cl-table-wrap';
    parent.insertBefore(wrapper, table);
    wrapper.appendChild(table);
  });
  return safeDOM.innerHTML;
}
