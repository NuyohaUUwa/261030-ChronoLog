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
