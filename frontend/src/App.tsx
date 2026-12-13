import { type FormEvent, useCallback, useEffect, useState } from 'react'
import { api, clearSession, getSavedUser, saveSession } from './api'
import type { AuthResponse, Comment, Post, Topic, User } from './types'
import './App.css'

type View = { page: 'topics' } | { page: 'topic'; topic: Topic } | { page: 'post'; postID: number; topic: Topic }
type ErrorHandler = (message: string) => void
const errorMessage = (error: unknown) => error instanceof Error ? error.message : 'Something went wrong'

function App() {
  const [user, setUser] = useState<User | null>(() => getSavedUser())
  const [view, setView] = useState<View>({ page: 'topics' })
  const [error, setError] = useState('')

  const logout = () => { clearSession(); setUser(null); setView({ page: 'topics' }) }

  return <main>
    <header>
      <button className="link-button" onClick={() => setView({ page: 'topics' })}><h1>NUS SEP Connect</h1></button>
      <div>{user ? <>Logged in as <strong>{user.username}</strong> <button onClick={logout}>Log out</button></> : 'Not logged in'}</div>
    </header>
    {error && <p className="error">{error} <button onClick={() => setError('')}>Dismiss</button></p>}
    {!user && <AuthPanel onAuthenticated={(session) => { saveSession(session); setUser(session.user) }} onError={setError} />}
    {view.page === 'topics' && <TopicsPage user={user} onOpen={(topic) => setView({ page: 'topic', topic })} onError={setError} />}
    {view.page === 'topic' && <TopicPage topic={view.topic} user={user} onBack={() => setView({ page: 'topics' })} onOpenPost={(postID) => setView({ page: 'post', postID, topic: view.topic })} onError={setError} />}
    {view.page === 'post' && <PostPage postID={view.postID} topic={view.topic} user={user} onBack={() => setView({ page: 'topic', topic: view.topic })} onDeleted={() => setView({ page: 'topic', topic: view.topic })} onError={setError} />}
  </main>
}

function AuthPanel({ onAuthenticated, onError }: { onAuthenticated: (session: AuthResponse) => void; onError: ErrorHandler }) {
  const [mode, setMode] = useState<'login' | 'register'>('login')
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const submit = async (event: FormEvent) => { event.preventDefault(); try { const session = mode === 'login' ? await api.login(username, password) : await api.register(username, password); onAuthenticated(session); setPassword('') } catch (error) { onError(errorMessage(error)) } }

  return <section><h2>{mode === 'login' ? 'Log in' : 'Register'}</h2><form onSubmit={submit}>
    <label>Username <input value={username} onChange={(event) => setUsername(event.target.value)} minLength={3} required /></label>
    <label>Password <input type="password" value={password} onChange={(event) => setPassword(event.target.value)} minLength={8} required /></label>
    <div><button type="submit">{mode === 'login' ? 'Log in' : 'Register'}</button> <button type="button" onClick={() => setMode(mode === 'login' ? 'register' : 'login')}>Switch to {mode === 'login' ? 'register' : 'login'}</button></div>
  </form></section>
}

function TopicsPage({ user, onOpen, onError }: { user: User | null; onOpen: (topic: Topic) => void; onError: ErrorHandler }) {
  const [topics, setTopics] = useState<Topic[]>([])
  const [name, setName] = useState('')
  const [description, setDescription] = useState('')
  const load = useCallback(async () => { try { setTopics(await api.topics()) } catch (error) { onError(errorMessage(error)) } }, [onError])
  useEffect(() => {
    let active = true
    api.topics().then((items) => { if (active) setTopics(items) }).catch((error: unknown) => onError(errorMessage(error)))
    return () => { active = false }
  }, [onError])
  const create = async (event: FormEvent) => { event.preventDefault(); try { await api.createTopic(name, description); setName(''); setDescription(''); await load() } catch (error) { onError(errorMessage(error)) } }
  const edit = async (topic: Topic) => { const nextName = window.prompt('Topic name', topic.name); if (nextName === null) return; const nextDescription = window.prompt('Description', topic.description); if (nextDescription === null) return; try { await api.updateTopic(topic.id, nextName, nextDescription); await load() } catch (error) { onError(errorMessage(error)) } }
  const remove = async (topic: Topic) => { if (!window.confirm(`Delete topic "${topic.name}"?`)) return; try { await api.deleteTopic(topic.id); await load() } catch (error) { onError(errorMessage(error)) } }

  return <section><h2>Topics</h2><ul className="cards">{topics.map((topic) => <li key={topic.id}>
    <button className="title-button" onClick={() => onOpen(topic)}>{topic.name}</button><p>{topic.description}</p><small>{topic.is_system ? 'System topic' : 'Community topic'}</small>
    {user?.id === topic.created_by && !topic.is_system && <div><button onClick={() => void edit(topic)}>Edit</button> <button onClick={() => void remove(topic)}>Delete</button></div>}
  </li>)}</ul>
  {user && <form onSubmit={create}><h3>Create community topic</h3><label>Name <input value={name} onChange={(event) => setName(event.target.value)} required /></label><label>Description <textarea value={description} onChange={(event) => setDescription(event.target.value)} /></label><button type="submit">Create topic</button></form>}</section>
}

function TopicPage({ topic, user, onBack, onOpenPost, onError }: { topic: Topic; user: User | null; onBack: () => void; onOpenPost: (id: number) => void; onError: ErrorHandler }) {
  const [posts, setPosts] = useState<Post[]>([])
  const [facultyFilter, setFacultyFilter] = useState('')
  const [universityFilter, setUniversityFilter] = useState('')
  const [title, setTitle] = useState('')
  const [content, setContent] = useState('')
  const [faculty, setFaculty] = useState('SOC')
  const [university, setUniversity] = useState('')
  const load = useCallback(async () => { try { setPosts(await api.posts(topic.id, facultyFilter, universityFilter)) } catch (error) { onError(errorMessage(error)) } }, [facultyFilter, onError, topic.id, universityFilter])
  useEffect(() => {
    let active = true
    api.posts(topic.id, facultyFilter, universityFilter).then((items) => { if (active) setPosts(items) }).catch((error: unknown) => onError(errorMessage(error)))
    return () => { active = false }
  }, [facultyFilter, onError, topic.id, universityFilter])
  const create = async (event: FormEvent) => { event.preventDefault(); try { await api.createPost(topic.id, { title, content, faculty, partner_university: university || null }); setTitle(''); setContent(''); setUniversity(''); await load() } catch (error) { onError(errorMessage(error)) } }

  return <section><button onClick={onBack}>Back to topics</button><h2>{topic.name}</h2><p>{topic.description}</p>
    <fieldset><legend>Filter posts</legend><label>Faculty <input value={facultyFilter} onChange={(event) => setFacultyFilter(event.target.value)} placeholder="e.g. SOC" /></label><label>Partner university <input value={universityFilter} onChange={(event) => setUniversityFilter(event.target.value)} /></label></fieldset>
    <ul className="cards">{posts.map((post) => <li key={post.id}><button className="title-button" onClick={() => onOpenPost(post.id)}>{post.title}</button><p>{post.content}</p><small>{post.faculty}{post.partner_university ? ` · ${post.partner_university}` : ''}</small></li>)}</ul>{posts.length === 0 && <p>No posts found.</p>}
    {user && <form onSubmit={create}><h3>Create post</h3><label>Title <input value={title} onChange={(event) => setTitle(event.target.value)} required /></label><label>Content <textarea value={content} onChange={(event) => setContent(event.target.value)} required /></label><label>Faculty <select value={faculty} onChange={(event) => setFaculty(event.target.value)}><option>SOC</option><option>CDE</option><option>FOS</option><option>CHS</option><option>BIZ</option><option>LAW</option><option>MED</option><option>NUS-WIDE</option></select></label><label>Partner university (optional) <input value={university} onChange={(event) => setUniversity(event.target.value)} /></label><button type="submit">Create post</button></form>}
  </section>
}

function PostPage({ postID, topic, user, onBack, onDeleted, onError }: { postID: number; topic: Topic; user: User | null; onBack: () => void; onDeleted: () => void; onError: ErrorHandler }) {
  const [post, setPost] = useState<Post | null>(null)
  const [comments, setComments] = useState<Comment[]>([])
  const [content, setContent] = useState('')
  const load = useCallback(async () => { try { const [nextPost, nextComments] = await Promise.all([api.post(postID), api.comments(postID)]); setPost(nextPost); setComments(nextComments) } catch (error) { onError(errorMessage(error)) } }, [onError, postID])
  useEffect(() => {
    let active = true
    Promise.all([api.post(postID), api.comments(postID)]).then(([nextPost, nextComments]) => { if (active) { setPost(nextPost); setComments(nextComments) } }).catch((error: unknown) => onError(errorMessage(error)))
    return () => { active = false }
  }, [onError, postID])
  const createComment = async (event: FormEvent) => { event.preventDefault(); try { await api.createComment(postID, content); setContent(''); await load() } catch (error) { onError(errorMessage(error)) } }
  const editPost = async () => { if (!post) return; const title = window.prompt('Title', post.title); if (title === null) return; const body = window.prompt('Content', post.content); if (body === null) return; try { await api.updatePost(post.id, { title, content: body, faculty: post.faculty, partner_university: post.partner_university }); await load() } catch (error) { onError(errorMessage(error)) } }
  const deletePost = async () => { if (!post || !window.confirm('Delete this post and its comments?')) return; try { await api.deletePost(post.id); onDeleted() } catch (error) { onError(errorMessage(error)) } }
  const editComment = async (comment: Comment) => { const value = window.prompt('Comment', comment.content); if (value === null) return; try { await api.updateComment(comment.id, value); await load() } catch (error) { onError(errorMessage(error)) } }
  const deleteComment = async (comment: Comment) => { if (!window.confirm('Delete this comment?')) return; try { await api.deleteComment(comment.id); await load() } catch (error) { onError(errorMessage(error)) } }

  if (!post) return <section><button onClick={onBack}>Back to {topic.name}</button><p>Loading post...</p></section>
  return <section><button onClick={onBack}>Back to {topic.name}</button><article><h2>{post.title}</h2><p>{post.content}</p><small>{post.faculty}{post.partner_university ? ` · ${post.partner_university}` : ''}</small>{user?.id === post.user_id && <p><button onClick={() => void editPost()}>Edit post</button> <button onClick={() => void deletePost()}>Delete post</button></p>}</article><h3>Comments</h3><ul className="cards">{comments.map((comment) => <li key={comment.id}><p>{comment.content}</p><small>User #{comment.user_id}</small>{user?.id === comment.user_id && <div><button onClick={() => void editComment(comment)}>Edit</button> <button onClick={() => void deleteComment(comment)}>Delete</button></div>}</li>)}</ul>{user && <form onSubmit={createComment}><label>Add comment <textarea value={content} onChange={(event) => setContent(event.target.value)} required /></label><button type="submit">Comment</button></form>}</section>
}

export default App
