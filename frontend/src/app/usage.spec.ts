import { TestBed } from '@angular/core/testing';
import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';

import { Summary } from './model';
import { Usage } from './usage';

describe('Usage', () => {
  let service: Usage;
  let http: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [provideHttpClient(), provideHttpClientTesting()],
    });
    service = TestBed.inject(Usage);
    http = TestBed.inject(HttpTestingController);
  });

  // falha se sobrou alguma requisição que o teste não conferiu
  afterEach(() => {
    http.verify();
  });

  it('busca o resumo do mês na URL certa', () => {
    const fake: Summary = {
      developer_id: 'dev-123',
      month: '2026-12',
      total_cost_usd: 28.73,
      total_events: 2,
      by_tool: {
        devin: { quantity: 12.5, cost_usd: 28.13, events: 1 },
        copilot: { quantity: 15, cost_usd: 0.6, events: 1 },
      },
      last_activity: '2026-12-20T09:12:00Z',
    };

    let got: Summary | undefined;
    service.getSummary('dev-123', '2026-12').subscribe((s) => (got = s));

    const req = http.expectOne('/developers/dev-123/summary?month=2026-12');
    expect(req.request.method).toBe('GET');
    req.flush(fake);

    expect(got).toEqual(fake);
  });

  it('usa limit 20 por padrão na lista de eventos', () => {
    service.getEvents('dev-123').subscribe();

    http.expectOne('/developers/dev-123/events?limit=20').flush({ items: [] });
  });

  it('codifica o developer_id na URL', () => {
    service.getEvents('dev 1/2', 5).subscribe();

    http.expectOne('/developers/dev%201%2F2/events?limit=5').flush({ items: [] });
  });

  it('busca a lista de developers', () => {
    let got: string[] | undefined;
    service.getDevelopers().subscribe((r) => (got = r.items));

    http.expectOne('/developers').flush({ items: ['dev-123', 'dev-456'] });

    expect(got).toEqual(['dev-123', 'dev-456']);
  });
});