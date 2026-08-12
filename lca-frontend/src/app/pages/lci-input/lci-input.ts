import { Component, OnInit, inject } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { LciService, Project, LCIItem } from '../../core/services/lci';
import { EmissionFactorService, EmissionFactor } from '../../core/services/emission-factor';

@Component({
  selector: 'app-lci-input',
  standalone: true,
  imports: [CommonModule, ReactiveFormsModule],
  templateUrl: './lci-input.html',
})
export class LciInput implements OnInit {
  private fb = inject(FormBuilder);
  private lciService = inject(LciService);
  private efService = inject(EmissionFactorService);

  projects: Project[] = [];
  factors: EmissionFactor[] = [];
  activeProject: Project | null = null;
  impactResult: { total_emission: number, unit: string } | null = null;
  isCalculating = false;

  projectForm = this.fb.group({
    name: ['', Validators.required],
    description: ['']
  });

  itemForm = this.fb.group({
    emission_factor_id: ['', Validators.required],
    quantity: ['', [Validators.required, Validators.min(0)]]
  });

  isProjectSubmitting = false;
  isItemSubmitting = false;
  showItemForm = false;

  editingProjectId: number | null = null;
  editingItemId: number | null = null;

  itemToDelete: LCIItem | null = null;
  projectToDelete: Project | null = null;
  showDeleteModal = false;

  ngOnInit() {
    this.loadProjects();
    this.efService.getFactors().subscribe(res => this.factors = res);
  }

  loadProjects() {
    this.lciService.getProjects().subscribe(res => {
      this.projects = res || [];
      if (this.projects.length > 0 && !this.activeProject) {
        this.selectProject(this.projects[this.projects.length - 1]);
      } else if (this.activeProject) {
        const found = this.projects.find(p => p.id === this.activeProject!.id);
        if (found) {
          this.activeProject = found;
          this.fetchImpact(this.activeProject.id!);
        } else {
          this.selectProject(this.projects[0]);
        }
      }
    });
  }

  selectProject(p: Project) {
    this.activeProject = p;
    if (p.id) this.fetchImpact(p.id);
  }

  fetchImpact(projectId: number) {
    this.isCalculating = true;
    this.lciService.calculateImpact(projectId).subscribe({
      next: (res) => {
        this.impactResult = res;
        this.isCalculating = false;
      },
      error: () => {
        this.impactResult = null;
        this.isCalculating = false;
      }
    });
  }

  createProject() {
    if (this.projectForm.valid) {
      this.isProjectSubmitting = true;
      const { name, description } = this.projectForm.value;
      if (this.editingProjectId) {
        this.lciService.updateProject(this.editingProjectId, name!, description!).subscribe({
          next: () => {
            this.loadProjects();
            this.resetProjectForm();
          },
          error: () => this.isProjectSubmitting = false
        });
      } else {
        this.lciService.createProject(name!, description!).subscribe({
          next: () => {
            this.loadProjects();
            this.resetProjectForm();
          },
          error: () => this.isProjectSubmitting = false
        });
      }
    }
  }

  editProject(p: Project) {
    this.editingProjectId = p.id!;
    this.projectForm.patchValue({
      name: p.name,
      description: p.description
    });
  }

  promptDeleteProject(p: Project) {
    this.projectToDelete = p;
    this.showDeleteModal = true;
  }

  confirmDeleteProject() {
    if (this.projectToDelete) {
      this.lciService.deleteProject(this.projectToDelete.id!).subscribe(() => {
        if (this.activeProject?.id === this.projectToDelete?.id) {
          this.activeProject = null;
          this.impactResult = null;
        }
        this.loadProjects();
        this.closeDeleteModal();
      });
    }
  }

  resetProjectForm() {
    this.projectForm.reset();
    this.editingProjectId = null;
    this.isProjectSubmitting = false;
  }

  addItem() {
    if (this.itemForm.valid && this.activeProject && this.activeProject.id) {
      this.isItemSubmitting = true;
      const { emission_factor_id, quantity } = this.itemForm.value;
      if (this.editingItemId) {
        this.lciService.updateItem(this.activeProject.id, this.editingItemId, Number(quantity)).subscribe({
          next: () => {
            this.loadProjects();
            this.resetItemForm();
          },
          error: () => this.isItemSubmitting = false
        });
      } else {
        this.lciService.addItem(this.activeProject.id, Number(emission_factor_id), Number(quantity)).subscribe({
          next: () => {
            this.loadProjects();
            this.resetItemForm();
          },
          error: () => this.isItemSubmitting = false
        });
      }
    }
  }

  editItem(item: LCIItem) {
    this.editingItemId = item.id!;
    this.itemForm.patchValue({
      emission_factor_id: item.emission_factor_id?.toString() || item.emission_factor?.id?.toString(),
      quantity: item.quantity?.toString()
    });
    this.showItemForm = true;
  }

  promptDeleteItem(item: LCIItem) {
    this.itemToDelete = item;
    this.showDeleteModal = true;
  }

  confirmDeleteItem() {
    if (this.itemToDelete && this.activeProject) {
      this.lciService.deleteItem(this.activeProject.id!, this.itemToDelete.id!).subscribe(() => {
        this.loadProjects();
        this.closeDeleteModal();
      });
    }
  }

  closeDeleteModal() {
    this.showDeleteModal = false;
    this.itemToDelete = null;
    this.projectToDelete = null;
  }

  resetItemForm() {
    this.itemForm.reset();
    this.editingItemId = null;
    this.showItemForm = false;
    this.isItemSubmitting = false;
  }
}
