import { Component, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { ReactiveFormsModule, FormBuilder, FormGroup, Validators } from '@angular/forms';
import { UserService } from '../../services/user.service';
import { User } from '../../models/user.model';
import { Router, RouterModule } from '@angular/router';

@Component({
  selector: 'app-users',
  standalone: true,
  imports: [CommonModule, ReactiveFormsModule, RouterModule],
  templateUrl: './users.html',
  styleUrl: './users.scss'
})
export class UsersComponent implements OnInit {
  users: User[] = [];
  userForm: FormGroup;
  isEditing: boolean = false;
  currentUserId: string | null = null;

  constructor(
    private userService: UserService, 
    private fb: FormBuilder, 
    private router: Router
  ) {
    this.userForm = this.fb.group({
      full_name: ['', Validators.required],
      username: ['', Validators.required],
      password: ['', Validators.required], 
      role: ['user', Validators.required]
    });
  }

  ngOnInit(): void {
    this.loadUsers();
  }

  loadUsers() {
    this.userService.getUsers().subscribe(data => this.users = data);
  }

  onSubmit() {
    if (this.userForm.invalid && !this.isEditing) return;

    const userData = this.userForm.value;

    const request = (this.isEditing && this.currentUserId)
      ? this.userService.updateUser(this.currentUserId, userData)
      : this.userService.createUser(userData);

    request.subscribe({
      next: () => {
        // Recargar la página
        window.location.reload(); 
      },
      error: (e) => alert('Error: ' + e.message)
    });
  }

  onEdit(user: User) {
    this.isEditing = true;
    this.currentUserId = user.id!;
    this.userForm.patchValue({
        full_name: user.full_name,
        username: user.username,
        role: user.role,
        password: ''
    });
    this.userForm.get('password')?.removeValidators(Validators.required);
    this.userForm.get('password')?.updateValueAndValidity();
  }

  onDelete(id: string) {
    if(confirm('¿Borrar usuario definitivamente?')) {
      this.userService.deleteUser(id).subscribe({
        next: () => {
          // Recargar la página
          window.location.reload();
        },
        error: (e) => alert('Error al borrar')
      });
    }
  }

  resetForm() {
    this.isEditing = false;
    this.currentUserId = null;
    this.userForm.reset({ role: 'user' });
  }

  // FUNCIÓN SALIR
  logout() {
    localStorage.clear();
    this.router.navigate(['/login']);
  }
}