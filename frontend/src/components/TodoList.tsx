import type { Todo } from '../types/todo'

interface Props {
  todos: Todo[]
  onToggle: (todo: Todo) => Promise<void>
  onDelete: (id: number) => Promise<void>
}

export function TodoList({ todos, onToggle, onDelete }: Props) {
  if (todos.length === 0) {
    return <p>No TODOs yet. Add your first one.</p>
  }

  return (
    <ul className="todo-list">
      {todos.map((todo) => (
        <li key={todo.id} className={todo.completed ? 'completed' : ''}>
          <div>
            <h3>{todo.title}</h3>
            <p>{todo.description || 'No description'}</p>
          </div>
          <div className="actions">
            <button onClick={() => void onToggle(todo)}>
              {todo.completed ? 'Mark Pending' : 'Mark Done'}
            </button>
            <button onClick={() => void onDelete(todo.id)}>Delete</button>
          </div>
        </li>
      ))}
    </ul>
  )
}
