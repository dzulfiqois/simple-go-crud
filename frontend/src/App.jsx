import { useEffect, useState } from 'react'

const apiBase = 'http://localhost:8080/api/items'

export default function App() {
	const [items, setItems] = useState([])
	const [value, setValue] = useState('')
	const [editingValue, setEditingValue] = useState('')
	const [isLoading, setIsLoading] = useState(true)
	const [error, setError] = useState('')

	useEffect(() => {
		loadItems()
	}, [])

	async function loadItems() {
		setIsLoading(true)
		setError('')
		try {
			const response = await fetch(apiBase)
			const data = await response.json()
			if (!response.ok) {
				throw new Error(data.error || 'Failed to load items')
			}
			setItems(data.items)
		} catch (err) {
			setError(err.message)
		} finally {
			setIsLoading(false)
		}
	}

	async function handleSubmit(event) {
		event.preventDefault()
		setError('')

		const payload = { value }
		const isEditing = editingValue !== ''
		const endpoint = isEditing ? `${apiBase}/update` : apiBase
		const method = isEditing ? 'PUT' : 'POST'
		if (isEditing) {
			payload.oldValue = editingValue
		}

		try {
			const response = await fetch(endpoint, {
				method,
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify(payload),
			})
			const data = await response.json()
			if (!response.ok) {
				throw new Error(data.error || 'Request failed')
			}

			setValue('')
			setEditingValue('')
			await loadItems()
		} catch (err) {
			setError(err.message)
		}
	}

	async function handleDelete(item) {
		setError('')
		try {
			const response = await fetch(`${apiBase}/delete`, {
				method: 'DELETE',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ value: item }),
			})
			const data = await response.json()
			if (!response.ok) {
				throw new Error(data.error || 'Delete failed')
			}

			if (editingValue === item) {
				setEditingValue('')
				setValue('')
			}
			await loadItems()
		} catch (err) {
			setError(err.message)
		}
	}

	function startEdit(item) {
		setEditingValue(item)
		setValue(item)
		setError('')
	}

	function cancelEdit() {
		setEditingValue('')
		setValue('')
		setError('')
	}

	return (
		<div className="page">
			<div className="card">
				<h1>String CRUD</h1>
				<p className="subtitle">Items stored in Postgres appear above the input.</p>

				<section className="listSection">
					<h2>Saved Strings</h2>
					{isLoading ? (
						<p>Loading...</p>
					) : items.length === 0 ? (
						<p>No values stored yet.</p>
					) : (
						<ul className="itemList">
							{items.map((item) => (
								<li key={item}>
									<span>{item}</span>
									<div className="actions">
										<button type="button" onClick={() => startEdit(item)}>Edit</button>
										<button type="button" className="danger" onClick={() => handleDelete(item)}>Delete</button>
									</div>
								</li>
							))}
						</ul>
					)}
				</section>

				<form onSubmit={handleSubmit} className="form">
					<label htmlFor="value">{editingValue ? 'Update string' : 'New string'}</label>
					<input
						id="value"
						type="text"
						value={value}
						onChange={(event) => setValue(event.target.value)}
						placeholder="Type any string"
					/>
					<div className="actions">
						<button type="submit">{editingValue ? 'Update' : 'Create'}</button>
						{editingValue && (
							<button type="button" className="secondary" onClick={cancelEdit}>
								Cancel
							</button>
						)}
					</div>
				</form>

				{error && <p className="error">{error}</p>}
			</div>
		</div>
	)
}
