import { FormEvent, useState } from 'react'
import type { CreateTodoInput } from '../types/todo'

interface Props {
  onSubmit: (input: CreateTodoInput) => Promise<void>
}

export function TodoForm({ onSubmit }: Props) {
  const [title, setTitle] = useState('')
  const [description, setDescription] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const submit = async (event: FormEvent) => {
    event.preventDefault()
    try {
      setSubmitting(true)
      setError(null)
      await onSubmit({ title, description })
      setTitle('')
      setDescription('')
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to create todo')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <form onSubmit={submit} className="todo-form">
      <h2>Create TODO</h2>
      <input
        value={title}
        onChange={(e) => setTitle(e.target.value)}
        placeholder="Title"
        maxLength={120}
        required
      />
      <textarea
        value={description}
        onChange={(e) => setDescription(e.target.value)}
        placeholder="Description"
        maxLength={500}
      />
      {error ? <p className="error">{error}</p> : null}
      <button type="submit" disabled={submitting}>
        {submitting ? 'Saving...' : 'Add TODO'}
      </button>
    </form>
  )
}
