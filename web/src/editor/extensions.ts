import StarterKit from '@tiptap/starter-kit'
import Link from '@tiptap/extension-link'

const LinkWithWikilink = Link.extend({
  addAttributes() {
    return {
      ...this.parent?.(),
      'data-wikilink': {
        default: null,
        parseHTML: (el: HTMLElement) => el.getAttribute('data-wikilink'),
        renderHTML: (attrs: Record<string, any>) =>
          attrs['data-wikilink'] ? { 'data-wikilink': attrs['data-wikilink'] } : {},
      },
      class: {
        default: null,
        parseHTML: (el: HTMLElement) => el.getAttribute('class'),
        renderHTML: (attrs: Record<string, any>) =>
          attrs.class ? { class: attrs.class } : {},
      },
    }
  },
})
import Image from '@tiptap/extension-image'
import TaskList from '@tiptap/extension-task-list'
import TaskItem from '@tiptap/extension-task-item'
import Table from '@tiptap/extension-table'
import TableRow from '@tiptap/extension-table-row'
import TableCell from '@tiptap/extension-table-cell'
import TableHeader from '@tiptap/extension-table-header'
import CodeBlock from '@tiptap/extension-code-block'

export function createExtensions(collaborative = false) {
  return [
    // Yjs supplies undo history for collaborative sessions.
    StarterKit.configure({ codeBlock: false, ...(collaborative ? { history: false } : {}) }),
    CodeBlock.configure({ HTMLAttributes: { class: 'code-block' } }),
    LinkWithWikilink.configure({ openOnClick: false, protocols: ['wiki'] }),
    Image,
    TaskList,
    TaskItem.configure({ nested: false }),
    Table.configure({ resizable: false }),
    TableRow,
    TableCell,
    TableHeader,
  ]
}
