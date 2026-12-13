import type { AuthResponse, Comment, Post, Topic } from './types'

const TOKEN_KEY = 'nus-sep-token'
const USER_KEY = 'nus-sep-user'

// Persisting both values restores the basic signed-in UI after a page reload.
export const getToken = () => localStorage.getItem(TOKEN_KEY)
export function saveSession(session: AuthResponse) { localStorage.setItem(TOKEN_KEY, session.token); localStorage.setItem(USER_KEY, JSON.stringify(session.user)) }
export function clearSession() { localStorage.removeItem(TOKEN_KEY); localStorage.removeItem(USER_KEY) }
export function getSavedUser() { const value = localStorage.getItem(USER_KEY); if (!value) return null; try { return JSON.parse(value) as AuthResponse['user'] } catch { clearSession(); return null } }

async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  const headers = new Headers(options.headers)
  if (options.body) headers.set('Content-Type', 'application/json')
  // All protected requests automatically receive the current bearer token.
  const token = getToken(); if (token) headers.set('Authorization', `Bearer ${token}`)
  const response = await fetch(path, { ...options, headers })
  if (response.status === 204) return undefined as T
  const body = (await response.json().catch(() => ({}))) as { error?: string }
  if (!response.ok) throw new Error(body.error ?? `Request failed (${response.status})`)
  return body as T
}

type PostInput = Pick<Post, 'title' | 'content' | 'faculty' | 'partner_university'>
export const api = {
  register: (username: string, password: string) => request<AuthResponse>('/api/auth/register', { method: 'POST', body: JSON.stringify({ username, password }) }),
  login: (username: string, password: string) => request<AuthResponse>('/api/auth/login', { method: 'POST', body: JSON.stringify({ username, password }) }),
  topics: async () => (await request<{ topics: Topic[] }>('/api/topics')).topics,
  createTopic: (name: string, description: string) => request<Topic>('/api/topics', { method: 'POST', body: JSON.stringify({ name, description }) }),
  updateTopic: (id: number, name: string, description: string) => request<Topic>(`/api/topics/${id}`, { method: 'PATCH', body: JSON.stringify({ name, description }) }),
  deleteTopic: (id: number) => request<void>(`/api/topics/${id}`, { method: 'DELETE' }),
  posts: async (topicID: number, faculty = '', university = '') => { const query = new URLSearchParams(); if (faculty) query.set('faculty', faculty); if (university) query.set('partner_university', university); return (await request<{ posts: Post[] }>(`/api/topics/${topicID}/posts${query.size ? `?${query}` : ''}`)).posts },
  post: (id: number) => request<Post>(`/api/posts/${id}`),
  createPost: (topicID: number, input: PostInput) => request<Post>(`/api/topics/${topicID}/posts`, { method: 'POST', body: JSON.stringify(input) }),
  updatePost: (id: number, input: PostInput) => request<Post>(`/api/posts/${id}`, { method: 'PATCH', body: JSON.stringify(input) }),
  deletePost: (id: number) => request<void>(`/api/posts/${id}`, { method: 'DELETE' }),
  comments: async (postID: number) => (await request<{ comments: Comment[] }>(`/api/posts/${postID}/comments`)).comments,
  createComment: (postID: number, content: string) => request<Comment>(`/api/posts/${postID}/comments`, { method: 'POST', body: JSON.stringify({ content }) }),
  updateComment: (id: number, content: string) => request<Comment>(`/api/comments/${id}`, { method: 'PATCH', body: JSON.stringify({ content }) }),
  deleteComment: (id: number) => request<void>(`/api/comments/${id}`, { method: 'DELETE' }),
}
