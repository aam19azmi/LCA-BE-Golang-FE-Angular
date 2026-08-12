import { TestBed } from '@angular/core/testing';

import { Lci } from './lci';

describe('Lci', () => {
  let service: Lci;

  beforeEach(() => {
    TestBed.configureTestingModule({});
    service = TestBed.inject(Lci);
  });

  it('should be created', () => {
    expect(service).toBeTruthy();
  });
});
