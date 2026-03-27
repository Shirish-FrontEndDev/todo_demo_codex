import { TodoForm } from '../components/TodoForm'
import { TodoList } from '../components/TodoList'
import { useTodos } from '../hooks/useTodos'

export function TodoPage() {
  const { todos, loading, error, addTodo, toggleTodo, deleteTodo } = useTodos()

  return (
    <main className="container">
      <header>
        <h1>Production TODO Application</h1>
      </header>
      <TodoForm onSubmit={addTodo} />
      {loading ? <p>Loading...</p> : null}
      {error ? <p className="error">{error}</p> : null}
      {!loading ? <TodoList todos={todos} onToggle={toggleTodo} onDelete={deleteTodo} /> : null}
    </main>
  )
}
