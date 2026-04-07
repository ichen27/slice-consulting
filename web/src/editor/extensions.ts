import StarterKit from '@tiptap/starter-kit'
import Link from '@tiptap/extension-link'
import Image from '@tiptap/extension-image'
import TaskList from '@tiptap/extension-task-list'
import TaskItem from '@tiptap/extension-task-item'
import Table from '@tiptap/extension-table'
import TableRow from '@tiptap/extension-table-row'
import TableCell from '@tiptap/extension-table-cell'
import TableHeader from '@tiptap/extension-table-header'
import CodeBlock from '@tiptap/extension-code-block'

export function createExtensions() {
  return [
    StarterKit.configure({ codeBlock: false }),
    CodeBlock.configure({ HTMLAttributes: { class: 'code-block' } }),
    Link.configure({ openOnClick: false }),
    Image,
    TaskList,
    TaskItem.configure({ nested: false }),
    Table.configure({ resizable: false }),
    TableRow,
    TableCell,
    TableHeader,
  ]
}
