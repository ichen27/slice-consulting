import { describe, it, expect } from 'vitest'
import { markdownToHtml, htmlToMarkdown } from './markdown'

describe('markdown round-trip', () => {
  const cases = [
    { name: 'heading', md: '# Hello World\n' },
    { name: 'paragraph', md: 'This is a paragraph.\n' },
    { name: 'bold and italic', md: 'This is **bold** and *italic* text.\n' },
    { name: 'unordered list', md: '- Item 1\n- Item 2\n- Item 3\n' },
    { name: 'ordered list', md: '1. First\n2. Second\n3. Third\n' },
    { name: 'code fence', md: '```javascript\nconsole.log("hi")\n```\n' },
    { name: 'blockquote', md: '> This is a quote\n' },
    { name: 'link', md: '[Click here](https://example.com)\n' },
    { name: 'horizontal rule', md: '---\n' },
    { name: 'task list', md: '- [ ] Todo\n- [x] Done\n' },
  ]

  for (const { name, md } of cases) {
    it(`round-trips ${name}`, () => {
      const html = markdownToHtml(md)
      const result = htmlToMarkdown(html)
      expect(result.trim()).toBe(md.trim())
    })
  }
})
