import { Editor } from '@tiptap/core'
import { expect, it } from 'vitest'
import { createExtensions } from './extensions'

it('lets collaboration own undo history without mounting a second history plugin', () => {
  const editor = new Editor({ extensions: createExtensions(true), content: '<p>A note</p>' })
  expect(editor.extensionManager.extensions.map(extension => extension.name)).not.toContain('history')
  editor.destroy()
})
