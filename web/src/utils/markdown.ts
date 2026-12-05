import { marked } from 'marked';
import DOMPurify from 'dompurify';

const ALLOWED_TAGS = [
  'h1', 'h2', 'h3', 'h4', 'h5', 'h6',
  'p', 'b', 'i', 'strong', 'em', 'strike', 's',
  'code', 'pre', 'ul', 'ol', 'li', 'blockquote',
  'hr', 'br', 'table', 'thead', 'tbody', 'tr', 'th', 'td',
  'a', 'span', 'input',
];

const ALLOWED_ATTR = ['href', 'title', 'rel', 'class', 'type', 'checked', 'disabled'];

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
  return safeDOM.innerHTML;
}
