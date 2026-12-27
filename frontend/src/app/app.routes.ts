import { Routes } from '@angular/router';

export const routes: Routes = [
  { path: '', redirectTo: 'guias', pathMatch: 'full' },
  {
    path: 'guias',
    loadComponent: () => import('./features/guias/guias').then((m) => m.Guias),
  },
  {
    path: 'configuracoes',
    loadComponent: () =>
      import('./features/configuracoes/configuracoes').then((m) => m.Configuracoes),
  },
  {
    path: 'historico',
    loadComponent: () => import('./features/historico/historico').then((m) => m.Historico),
  },
  { path: '**', redirectTo: 'guias' },
];
