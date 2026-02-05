import { Component, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { ReactiveFormsModule, FormBuilder, FormGroup, Validators } from '@angular/forms';
import { HttpClient } from '@angular/common/http';
import { Router } from '@angular/router';
import { SecurityService } from '../../services/security';

@Component({
  selector: 'app-login',
  standalone: true,
  imports: [CommonModule, ReactiveFormsModule],
  templateUrl: './login.html',
  styleUrl: './login.scss'
})
export class LoginComponent implements OnInit {
  loginForm: FormGroup;
  errorMessage: string = '';
  isLoading: boolean = false;

  constructor(
    private fb: FormBuilder,
    private http: HttpClient,
    private router: Router,
    private security: SecurityService
  ) {
    this.loginForm = this.fb.group({
      username: ['', Validators.required],
      password: ['', Validators.required]
    });
  }

  ngOnInit() {
    localStorage.clear(); // Limpiamos todo al entrar
  }

  onSubmit() {
    if (this.loginForm.invalid) return;

    this.isLoading = true;
    const encryptedData = this.security.encrypt(JSON.stringify(this.loginForm.value));

    this.http.post<any>('http://localhost:8080/api/login', { data: encryptedData })
      .subscribe({
        next: (response) => {
          try {
            const user = JSON.parse(this.security.decrypt(response.data));
            
            // GUARDADO EN LOCALSTORAGE
            localStorage.setItem('user_session', JSON.stringify(user));
            if (user.id) localStorage.setItem('user_id', user.id);
            if (user.role) localStorage.setItem('user_role', user.role);

            this.router.navigate(['/products']);
          } catch (e) {
            this.errorMessage = 'Error procesando respuesta';
            this.isLoading = false;
          }
        },
        error: () => {
          this.errorMessage = 'Usuario o contraseña incorrectos';
          this.isLoading = false;
        }
      });
  }
}