import { Routes } from '@angular/router';
import { LoginComponent } from './components/login/login';
// Importamos componentes
import { UsersComponent } from './components/users/users';
import { ProductsComponent } from './components/products/products';

export const routes: Routes = [
    { path: '', redirectTo: 'login', pathMatch: 'full' },
    { path: 'login', component: LoginComponent },
    { path: 'products', component: ProductsComponent },
    { path: 'users', component: UsersComponent }
];