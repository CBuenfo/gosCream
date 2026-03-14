import { apiFetch } from "./client"
import { Project } from "@/src/types/project"

export async function getProjects(): Promise<Project[]> {
  return apiFetch<Project[]>("/projects")
}

export async function getProject(id: number) {
  return apiFetch<Project>(`/projects/${id}`)
}

export async function createProject(name: string): Promise<Project> {
  return apiFetch<Project>("/projects", {
    method: "POST",
    body: JSON.stringify({ name }),
  })
}

export async function updateProject(id: number, name: string) {
  return apiFetch(`/projects/${id}`, {
    method: "PUT",
    body: JSON.stringify({ name }),
  })
}

export async function deleteProject(id: number) {
  return apiFetch<void>(`/projects/${id}`, {
    method: "DELETE",
  })
}
