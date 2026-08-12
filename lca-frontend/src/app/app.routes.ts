import { Routes } from '@angular/router';
import { Login } from './pages/login/login';
import { LayoutComponent } from './shared/layout/layout';
import { Dashboard } from './pages/dashboard/dashboard';
import { LciInput } from './pages/lci-input/lci-input';
import { EmissionFactors } from './pages/emission-factors/emission-factors';
import { authGuard } from './core/guards/auth.guard';
import { Register } from './pages/register/register';
import { SettingsComponent } from './pages/settings/settings';

export const routes: Routes = [
  { path: 'login', component: Login },
  { path: 'register', component: Register },
  {
    path: '',
    component: LayoutComponent,
    canActivate: [authGuard],
    children: [
      { path: 'dashboard', component: Dashboard },
      { path: 'lci-input', component: LciInput },
      { path: 'emission-factors', component: EmissionFactors },
      { path: 'settings', component: SettingsComponent },
      { path: '', redirectTo: 'dashboard', pathMatch: 'full' }
    ]
  },
  { path: '**', redirectTo: 'login' }
];
