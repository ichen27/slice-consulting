export interface FileEntry {
  path: string
  name: string
  is_dir: boolean
}

export interface User {
  id: string
  email: string
  name: string
  avatar_url: string
}

export interface FileStatus {
  locked: boolean
  clients: number
}
