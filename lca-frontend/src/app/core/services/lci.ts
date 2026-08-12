import { Injectable, inject } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { environment } from '../../../environments/environment';

export interface Project {
  id?: number;
  name: string;
  description: string;
  created_at?: string;
  items?: LCIItem[];
}

export interface LCIItem {
  id?: number;
  quantity: number;
  emission_factor_id?: number;
  emission_factor?: any;
}

export interface ImpactResult {
  total_emission: number;
  items_count: number;
  breakdown: any;
}

@Injectable({
  providedIn: 'root'
})
export class LciService {
  private http = inject(HttpClient);
  private apiUrl = `${environment.apiUrl}/projects`;

  getProjects() {
    return this.http.get<Project[]>(this.apiUrl);
  }

  createProject(name: string, description: string) {
    return this.http.post<Project>(this.apiUrl, { name, description });
  }

  addItem(projectId: number, efId: number, quantity: number) {
    return this.http.post<LCIItem>(`${this.apiUrl}/${projectId}/items`, {
      emission_factor_id: efId,
      quantity
    });
  }

  calculateImpact(projectId: number) {
    return this.http.get<{project_id: number, total_emission: number, unit: string}>(`${this.apiUrl}/${projectId}/calculate`);
  }

  updateProject(projectId: number, name: string, description: string) {
    return this.http.put<Project>(`${this.apiUrl}/${projectId}`, { name, description });
  }

  deleteProject(projectId: number) {
    return this.http.delete(`${this.apiUrl}/${projectId}`);
  }

  updateItem(projectId: number, itemId: number, quantity: number) {
    return this.http.put<LCIItem>(`${this.apiUrl}/${projectId}/items/${itemId}`, { quantity });
  }

  deleteItem(projectId: number, itemId: number) {
    return this.http.delete(`${this.apiUrl}/${projectId}/items/${itemId}`);
  }
}
