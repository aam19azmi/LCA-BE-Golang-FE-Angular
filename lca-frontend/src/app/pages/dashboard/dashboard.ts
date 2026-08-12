import { Component, OnInit, inject } from '@angular/core';
import { CommonModule } from '@angular/common';
import { RouterModule } from '@angular/router';
import { LciService, Project } from '../../core/services/lci';

@Component({
  selector: 'app-dashboard',
  standalone: true,
  imports: [CommonModule, RouterModule],
  templateUrl: './dashboard.html',
})
export class Dashboard implements OnInit {
  private lciService = inject(LciService);
  
  projects: Project[] = [];
  allProjects: Project[] = []; // Store all for filtering
  totalEmissions = 0;
  totalItems = 0;
  isLoading = true;
  chartData: { label: string, height: number, value: number }[] = [];
  
  filterOptions = ['All Time', 'This Quarter', 'This Year'];
  selectedFilter = 'This Quarter';
  showFilterDropdown = false;

  ngOnInit() {
    this.lciService.getProjects().subscribe({
      next: (data) => {
        this.allProjects = data || [];
        this.applyFilter();
        this.isLoading = false;
      },
      error: (err) => {
        console.error(err);
        this.isLoading = false;
      }
    });
  }

  toggleFilterDropdown() {
    this.showFilterDropdown = !this.showFilterDropdown;
  }

  selectFilter(filter: string) {
    this.selectedFilter = filter;
    this.showFilterDropdown = false;
    this.applyFilter();
  }

  applyFilter() {
    let filtered = [...this.allProjects];
    const now = new Date();
    
    if (this.selectedFilter === 'This Year') {
      const startOfYear = new Date(now.getFullYear(), 0, 1);
      filtered = filtered.filter(p => p.created_at && new Date(p.created_at) >= startOfYear);
    } else if (this.selectedFilter === 'This Quarter') {
      const currentQuarter = Math.floor(now.getMonth() / 3);
      const startOfQuarter = new Date(now.getFullYear(), currentQuarter * 3, 1);
      filtered = filtered.filter(p => p.created_at && new Date(p.created_at) >= startOfQuarter);
    }

    this.projects = filtered;
    this.calculateMetrics();
  }

  calculateMetrics() {
    this.totalEmissions = 0;
    this.totalItems = 0;
    let maxEmission = 0;
    const projectEmissions: { label: string, value: number }[] = [];
    
    if (this.projects.length > 0) {
      this.projects.forEach(p => {
        let pEmission = 0;
        if (p.items) {
          this.totalItems += p.items.length;
          p.items.forEach(item => {
            if (item.emission_factor) {
              const val = item.quantity * item.emission_factor.value;
              this.totalEmissions += val;
              pEmission += val;
            }
          });
        }
        if (pEmission > maxEmission) maxEmission = pEmission;
        projectEmissions.push({ label: p.name.substring(0, 6), value: pEmission });
      });
      
      const recent = projectEmissions.slice(-6);
      this.chartData = recent.map(r => ({
        label: r.label,
        value: r.value,
        height: maxEmission > 0 ? Math.max((r.value / maxEmission) * 100, 5) : 5 // min 5% height
      }));
    } else {
      this.chartData = [];
    }
  }
}
