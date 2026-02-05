import { Component, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { ReactiveFormsModule, FormBuilder, FormGroup, Validators } from '@angular/forms';
import { ProductService } from '../../services/product.service';
import { Product } from '../../models/product.model';
import { Router, RouterModule } from '@angular/router';

@Component({
  selector: 'app-products',
  standalone: true,
  imports: [CommonModule, ReactiveFormsModule, RouterModule],
  templateUrl: './products.html',
  styleUrl: './products.scss'
})
export class ProductsComponent implements OnInit {
  products: Product[] = [];
  productForm: FormGroup;
  isEditing: boolean = false;
  currentProductId: string | null = null;
  isLoading: boolean = false;
  isAdmin: boolean = false;

  constructor(
    private productService: ProductService,
    private fb: FormBuilder,
    private router: Router
  ) {
    this.productForm = this.fb.group({
      name: ['', Validators.required],
      description: [''],
      price: [0, [Validators.required, Validators.min(0)]],
      stock: [0, [Validators.required, Validators.min(0)]]
    });
  }

  ngOnInit(): void {
    this.checkRole();
    this.loadProducts();
  }

  checkRole() {
    const role = localStorage.getItem('user_role') || '';
    this.isAdmin = role.toLowerCase() === 'admin';
  }

  loadProducts() {
    this.isLoading = true;
    this.productService.getProducts().subscribe({
      next: (data) => {
        this.products = data || []; 
        this.isLoading = false;
      },
      error: () => this.isLoading = false
    });
  }

  onSubmit() {
    if (this.productForm.invalid) return;

    const productData: Product = this.productForm.value;
    const userId = localStorage.getItem('user_id');
    productData.created_by = userId || ''; 

    const request = (this.isEditing && this.currentProductId)
      ? this.productService.updateProduct(this.currentProductId, productData)
      : this.productService.createProduct(productData);

    request.subscribe({
      next: () => {
        // Recargar la página
        window.location.reload();
      },
      error: (err) => {
        console.error(err);
        alert('Error al guardar. Revisa la consola.');
      }
    });
  }

  onEdit(product: Product) {
    this.isEditing = true;
    this.currentProductId = product.id!;
    this.productForm.patchValue(product);
  }

  onDelete(id: string) {
    if (confirm('¿Eliminar producto?')) {
      this.productService.deleteProduct(id).subscribe({
        next: () => {
             // Recargar la página
             window.location.reload();
        },
        error: () => alert('Error al eliminar')
      });
    }
  }

  resetForm() {
    this.isEditing = false;
    this.currentProductId = null;
    this.productForm.reset({ price: 0, stock: 0 });
  }

  logout() {
    localStorage.clear();
    this.router.navigate(['/login']);
  }
}