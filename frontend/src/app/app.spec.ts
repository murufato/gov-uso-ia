import { TestBed } from '@angular/core/testing';
import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';

import { App } from './app';

describe('App', () => {
  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [App],
      providers: [provideHttpClient(), provideHttpClientTesting()],
    })
      .compileComponents();
  });

  it('should create the app', () => {
    const fixture = TestBed.createComponent(App);
    const app = fixture.componentInstance;
    expect(app).toBeTruthy();
  });

  it('should render title', async () => {
    const fixture = TestBed.createComponent(App);
    await fixture.whenStable();
    const compiled = fixture.nativeElement as HTMLElement;
    expect(compiled.querySelector('h1')?.textContent).toContain('AI Usage Tracker');
  });

  it('mantém o mês buscado na mensagem mesmo trocando o filtro sem buscar', async () => {
    const fixture = TestBed.createComponent(App);
    const app = fixture.componentInstance;
    const http = TestBed.inject(HttpTestingController);
    http.expectOne('/developers').flush({ items: ['dev-123'] });

    app['developerId'].set('dev-123');
    app['month'].set('2026-01');
    const busca = app['search']();

    // janeiro sem dados (404) mas com eventos em outros meses
    http
      .expectOne('/developers/dev-123/summary?month=2026-01')
      .flush({ error: 'sem dados' }, { status: 404, statusText: 'Not Found' });
    http.expectOne('/developers/dev-123/events?limit=20').flush({
      items: [
        {
          event_id: 'a',
          developer_id: 'dev-123',
          tool: 'devin',
          quantity: 1,
          cost_usd: 1,
          timestamp: '2026-11-04T12:00:00Z',
        },
      ],
    });
    await busca;

    // troca o mês no filtro mas não clica em Buscar
    app['month'].set('2026-11');
    fixture.detectChanges();

    const texto = (fixture.nativeElement as HTMLElement).querySelector('.status')!.textContent;
    expect(texto).toContain('Janeiro de 2026');
    expect(texto).not.toContain('Novembro');
  });

  it('mostra a mensagem de vazio, e não erro, quando o developer não existe', async () => {
    const fixture = TestBed.createComponent(App);
    const app = fixture.componentInstance;
    const http = TestBed.inject(HttpTestingController);
    http.expectOne('/developers').flush({ items: [] });

    app['developerId'].set('ninguem');
    app['month'].set('2026-12');
    const busca = app['search']();

    const naoEncontrado = { status: 404, statusText: 'Not Found' };
    http
      .expectOne('/developers/ninguem/summary?month=2026-12')
      .flush({ error: 'sem dados' }, naoEncontrado);
    http
      .expectOne('/developers/ninguem/events?limit=20')
      .flush({ error: 'sem dados' }, naoEncontrado);
    await busca;
    fixture.detectChanges();

    const tela = fixture.nativeElement as HTMLElement;
    expect(tela.querySelector('.status')!.textContent).toContain('Nenhum evento para ninguem');
    expect(tela.querySelector('.status.error')).toBeNull();
  });
});
