/**
 * Markdown <-> HTML converter for TipTap editor.
 *
 * Supports: headings (h1-h6), paragraphs, bold/italic/strikethrough/inline code,
 * ordered/unordered lists, task lists, code fences with language, blockquotes,
 * links, images, horizontal rules.
 */

// ── Markdown -> HTML ──────────────────────────────────────────────────

export function markdownToHtml(md: string): string {
  const lines = md.split('\n')
  const result: string[] = []
  let i = 0

  while (i < lines.length) {
    const line = lines[i]

    // Blank line
    if (line.trim() === '') {
      i++
      continue
    }

    // Code fence
    const fenceMatch = line.match(/^```(\w*)$/)
    if (fenceMatch) {
      const lang = fenceMatch[1]
      const codeLines: string[] = []
      i++
      while (i < lines.length && lines[i] !== '```') {
        codeLines.push(escapeHtml(lines[i]))
        i++
      }
      i++ // skip closing ```
      const langAttr = lang ? ` class="language-${lang}"` : ''
      result.push(`<pre><code${langAttr}>${codeLines.join('\n')}</code></pre>`)
      continue
    }

    // Heading
    const headingMatch = line.match(/^(#{1,6})\s+(.+)$/)
    if (headingMatch) {
      const level = headingMatch[1].length
      const text = inlineMarkdown(headingMatch[2])
      result.push(`<h${level}>${text}</h${level}>`)
      i++
      continue
    }

    // Horizontal rule
    if (/^---+$/.test(line.trim())) {
      result.push('<hr>')
      i++
      continue
    }

    // Blockquote
    if (line.startsWith('> ')) {
      const quoteLines: string[] = []
      while (i < lines.length && lines[i].startsWith('> ')) {
        quoteLines.push(lines[i].substring(2))
        i++
      }
      result.push(`<blockquote><p>${inlineMarkdown(quoteLines.join(' '))}</p></blockquote>`)
      continue
    }

    // Task list
    const taskMatch = line.match(/^- \[([ x])\] (.+)$/)
    if (taskMatch) {
      const items: string[] = []
      while (i < lines.length) {
        const tm = lines[i].match(/^- \[([ x])\] (.+)$/)
        if (!tm) break
        const checked = tm[1] === 'x' ? ' checked' : ''
        items.push(`<li><input type="checkbox"${checked} disabled> ${inlineMarkdown(tm[2])}</li>`)
        i++
      }
      result.push(`<ul class="task-list">${items.join('')}</ul>`)
      continue
    }

    // Unordered list
    if (/^- .+/.test(line)) {
      const items: string[] = []
      while (i < lines.length && /^- .+/.test(lines[i])) {
        items.push(`<li>${inlineMarkdown(lines[i].substring(2))}</li>`)
        i++
      }
      result.push(`<ul>${items.join('')}</ul>`)
      continue
    }

    // Ordered list
    const olMatch = line.match(/^\d+\.\s+(.+)$/)
    if (olMatch) {
      const items: string[] = []
      while (i < lines.length) {
        const om = lines[i].match(/^\d+\.\s+(.+)$/)
        if (!om) break
        items.push(`<li>${inlineMarkdown(om[1])}</li>`)
        i++
      }
      result.push(`<ol>${items.join('')}</ol>`)
      continue
    }

    // Paragraph (default)
    result.push(`<p>${inlineMarkdown(line)}</p>`)
    i++
  }

  return result.join('')
}

function escapeAttr(text: string): string {
  return text.replace(/&/g, '&amp;').replace(/"/g, '&quot;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
}

function escapeHtml(text: string): string {
  return text
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
}

function inlineMarkdown(text: string): string {
  // Wikilinks: [[target]] or [[target|alias]]
  text = text.replace(/\[\[([^\]|]+)(?:\|([^\]]+))?\]\]/g, (_, target, alias) => {
    const t = String(target).trim()
    const label = escapeAttr(alias ? String(alias).trim() : t)
    const attr = escapeAttr(t)
    return `<a class="wikilink" data-wikilink="${attr}" href="wiki://${attr}">${label}</a>`
  })
  // Images: ![alt](src)
  text = text.replace(/!\[([^\]]*)\]\(([^)]+)\)/g, '<img src="$2" alt="$1">')
  // Links: [text](url)
  text = text.replace(/\[([^\]]+)\]\(([^)]+)\)/g, '<a href="$2">$1</a>')
  // Bold: **text**
  text = text.replace(/\*\*(.+?)\*\*/g, '<strong>$1</strong>')
  // Italic: *text*
  text = text.replace(/\*(.+?)\*/g, '<em>$1</em>')
  // Strikethrough: ~~text~~
  text = text.replace(/~~(.+?)~~/g, '<s>$1</s>')
  // Inline code: `text`
  text = text.replace(/`(.+?)`/g, '<code>$1</code>')
  return text
}

// ── HTML -> Markdown ──────────────────────────────────────────────────

export function htmlToMarkdown(html: string): string {
  const parser = new DOMParser()
  const doc = parser.parseFromString(html, 'text/html')
  return nodesToMarkdown(doc.body.childNodes)
}

function nodesToMarkdown(nodes: NodeListOf<ChildNode>): string {
  const parts: string[] = []
  for (let i = 0; i < nodes.length; i++) {
    parts.push(nodeToMarkdown(nodes[i]))
  }
  return parts.join('')
}

function nodeToMarkdown(node: ChildNode): string {
  if (node.nodeType === 3) {
    // Text node
    return node.textContent || ''
  }

  if (node.nodeType !== 1) return ''
  const el = node as HTMLElement
  const tag = el.tagName.toLowerCase()

  // Headings
  const hMatch = tag.match(/^h([1-6])$/)
  if (hMatch) {
    const level = parseInt(hMatch[1])
    const prefix = '#'.repeat(level)
    return `${prefix} ${inlineNodesToMd(el.childNodes)}\n`
  }

  // Paragraph
  if (tag === 'p') {
    return `${inlineNodesToMd(el.childNodes)}\n`
  }

  // Blockquote
  if (tag === 'blockquote') {
    const inner = nodesToMarkdown(el.childNodes).trim()
    return inner.split('\n').map(l => `> ${l}`).join('\n') + '\n'
  }

  // Horizontal rule
  if (tag === 'hr') {
    return '---\n'
  }

  // Pre/code block
  if (tag === 'pre') {
    const codeEl = el.querySelector('code')
    if (codeEl) {
      const langClass = codeEl.getAttribute('class') || ''
      const langMatch = langClass.match(/language-(\w+)/)
      const lang = langMatch ? langMatch[1] : ''
      const code = codeEl.textContent || ''
      return `\`\`\`${lang}\n${code}\n\`\`\`\n`
    }
    return `\`\`\`\n${el.textContent || ''}\n\`\`\`\n`
  }

  // Unordered list (including task list)
  if (tag === 'ul') {
    const isTaskList = el.classList.contains('task-list') ||
      el.querySelector('input[type="checkbox"]') !== null
    const items: string[] = []
    el.querySelectorAll(':scope > li').forEach(li => {
      if (isTaskList) {
        const checkbox = li.querySelector('input[type="checkbox"]')
        const checked = checkbox?.hasAttribute('checked') ? 'x' : ' '
        // Get text content after the checkbox
        let text = ''
        li.childNodes.forEach(child => {
          if (child.nodeType === 1 && (child as HTMLElement).tagName === 'INPUT') return
          text += inlineNodeToMd(child)
        })
        items.push(`- [${checked}] ${text.trim()}`)
      } else {
        items.push(`- ${inlineNodesToMd(li.childNodes)}`)
      }
    })
    return items.join('\n') + '\n'
  }

  // Ordered list
  if (tag === 'ol') {
    const items: string[] = []
    let idx = 1
    el.querySelectorAll(':scope > li').forEach(li => {
      items.push(`${idx}. ${inlineNodesToMd(li.childNodes)}`)
      idx++
    })
    return items.join('\n') + '\n'
  }

  // Fallback: process children
  return nodesToMarkdown(el.childNodes)
}

function inlineNodesToMd(nodes: NodeListOf<ChildNode>): string {
  const parts: string[] = []
  for (let i = 0; i < nodes.length; i++) {
    parts.push(inlineNodeToMd(nodes[i]))
  }
  return parts.join('')
}

function inlineNodeToMd(node: ChildNode): string {
  if (node.nodeType === 3) {
    return node.textContent || ''
  }
  if (node.nodeType !== 1) return ''
  const el = node as HTMLElement
  const tag = el.tagName.toLowerCase()
  const inner = inlineNodesToMd(el.childNodes)

  switch (tag) {
    case 'strong':
    case 'b':
      return `**${inner}**`
    case 'em':
    case 'i':
      return `*${inner}*`
    case 's':
    case 'del':
    case 'strike':
      return `~~${inner}~~`
    case 'code':
      return `\`${inner}\``
    case 'a': {
      const wiki = el.getAttribute('data-wikilink')
      if (wiki) {
        return inner && inner !== wiki ? `[[${wiki}|${inner}]]` : `[[${wiki}]]`
      }
      return `[${inner}](${el.getAttribute('href') || ''})`
    }
    case 'img':
      return `![${el.getAttribute('alt') || ''}](${el.getAttribute('src') || ''})`
    default:
      return inner
  }
}
