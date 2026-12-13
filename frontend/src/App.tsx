import { type FormEvent, useCallback, useEffect, useMemo, useState } from 'react'
import {
  Alert, AppBar, Box, Button, Card, CardActions, CardContent, Chip, Container,
  Divider, FormControl, IconButton, InputLabel, MenuItem, Paper, Select, Stack,
  TextField, Toolbar, Typography,
} from '@mui/material'
import AddIcon from '@mui/icons-material/Add'
import ArrowBackIcon from '@mui/icons-material/ArrowBack'
import DeleteOutlineIcon from '@mui/icons-material/DeleteOutlineOutlined'
import EditOutlinedIcon from '@mui/icons-material/EditOutlined'
import ForumOutlinedIcon from '@mui/icons-material/ForumOutlined'
import LoginOutlinedIcon from '@mui/icons-material/LoginOutlined'
import LogoutIcon from '@mui/icons-material/Logout'
import SearchIcon from '@mui/icons-material/Search'
import { api, clearSession, getSavedUser, saveSession } from './api'
import type { AuthResponse, Comment, Post, Topic, User } from './types'

type View = { page: 'topics' } | { page: 'topic'; topic: Topic } | { page: 'post'; postID: number; topic: Topic }
type ErrorHandler = (message: string) => void
const errorMessage = (error: unknown) => error instanceof Error ? error.message : 'Something went wrong'
// Keep faculty values controlled so filtering cannot fragment into spelling variants.
const NUS_FACULTIES = [
  ['FASS', 'Faculty of Arts & Social Sciences'],
  ['BIZ', 'NUS Business School'],
  ['SOC', 'School of Computing'],
  ['SCALE', 'School of Continuing & Lifelong Education'],
  ['DENTISTRY', 'Faculty of Dentistry'],
  ['CDE', 'College of Design and Engineering'],
  ['DUKE-NUS', 'Duke-NUS Medical School'],
  ['LAW', 'Faculty of Law'],
  ['MED', 'Yong Loo Lin School of Medicine'],
  ['MUSIC', 'Yong Siew Toh Conservatory of Music'],
  ['NUSC', 'NUS College'],
  ['NUSGS', 'NUS Graduate School'],
  ['PUBLIC-HEALTH', 'Saw Swee Hock School of Public Health'],
  ['PUBLIC-POLICY', 'Lee Kuan Yew School of Public Policy'],
  ['FOS', 'Faculty of Science'],
] as const

function App() {
  const [user, setUser] = useState<User | null>(() => getSavedUser())
  const [view, setView] = useState<View>({ page: 'topics' })
  const [error, setError] = useState('')
  const logout = () => { clearSession(); setUser(null); setView({ page: 'topics' }) }

  return <>
    <AppBar position="sticky" elevation={1}>
      <Toolbar><ForumOutlinedIcon sx={{ mr: 1.5 }} /><Typography variant="h6" component="button" onClick={() => setView({ page: 'topics' })} sx={{ flexGrow: 1, border: 0, color: 'inherit', bgcolor: 'transparent', textAlign: 'left', cursor: 'pointer', fontWeight: 700 }}>NUS SEP Connect</Typography>
        {user ? <Stack direction="row" spacing={1.5} sx={{ alignItems: 'center' }}><Typography variant="body2">{user.username}</Typography><Button color="inherit" startIcon={<LogoutIcon />} onClick={logout}>Log out</Button></Stack> : <Chip icon={<LoginOutlinedIcon />} label="Guest" variant="outlined" sx={{ color: 'common.white', borderColor: 'rgba(255,255,255,0.7)', '& .MuiChip-icon': { color: 'common.white' } }} />}
      </Toolbar>
    </AppBar>
    <Container maxWidth="md" sx={{ py: 4 }}>
      {error && <Alert severity="error" onClose={() => setError('')} sx={{ mb: 3 }}>{error}</Alert>}
      {!user && <AuthPanel onAuthenticated={(session) => { saveSession(session); setUser(session.user) }} onError={setError} />}
      {view.page === 'topics' && <TopicsPage user={user} onOpen={(topic) => setView({ page: 'topic', topic })} onError={setError} />}
      {view.page === 'topic' && <TopicPage topic={view.topic} user={user} onBack={() => setView({ page: 'topics' })} onOpenPost={(postID) => setView({ page: 'post', postID, topic: view.topic })} onError={setError} />}
      {view.page === 'post' && <PostPage postID={view.postID} topic={view.topic} user={user} onBack={() => setView({ page: 'topic', topic: view.topic })} onDeleted={() => setView({ page: 'topic', topic: view.topic })} onError={setError} />}
    </Container>
  </>
}

function AuthPanel({ onAuthenticated, onError }: { onAuthenticated: (session: AuthResponse) => void; onError: ErrorHandler }) {
  const [mode, setMode] = useState<'login' | 'register'>('login')
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const submit = async (event: FormEvent) => { event.preventDefault(); try { const session = mode === 'login' ? await api.login(username, password) : await api.register(username, password); onAuthenticated(session); setPassword('') } catch (error) { onError(errorMessage(error)) } }
  return <Paper variant="outlined" sx={{ p: 3, mb: 4 }}><Stack spacing={2} component="form" onSubmit={submit}>
    <Box><Typography variant="h5" sx={{ fontWeight: 700 }}>{mode === 'login' ? 'Welcome back' : 'Create an account'}</Typography><Typography color="text.secondary">Log in to start topics, publish posts, and join discussions.</Typography></Box>
    <TextField label="Username" value={username} onChange={(event) => setUsername(event.target.value)} slotProps={{ htmlInput: { minLength: 3 } }} required />
    <TextField label="Password" type="password" value={password} onChange={(event) => setPassword(event.target.value)} slotProps={{ htmlInput: { minLength: 8 } }} required />
    <Stack direction={{ xs: 'column', sm: 'row' }} spacing={1}><Button variant="contained" type="submit">{mode === 'login' ? 'Log in' : 'Register'}</Button><Button onClick={() => setMode(mode === 'login' ? 'register' : 'login')}>{mode === 'login' ? 'Create account' : 'Use existing account'}</Button></Stack>
  </Stack></Paper>
}

function TopicsPage({ user, onOpen, onError }: { user: User | null; onOpen: (topic: Topic) => void; onError: ErrorHandler }) {
  const [topics, setTopics] = useState<Topic[]>([])
  const [showForm, setShowForm] = useState(false)
  const [name, setName] = useState('')
  const [description, setDescription] = useState('')
  const load = useCallback(async () => { try { setTopics(await api.topics()) } catch (error) { onError(errorMessage(error)) } }, [onError])
  useEffect(() => { let active = true; api.topics().then((items) => { if (active) setTopics(items) }).catch((error: unknown) => onError(errorMessage(error))); return () => { active = false } }, [onError])
  const create = async (event: FormEvent) => { event.preventDefault(); try { await api.createTopic(name, description); setName(''); setDescription(''); setShowForm(false); await load() } catch (error) { onError(errorMessage(error)) } }
  const edit = async (topic: Topic) => { const nextName = window.prompt('Topic name', topic.name); if (nextName === null) return; const nextDescription = window.prompt('Description', topic.description); if (nextDescription === null) return; try { await api.updateTopic(topic.id, nextName, nextDescription); await load() } catch (error) { onError(errorMessage(error)) } }
  const remove = async (topic: Topic) => { if (!window.confirm(`Delete topic "${topic.name}"?`)) return; try { await api.deleteTopic(topic.id); await load() } catch (error) { onError(errorMessage(error)) } }

  return <Stack spacing={3}>
    <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2} sx={{ justifyContent: 'space-between', alignItems: { sm: 'center' } }}><Box><Typography variant="h4" sx={{ fontWeight: 700 }}>Discussion topics</Typography><Typography color="text.secondary">Browse SEP advice by category or create a community topic.</Typography></Box>{user && <Button variant="contained" startIcon={<AddIcon />} onClick={() => setShowForm(!showForm)}>New topic</Button>}</Stack>
    {showForm && <Paper variant="outlined" sx={{ p: 3 }}><Stack component="form" spacing={2} onSubmit={create}><Typography variant="h6">Create community topic</Typography><TextField label="Name" value={name} onChange={(event) => setName(event.target.value)} required /><TextField label="Description" multiline minRows={3} value={description} onChange={(event) => setDescription(event.target.value)} /><Stack direction="row" spacing={1}><Button variant="contained" type="submit">Create</Button><Button onClick={() => setShowForm(false)}>Cancel</Button></Stack></Stack></Paper>}
    <Box sx={{ display: 'grid', gridTemplateColumns: { xs: '1fr', sm: 'repeat(2, 1fr)' }, gap: 2 }}>{topics.map((topic) => <Card variant="outlined" key={topic.id} sx={{ display: 'flex', flexDirection: 'column' }}><CardContent sx={{ flexGrow: 1 }}><Stack direction="row" spacing={1} sx={{ justifyContent: 'space-between', alignItems: 'flex-start' }}><Typography variant="h6" sx={{ fontWeight: 700 }}>{topic.name}</Typography><Chip size="small" label={topic.is_system ? 'System' : 'Community'} color={topic.is_system ? 'primary' : 'default'} variant="outlined" /></Stack><Typography color="text.secondary" sx={{ mt: 1 }}>{topic.description}</Typography></CardContent><CardActions><Button onClick={() => onOpen(topic)}>View discussions</Button>{user?.id === topic.created_by && !topic.is_system && <><IconButton aria-label="Edit topic" size="small" onClick={() => void edit(topic)}><EditOutlinedIcon /></IconButton><IconButton aria-label="Delete topic" size="small" color="error" onClick={() => void remove(topic)}><DeleteOutlineIcon /></IconButton></>}</CardActions></Card>)}</Box>
  </Stack>
}

function TopicPage({ topic, user, onBack, onOpenPost, onError }: { topic: Topic; user: User | null; onBack: () => void; onOpenPost: (id: number) => void; onError: ErrorHandler }) {
  const [allPosts, setAllPosts] = useState<Post[]>([])
  const [showForm, setShowForm] = useState(false)
  const [facultyFilter, setFacultyFilter] = useState('')
  const [universityFilter, setUniversityFilter] = useState('')
  const [title, setTitle] = useState(''); const [content, setContent] = useState(''); const [faculty, setFaculty] = useState('SOC'); const [university, setUniversity] = useState('')
  const load = useCallback(async () => { try { setAllPosts(await api.posts(topic.id)) } catch (error) { onError(errorMessage(error)) } }, [onError, topic.id])
  useEffect(() => { let active = true; api.posts(topic.id).then((items) => { if (active) setAllPosts(items) }).catch((error: unknown) => onError(errorMessage(error))); return () => { active = false } }, [onError, topic.id])
  // Partner-university filters are derived from real posts instead of free text.
  const partnerUniversities = useMemo(() => Array.from(new Set(allPosts.map((post) => post.partner_university).filter((value): value is string => Boolean(value)))).sort((a, b) => a.localeCompare(b)), [allPosts])
  const posts = useMemo(() => allPosts.filter((post) => (!facultyFilter || post.faculty === facultyFilter) && (!universityFilter || post.partner_university === universityFilter)), [allPosts, facultyFilter, universityFilter])
  const create = async (event: FormEvent) => { event.preventDefault(); try { await api.createPost(topic.id, { title, content, faculty, partner_university: university || null }); setTitle(''); setContent(''); setUniversity(''); setShowForm(false); await load() } catch (error) { onError(errorMessage(error)) } }

  return <Stack spacing={3}><Box><Button startIcon={<ArrowBackIcon />} onClick={onBack}>All topics</Button><Stack direction={{ xs: 'column', sm: 'row' }} spacing={2} sx={{ mt: 1, justifyContent: 'space-between', alignItems: { sm: 'center' } }}><Box><Typography variant="h4" sx={{ fontWeight: 700 }}>{topic.name}</Typography><Typography color="text.secondary">{topic.description}</Typography></Box>{user && <Button variant="contained" startIcon={<AddIcon />} onClick={() => setShowForm(!showForm)}>Start a discussion</Button>}</Stack></Box>
    {showForm && <Paper variant="outlined" sx={{ p: 3 }}><Stack component="form" spacing={2} onSubmit={create}><Typography variant="h6">New discussion</Typography><TextField label="Title" value={title} onChange={(event) => setTitle(event.target.value)} required /><TextField label="Content" multiline minRows={5} value={content} onChange={(event) => setContent(event.target.value)} required /><Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}><FormControl fullWidth><InputLabel>NUS faculty / school</InputLabel><Select label="NUS faculty / school" value={faculty} onChange={(event) => setFaculty(event.target.value)}>{NUS_FACULTIES.map(([value, label]) => <MenuItem key={value} value={value}>{label} ({value})</MenuItem>)}</Select></FormControl><TextField fullWidth label="Partner university (optional)" value={university} onChange={(event) => setUniversity(event.target.value)} /></Stack><Stack direction="row" spacing={1}><Button variant="contained" type="submit">Publish</Button><Button onClick={() => setShowForm(false)}>Cancel</Button></Stack></Stack></Paper>}
    <Paper variant="outlined" sx={{ p: 2 }}><Stack spacing={2}><Stack direction={{ xs: 'column', sm: 'row' }} spacing={2} sx={{ alignItems: { sm: 'center' } }}><SearchIcon color="action" /><FormControl size="small" sx={{ minWidth: 280 }}><InputLabel>NUS faculty / school</InputLabel><Select label="NUS faculty / school" value={facultyFilter} onChange={(event) => setFacultyFilter(event.target.value)}><MenuItem value="">All faculties and schools</MenuItem>{NUS_FACULTIES.map(([value, label]) => <MenuItem key={value} value={value}>{label} ({value})</MenuItem>)}</Select></FormControl><Button onClick={() => { setFacultyFilter(''); setUniversityFilter('') }}>Clear filters</Button></Stack><Box><Typography variant="body2" color="text.secondary" sx={{ mb: 1 }}>Partner university</Typography><Stack direction="row" spacing={1} useFlexGap sx={{ flexWrap: 'wrap' }}><Chip label="All" clickable color={universityFilter === '' ? 'primary' : 'default'} onClick={() => setUniversityFilter('')} />{partnerUniversities.map((name) => <Chip key={name} label={name} clickable variant={universityFilter === name ? 'filled' : 'outlined'} color={universityFilter === name ? 'primary' : 'default'} onClick={() => setUniversityFilter(name)} />)}</Stack>{partnerUniversities.length === 0 && <Typography variant="caption" color="text.secondary">No partner university tags have been added to this topic yet.</Typography>}</Box></Stack></Paper>
    <Stack spacing={2}>{posts.map((post) => <Card variant="outlined" key={post.id} sx={{ cursor: 'pointer' }} onClick={() => onOpenPost(post.id)}><CardContent><Typography variant="h6" sx={{ fontWeight: 700 }}>{post.title}</Typography><Typography color="text.secondary" sx={{ my: 1 }}>{post.content}</Typography><Stack direction="row" spacing={1}><Chip size="small" label={post.faculty} />{post.partner_university && <Chip size="small" label={post.partner_university} variant="outlined" />}</Stack></CardContent></Card>)}{posts.length === 0 && <Paper variant="outlined" sx={{ p: 4, textAlign: 'center' }}><Typography color="text.secondary">No discussions match these filters.</Typography></Paper>}</Stack>
  </Stack>
}

function PostPage({ postID, topic, user, onBack, onDeleted, onError }: { postID: number; topic: Topic; user: User | null; onBack: () => void; onDeleted: () => void; onError: ErrorHandler }) {
  const [post, setPost] = useState<Post | null>(null); const [comments, setComments] = useState<Comment[]>([]); const [content, setContent] = useState('')
  const load = useCallback(async () => { try { const [nextPost, nextComments] = await Promise.all([api.post(postID), api.comments(postID)]); setPost(nextPost); setComments(nextComments) } catch (error) { onError(errorMessage(error)) } }, [onError, postID])
  useEffect(() => { let active = true; Promise.all([api.post(postID), api.comments(postID)]).then(([nextPost, nextComments]) => { if (active) { setPost(nextPost); setComments(nextComments) } }).catch((error: unknown) => onError(errorMessage(error))); return () => { active = false } }, [onError, postID])
  const createComment = async (event: FormEvent) => { event.preventDefault(); try { await api.createComment(postID, content); setContent(''); await load() } catch (error) { onError(errorMessage(error)) } }
  const editPost = async () => { if (!post) return; const title = window.prompt('Title', post.title); if (title === null) return; const body = window.prompt('Content', post.content); if (body === null) return; try { await api.updatePost(post.id, { title, content: body, faculty: post.faculty, partner_university: post.partner_university }); await load() } catch (error) { onError(errorMessage(error)) } }
  const deletePost = async () => { if (!post || !window.confirm('Delete this post and its comments?')) return; try { await api.deletePost(post.id); onDeleted() } catch (error) { onError(errorMessage(error)) } }
  const editComment = async (comment: Comment) => { const value = window.prompt('Comment', comment.content); if (value === null) return; try { await api.updateComment(comment.id, value); await load() } catch (error) { onError(errorMessage(error)) } }
  const deleteComment = async (comment: Comment) => { if (!window.confirm('Delete this comment?')) return; try { await api.deleteComment(comment.id); await load() } catch (error) { onError(errorMessage(error)) } }

  if (!post) return <Paper variant="outlined" sx={{ p: 4 }}><Typography>Loading discussion...</Typography></Paper>
  return <Stack spacing={3}><Button startIcon={<ArrowBackIcon />} onClick={onBack} sx={{ alignSelf: 'flex-start' }}>Back to {topic.name}</Button><Paper variant="outlined" sx={{ p: 3 }}><Stack direction="row" sx={{ justifyContent: 'space-between', alignItems: 'flex-start' }}><Box><Typography variant="h4" sx={{ fontWeight: 700 }}>{post.title}</Typography><Stack direction="row" spacing={1} sx={{ mt: 1 }}><Chip size="small" label={post.faculty} />{post.partner_university && <Chip size="small" label={post.partner_university} variant="outlined" />}</Stack></Box>{user?.id === post.user_id && <Stack direction="row"><IconButton aria-label="Edit post" onClick={() => void editPost()}><EditOutlinedIcon /></IconButton><IconButton aria-label="Delete post" color="error" onClick={() => void deletePost()}><DeleteOutlineIcon /></IconButton></Stack>}</Stack><Divider sx={{ my: 3 }} /><Typography sx={{ whiteSpace: 'pre-wrap' }}>{post.content}</Typography></Paper>
    <Box><Typography variant="h5" sx={{ mb: 2, fontWeight: 700 }}>Comments ({comments.length})</Typography><Stack spacing={1.5}>{comments.map((comment) => <Paper variant="outlined" sx={{ p: 2 }} key={comment.id}><Stack direction="row" sx={{ justifyContent: 'space-between' }}><Box><Typography sx={{ whiteSpace: 'pre-wrap' }}>{comment.content}</Typography><Typography variant="caption" color="text.secondary">User #{comment.user_id}</Typography></Box>{user?.id === comment.user_id && <Stack direction="row"><IconButton size="small" aria-label="Edit comment" onClick={() => void editComment(comment)}><EditOutlinedIcon fontSize="small" /></IconButton><IconButton size="small" aria-label="Delete comment" color="error" onClick={() => void deleteComment(comment)}><DeleteOutlineIcon fontSize="small" /></IconButton></Stack>}</Stack></Paper>)}{comments.length === 0 && <Typography color="text.secondary">No comments yet.</Typography>}</Stack></Box>
    {user ? <Paper variant="outlined" sx={{ p: 3 }}><Stack component="form" spacing={2} onSubmit={createComment}><Typography variant="h6">Join the discussion</Typography><TextField multiline minRows={3} label="Your comment" value={content} onChange={(event) => setContent(event.target.value)} required /><Button variant="contained" type="submit" sx={{ alignSelf: 'flex-start' }}>Post comment</Button></Stack></Paper> : <Alert severity="info">Log in to comment on this discussion.</Alert>}
  </Stack>
}

export default App
