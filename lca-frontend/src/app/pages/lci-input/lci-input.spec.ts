import { ComponentFixture, TestBed } from '@angular/core/testing';

import { LciInput } from './lci-input';

describe('LciInput', () => {
  let component: LciInput;
  let fixture: ComponentFixture<LciInput>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [LciInput],
    }).compileComponents();

    fixture = TestBed.createComponent(LciInput);
    component = fixture.componentInstance;
    await fixture.whenStable();
  });

  it('should create', () => {
    expect(component).toBeTruthy();
  });
});
