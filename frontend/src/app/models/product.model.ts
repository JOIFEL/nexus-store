export interface Product {
    id?: string;          // Opcional porque al crear no tiene ID aún
    name: string;
    description: string;
    price: number;
    stock: number;
    created_at?: string;
    updated_at?: string;
    created_by?: string;
}