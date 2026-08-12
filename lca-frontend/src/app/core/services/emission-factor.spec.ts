import { TestBed } from '@angular/core/testing';

import { EmissionFactor } from './emission-factor';

describe('EmissionFactor', () => {
  let service: EmissionFactor;

  beforeEach(() => {
    TestBed.configureTestingModule({});
    service = TestBed.inject(EmissionFactor);
  });

  it('should be created', () => {
    expect(service).toBeTruthy();
  });
});
