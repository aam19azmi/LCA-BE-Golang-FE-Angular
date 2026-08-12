import { ComponentFixture, TestBed } from '@angular/core/testing';

import { EmissionFactors } from './emission-factors';

describe('EmissionFactors', () => {
  let component: EmissionFactors;
  let fixture: ComponentFixture<EmissionFactors>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [EmissionFactors],
    }).compileComponents();

    fixture = TestBed.createComponent(EmissionFactors);
    component = fixture.componentInstance;
    await fixture.whenStable();
  });

  it('should create', () => {
    expect(component).toBeTruthy();
  });
});
