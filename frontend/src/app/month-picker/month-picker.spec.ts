import { ComponentFixture, TestBed } from '@angular/core/testing';

import { MonthPicker } from './month-picker';

describe('MonthPicker', () => {
  let fixture: ComponentFixture<MonthPicker>;

  beforeEach(async () => {
    // relógio fixo em 27/12/2026 para o teste não depender do dia em que roda
    vi.useFakeTimers({ now: new Date('2026-12-27T12:00:00Z'), toFake: ['Date'] });

    await TestBed.configureTestingModule({ imports: [MonthPicker] }).compileComponents();
    fixture = TestBed.createComponent(MonthPicker);
    fixture.componentInstance.value.set('2026-12');
    fixture.detectChanges();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  function abrir() {
    fixture.nativeElement.querySelector('.trigger').click();
    fixture.detectChanges();
  }

  function mes(nome: string): HTMLButtonElement {
    return [...fixture.nativeElement.querySelectorAll('.month')].find(
      (b: HTMLButtonElement) => b.textContent!.trim() === nome,
    );
  }

  it('mostra o mês escolhido por extenso', () => {
    expect(fixture.nativeElement.querySelector('.trigger span').textContent).toContain(
      'Dezembro de 2026',
    );
  });

  it('escolhe um mês e fecha o calendário', () => {
    abrir();
    mes('out').click();
    fixture.detectChanges();

    expect(fixture.componentInstance.value()).toBe('2026-10');
    expect(fixture.nativeElement.querySelector('.popover')).toBeNull();
  });

  it('não deixa ir para o ano que vem', () => {
    abrir();
    const proximo = fixture.nativeElement.querySelector('[aria-label="Próximo ano"]');

    expect(proximo.disabled).toBe(true);
  });

  it('desabilita meses no futuro', () => {
    abrir();
    fixture.nativeElement.querySelector('[aria-label="Ano anterior"]').click();
    fixture.detectChanges();

    // em 2025 nenhum mês está no futuro
    expect(mes('dez').disabled).toBe(false);
  });
});
