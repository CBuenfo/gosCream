export interface Project {
  id: number
  name: string
  owner: string
  description?: string
  createdAt?: string
  updatedAt?: string
  optimistic?: boolean
}
