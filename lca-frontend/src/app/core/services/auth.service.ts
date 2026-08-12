import { Injectable, inject } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { BehaviorSubject, tap, Observable, of, catchError } from 'rxjs';
import { environment } from '../../../environments/environment';

export interface User {
  id: number;
  name: string;
  email: string;
  role: string;
  created_at: string;
}

@Injectable({
  providedIn: 'root'
})
export class AuthService {
  private http = inject(HttpClient);
  private apiUrl = `${environment.apiUrl}/auth`;
  
  private currentUserSubject = new BehaviorSubject<User | null>(null);
  public currentUser$ = this.currentUserSubject.asObservable();

  private readonly TOKEN_KEY = 'lca_auth_token';

  constructor() {
    this.loadUserFromToken();
  }

  public get currentUserValue(): User | null {
    return this.currentUserSubject.value;
  }

  public getToken(): string | null {
    return localStorage.getItem(this.TOKEN_KEY);
  }

  public setToken(token: string) {
    localStorage.setItem(this.TOKEN_KEY, token);
  }

  private removeToken() {
    localStorage.removeItem(this.TOKEN_KEY);
  }

  login(email: string, password: string): Observable<any> {
    return this.http.post<{message: string, token: string}>(`${this.apiUrl}/login`, { email, password }).pipe(
      tap(response => {
        this.setToken(response.token);
        this.loadUserFromToken();
      })
    );
  }

  register(name: string, email: string, password: string): Observable<any> {
    return this.http.post(`${this.apiUrl}/register`, { name, email, password });
  }

  logout() {
    this.removeToken();
    this.currentUserSubject.next(null);
  }

  public loadUserFromToken() {
    const token = this.getToken();
    if (token) {
      this.http.get<User>(`${environment.apiUrl}/users/me`).pipe(
        catchError(err => {
          this.logout();
          return of(null);
        })
      ).subscribe(user => {
        if (user) {
          this.currentUserSubject.next(user);
        }
      });
    } else {
      this.currentUserSubject.next(null);
    }
  }
}
