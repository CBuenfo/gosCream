"use client"

import { useState } from "react"
import {
  useProjects,
  useCreateProject,
  useDeleteProject,
  useUpdateProject,
} from "@/src/hooks/projects/useProjects"

export default function Projects() {
  const { data, isLoading, error } = useProjects()
  const createProject = useCreateProject()
  const deleteProject = useDeleteProject()
  const updateProject = useUpdateProject()

  const [newName, setNewName] = useState("")
  const [editingId, setEditingId] = useState<number | null>(null)
  const [editingName, setEditingName] = useState("")

  if (isLoading) return <p>Loading...</p>
  if (error) return <p>Failed to load projects</p>

  return (
    <div>
      <div>
        <input value={newName} onChange={(e) => setNewName(e.target.value)} />
        <button
          onClick={() => {
            if (!newName) return
            createProject.mutate(newName)
            setNewName("")
          }}
        >
          Create
        </button>
      </div>

      <table border={1} cellPadding={8}>
        <thead>
          <tr>
            <th>ID</th>
            <th>Name</th>
            <th>Owner</th>
            <th>Actions</th>
          </tr>
        </thead>

        <tbody>
          {data?.map((p) => (
            <tr key={p.id}>
              <td>{p.id}</td>

              <td>
                {editingId === p.id ? (
                  <input value={editingName} onChange={(e) => setEditingName(e.target.value)} />
                ) : (
                  p.name
                )}
              </td>

              <td>{p.owner}</td>

              <td>
                {editingId === p.id ? (
                  <>
                    <button
                      onClick={() => {
                        updateProject.mutate({
                          id: p.id,
                          name: editingName,
                        })
                        setEditingId(null)
                      }}
                    >
                      Save
                    </button>

                    <button onClick={() => setEditingId(null)}>Cancel</button>
                  </>
                ) : (
                  <>
                    <button
                      onClick={() => {
                        setEditingId(p.id)
                        setEditingName(p.name)
                      }}
                    >
                      Edit
                    </button>

                    <button onClick={() => deleteProject.mutate(p.id)}>Delete</button>
                  </>
                )}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}
