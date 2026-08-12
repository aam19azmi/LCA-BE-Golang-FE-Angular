import { Injectable, inject } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { environment } from '../../../environments/environment';

export interface EmissionFactor {
  id?: number;
  name: string;
  category: string;
  value: number;
  unit: string;
  source: string;
}

@Injectable({
  providedIn: 'root'
})
export class EmissionFactorService {
  private http = inject(HttpClient);
  private apiUrl = `${environment.apiUrl}/emission-factors`;

  getFactors() {
    return this.http.get<EmissionFactor[]>(this.apiUrl);
  }

  createFactor(factor: Partial<EmissionFactor>) {
    return this.http.post<EmissionFactor>(this.apiUrl, factor);
  }

  updateFactor(id: number, factor: Partial<EmissionFactor>) {
    return this.http.put<EmissionFactor>(`${this.apiUrl}/${id}`, factor);
  }

  deleteFactor(id: number) {
    return this.http.delete(`${this.apiUrl}/${id}`);
  }

  exportCSV() {
    return this.http.get(`${this.apiUrl}/export/csv`, { responseType: 'blob' });
  }

  importCSV(file: File) {
    const formData = new FormData();
    formData.append('file', file);
    return this.http.post<{message: string}>(`${this.apiUrl}/import/csv`, formData);
  }
}
