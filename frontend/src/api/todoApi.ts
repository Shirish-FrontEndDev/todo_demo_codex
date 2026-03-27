import type { CreateTodoInput, Todo, UpdateTodoInput } from '../types/todo'

const API_BASE = 'http://localhost:8080/api/v1/todos'

async function request<T>(url: string, options?: RequestInit): Promise<T> {
  const response = await fetch(url, {
    headers: { 'Content-Type': 'application/json' },
    ...options
  })

  if (!response.ok) {
    const errorPayload = await response.json().catch(() => ({ error: 'Unknown error' })) as { error?: string }
    throw new Error(errorPayload.error ?? 'Request failed')
  }

  if (response.status === 204) {
    return undefined as T
  }

  return response.json() as Promise<T>
}

export const todoApi = {
  list: () => request<Todo[]>(API_BASE),
  create: (input: CreateTodoInput) => request<Todo>(API_BASE, { method: 'POST', body: JSON.stringify(input) }),
  update: (id: number, input: UpdateTodoInput) => request<Todo>(`${API_BASE}/${id}`, { method: 'PUT', body: JSON.stringify(input) }),
  remove: (id: number) => request<void>(`${API_BASE}/${id}`, { method: 'DELETE' })
}
