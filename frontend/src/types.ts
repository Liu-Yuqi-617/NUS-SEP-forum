export interface User { id: number; username: string; created_at: string; updated_at: string }
export interface Topic { id: number; name: string; description: string; created_by: number | null; is_system: boolean; created_at: string; updated_at: string }
export interface Post { id: number; topic_id: number; user_id: number; title: string; content: string; faculty: string; partner_university: string | null; created_at: string; updated_at: string }
export interface Comment { id: number; post_id: number; user_id: number; content: string; created_at: string; updated_at: string }
export interface AuthResponse { user: User; token: string }
