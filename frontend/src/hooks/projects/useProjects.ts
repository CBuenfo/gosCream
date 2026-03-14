"use client"

import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query"
import { getProjects, createProject, deleteProject, updateProject } from "@/src/lib/api/projects"
import { queryKeys } from "@/src/lib/queryKeys"
import { Project } from "@/src/types/project"

export function useProjects() {
  return useQuery({
    queryKey: queryKeys.projects,
    queryFn: getProjects,
  })
}

export function useCreateProject() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (name: string) => createProject(name),

    onMutate: async (name: string) => {
      await queryClient.cancelQueries({ queryKey: queryKeys.projects })

      const previousProjects = queryClient.getQueryData<Project[]>(queryKeys.projects)

      queryClient.setQueryData<Project[]>(queryKeys.projects, (old = []) => [
        ...old,
        {
          id: Date.now(),
          name,
          owner: "You",
          optimistic: true,
        },
      ])

      return { previousProjects }
    },

    onError: (_, __, context) => {
      if (context?.previousProjects) {
        queryClient.setQueryData(queryKeys.projects, context.previousProjects)
      }
    },

    onSettled: () => {
      queryClient.invalidateQueries({ queryKey: queryKeys.projects })
    },
  })
}

export function useUpdateProject() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: ({ id, name }: { id: number; name: string }) => updateProject(id, name),

    onSuccess: (_, variables) => {
      queryClient.setQueryData<Project[]>(queryKeys.projects, (old = []) =>
        old.map((p) => (p.id === variables.id ? { ...p, name: variables.name } : p))
      )
    },
  })
}

export function useDeleteProject() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: deleteProject,

    onMutate: async (id: number) => {
      await queryClient.cancelQueries({ queryKey: queryKeys.projects })

      const previousProjects = queryClient.getQueryData(queryKeys.projects)

      queryClient.setQueryData<Project[]>(queryKeys.projects, (old = []) =>
        old.filter((p) => p.id !== id)
      )

      return { previousProjects }
    },

    onError: (err, id, context) => {
      if (context?.previousProjects) {
        queryClient.setQueryData(queryKeys.projects, context.previousProjects)
      }
    },

    onSettled: () => {
      queryClient.invalidateQueries({ queryKey: queryKeys.projects })
    },
  })
}
