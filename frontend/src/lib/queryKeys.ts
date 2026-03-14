export const queryKeys = {
  projects: ["projects"] as const,
  project: (id: number) => ["projects", id] as const,
}
