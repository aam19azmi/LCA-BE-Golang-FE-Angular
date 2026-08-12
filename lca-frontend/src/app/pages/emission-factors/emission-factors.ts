import { Component, OnInit, inject } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormBuilder, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';
import { EmissionFactorService, EmissionFactor } from '../../core/services/emission-factor';
import { AuthService } from '../../core/services/auth.service';

@Component({
  selector: 'app-emission-factors',
  standalone: true,
  imports: [CommonModule, ReactiveFormsModule],
  templateUrl: './emission-factors.html',
})
export class EmissionFactors implements OnInit {
  private efService = inject(EmissionFactorService);
  private fb = inject(FormBuilder);
  private authService = inject(AuthService);
  
  factors: EmissionFactor[] = [];
  isLoading = true;
  showModal = false;
  isSubmitting = false;
  isAdmin = false;
  editingFactorId: number | null = null;
  
  factorForm: FormGroup = this.fb.group({
    name: ['', Validators.required],
    category: ['', Validators.required],
    value: [0, [Validators.required, Validators.min(0)]],
    unit: ['', Validators.required],
    source: ['', Validators.required]
  });

  ngOnInit() {
    this.authService.currentUser$.subscribe(user => {
      this.isAdmin = user?.role === 'admin';
    });
    this.loadFactors();
  }

  loadFactors() {
    this.isLoading = true;
    this.efService.getFactors().subscribe({
      next: (data) => {
        this.factors = data || [];
        this.isLoading = false;
      },
      error: (err) => {
        console.error(err);
        this.isLoading = false;
      }
    });
  }

  openModal(factor?: EmissionFactor) {
    if (factor) {
      this.editingFactorId = factor.id!;
      this.factorForm.patchValue(factor);
    } else {
      this.editingFactorId = null;
      this.factorForm.reset({ value: 0 });
    }
    this.showModal = true;
  }

  closeModal() {
    this.showModal = false;
    this.editingFactorId = null;
  }

  onSubmit() {
    if (this.factorForm.invalid) return;
    
    this.isSubmitting = true;
    
    if (this.editingFactorId) {
      this.efService.updateFactor(this.editingFactorId, this.factorForm.value).subscribe({
        next: () => {
          this.isSubmitting = false;
          this.closeModal();
          this.loadFactors();
        },
        error: (err) => {
          console.error(err);
          this.isSubmitting = false;
        }
      });
    } else {
      this.efService.createFactor(this.factorForm.value).subscribe({
        next: () => {
          this.isSubmitting = false;
          this.closeModal();
          this.loadFactors();
        },
        error: (err) => {
          console.error(err);
          this.isSubmitting = false;
        }
      });
    }
  }

  showImportModal = false;
  selectedFile: File | null = null;
  isUploading = false;
  importError = '';

  showDeleteModal = false;
  deletingFactorId: number | null = null;

  confirmDelete(id: number) {
    this.deletingFactorId = id;
    this.showDeleteModal = true;
  }

  cancelDelete() {
    this.showDeleteModal = false;
    this.deletingFactorId = null;
  }

  deleteFactor() {
    if (this.deletingFactorId) {
      this.efService.deleteFactor(this.deletingFactorId).subscribe({
        next: () => {
          this.showDeleteModal = false;
          this.deletingFactorId = null;
          this.loadFactors();
        },
        error: (err) => console.error(err)
      });
    }
  }

  exportCSV() {
    this.efService.exportCSV().subscribe(blob => {
      const url = window.URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = 'emission_factors.csv';
      a.click();
      window.URL.revokeObjectURL(url);
    });
  }

  openImportModal() {
    this.showImportModal = true;
    this.importError = '';
    this.selectedFile = null;
  }

  closeImportModal() {
    this.showImportModal = false;
    this.selectedFile = null;
    this.importError = '';
  }

  onFileSelected(event: any) {
    const file = event.target.files[0];
    if (file) {
      if (!file.name.endsWith('.csv')) {
        this.importError = 'Please select a valid CSV file.';
        this.selectedFile = null;
      } else {
        this.importError = '';
        this.selectedFile = file;
      }
    }
  }

  importCSV() {
    if (!this.selectedFile) return;
    
    this.isUploading = true;
    this.importError = '';
    
    this.efService.importCSV(this.selectedFile).subscribe({
      next: (res) => {
        this.isUploading = false;
        this.closeImportModal();
        this.loadFactors();
      },
      error: (err) => {
        this.isUploading = false;
        this.importError = err.error?.error || 'Failed to import CSV';
      }
    });
  }
}
