import { useCallback, useEffect, useState } from 'react'
import { todoApi } from '../api/todoApi'
import type { CreateTodoInput, Todo } from '../types/todo'

export function useTodos() {
  const [todos, setTodos] = useState<Todo[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  const loadTodos = useCallback(async () => {
    try {
      setLoading(true)
      const result = await todoApi.list()
      setTodos(result)
      setError(null)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to fetch todos')
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    void loadTodos()
  }, [loadTodos])

  const addTodo = async (input: CreateTodoInput) => {
    const created = await todoApi.create(input)
    setTodos((prev) => [created, ...prev])
  }

  const toggleTodo = async (todo: Todo) => {
    const updated = await todoApi.update(todo.id, {
      title: todo.title,
      description: todo.description,
      completed: !todo.completed
    })
    setTodos((prev) => prev.map((t) => (t.id === updated.id ? updated : t)))
  }

  const deleteTodo = async (id: number) => {
    await todoApi.remove(id)
    setTodos((prev) => prev.filter((t) => t.id !== id))
  }

  return { todos, loading, error, loadTodos, addTodo, toggleTodo, deleteTodo }
}
