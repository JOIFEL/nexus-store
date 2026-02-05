export interface User {
    id?: string;
    full_name: string;
    username: string;
    password?: string; // Opcional (solo para crear/editar)
    role: string;
    created_at?: string;
}